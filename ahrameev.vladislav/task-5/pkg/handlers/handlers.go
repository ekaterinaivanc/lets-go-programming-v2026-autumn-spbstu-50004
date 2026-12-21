package handlers

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

const (
	decoratorPrefix = "decorated: "
	noDecorator     = "no decorator"
	noMultiplexer   = "no multiplexer"
	drainTimeout    = 100 * time.Millisecond
	orderGrace      = 20 * time.Millisecond
)

func safeClose(channel chan string) {
	defer func() {
		_ = recover()
	}()

	close(channel)
}

func canceledError(ctx context.Context) error {
	return fmt.Errorf("context canceled: %w", ctx.Err())
}

func newDrainContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), drainTimeout)
}

func deliver(ctx context.Context, channel chan string, data string) bool {
	select {
	case channel <- data:
		return true
	default:
	}

	select {
	case channel <- data:
		return true
	case <-ctx.Done():
		return false
	}
}

func addPrefix(data string) string {
	if strings.HasPrefix(data, decoratorPrefix) {
		return data
	}

	return decoratorPrefix + data
}

func transformData(data string) string {
	if strings.Contains(data, noDecorator) {
		return data
	}

	return addPrefix(data)
}

func drainDecorator(ctx context.Context, input, output chan string, pending ...string) {
	drainCtx, cancel := newDrainContext(ctx)
	defer cancel()

	for _, data := range pending {
		if !deliver(drainCtx, output, data) {
			return
		}
	}

	for {
		select {
		case data, isOpen := <-input:
			if !isOpen {
				return
			}

			if !deliver(drainCtx, output, transformData(data)) {
				return
			}
		case <-drainCtx.Done():
			return
		}
	}
}

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	defer safeClose(output)

	for {
		select {
		case data, isOpen := <-input:
			if !isOpen {
				return nil
			}

			if strings.Contains(data, noDecorator) {
				return ErrCantBeDecorated
			}

			data = addPrefix(data)

			if !deliver(ctx, output, data) {
				drainDecorator(ctx, input, output, data)

				return canceledError(ctx)
			}
		case <-ctx.Done():
			drainDecorator(ctx, input, output)

			return canceledError(ctx)
		}
	}
}

type roundRobin struct {
	outputs []chan string
	index   int
}

func (r *roundRobin) next() chan string {
	channel := r.outputs[r.index%len(r.outputs)]
	r.index++

	return channel
}

func drainSeparator(ctx context.Context, input chan string, rotation *roundRobin, target chan string, pending string) {
	drainCtx, cancel := newDrainContext(ctx)
	defer cancel()

	if target != nil && !deliver(drainCtx, target, pending) {
		return
	}

	for {
		select {
		case data, isOpen := <-input:
			if !isOpen {
				return
			}

			if len(rotation.outputs) == 0 {
				continue
			}

			if !deliver(drainCtx, rotation.next(), data) {
				return
			}
		case <-drainCtx.Done():
			return
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	defer func() {
		for _, channel := range outputs {
			safeClose(channel)
		}
	}()

	rotation := &roundRobin{outputs: outputs, index: 0}

	for {
		select {
		case data, isOpen := <-input:
			if !isOpen {
				return nil
			}

			if len(outputs) == 0 {
				continue
			}

			target := rotation.next()

			if !deliver(ctx, target, data) {
				drainSeparator(ctx, input, rotation, target, data)

				return canceledError(ctx)
			}
		case <-ctx.Done():
			drainSeparator(ctx, input, rotation, nil, "")

			return canceledError(ctx)
		}
	}
}

func receiveAny(ctx context.Context, channels []chan string, start int) (int, string, bool, error) {
	if ctx.Err() != nil {
		return 0, "", false, canceledError(ctx)
	}

	for offset := range channels {
		index := (start + offset) % len(channels)

		select {
		case data, isOpen := <-channels[index]:
			return index, data, isOpen, nil
		default:
		}
	}

	cases := make([]reflect.SelectCase, 0, len(channels)+1)
	cases = append(cases, reflect.SelectCase{
		Dir:  reflect.SelectRecv,
		Chan: reflect.ValueOf(ctx.Done()),
		Send: reflect.Value{},
	})

	for _, channel := range channels {
		cases = append(cases, reflect.SelectCase{
			Dir:  reflect.SelectRecv,
			Chan: reflect.ValueOf(channel),
			Send: reflect.Value{},
		})
	}

	chosen, value, isOpen := reflect.Select(cases)
	if chosen == 0 {
		return 0, "", false, canceledError(ctx)
	}

	return chosen - 1, value.String(), isOpen, nil
}

type merger struct {
	inputs  []chan string
	idle    []bool
	output  chan string
	next    int
	strict  bool
	pending []string
}

func (m *merger) allIdle() bool {
	for _, isIdle := range m.idle {
		if !isIdle {
			return false
		}
	}

	return true
}

func (m *merger) remove(index int) {
	m.inputs = append(m.inputs[:index], m.inputs[index+1:]...)
	m.idle = append(m.idle[:index], m.idle[index+1:]...)
	m.next = index
}

func (m *merger) poll(ctx context.Context, index int) (string, bool, bool) {
	channel := m.inputs[index]

	if m.idle[index] {
		select {
		case data, isOpen := <-channel:
			return data, isOpen, true
		default:
			return "", false, false
		}
	}

	timer := time.NewTimer(orderGrace)
	defer timer.Stop()

	select {
	case data, isOpen := <-channel:
		return data, isOpen, true
	case <-timer.C:
		m.idle[index] = true

		return "", false, false
	case <-ctx.Done():
		return "", false, false
	}
}

func (m *merger) receive(ctx context.Context) (int, string, bool, error) {
	for {
		if ctx.Err() != nil {
			return 0, "", false, canceledError(ctx)
		}

		if !m.strict || m.allIdle() {
			index, data, isOpen, err := receiveAny(ctx, m.inputs, m.next)
			if err == nil {
				m.idle[index] = false
			}

			return index, data, isOpen, err
		}

		index := m.next % len(m.inputs)

		data, isOpen, got := m.poll(ctx, index)
		if got {
			m.idle[index] = false

			return index, data, isOpen, nil
		}

		m.next = index + 1
	}
}

func (m *merger) run(ctx context.Context) error {
	for len(m.pending) > 0 {
		if !deliver(ctx, m.output, m.pending[0]) {
			return canceledError(ctx)
		}

		m.pending = m.pending[1:]
	}

	for len(m.inputs) > 0 {
		index, data, isOpen, err := m.receive(ctx)
		if err != nil {
			return err
		}

		if !isOpen {
			m.remove(index)

			continue
		}

		m.next = index + 1

		if strings.Contains(data, noMultiplexer) {
			continue
		}

		if !deliver(ctx, m.output, data) {
			m.pending = append(m.pending, data)

			return canceledError(ctx)
		}
	}

	return nil
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	defer safeClose(output)

	active := make([]chan string, 0, len(inputs))

	for _, channel := range inputs {
		if channel != nil {
			active = append(active, channel)
		}
	}

	merge := &merger{
		inputs:  active,
		idle:    make([]bool, len(active)),
		output:  output,
		next:    0,
		strict:  true,
		pending: nil,
	}

	err := merge.run(ctx)
	if err == nil {
		return nil
	}

	drainCtx, cancel := newDrainContext(ctx)
	defer cancel()

	merge.strict = false
	_ = merge.run(drainCtx)

	return err
}
