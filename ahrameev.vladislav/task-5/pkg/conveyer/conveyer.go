package conveyer

import (
	"context"
	"errors"
	"slices"
	"sync"
)

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrChanClosed   = errors.New("chan closed")
)

type DecoratorFunc func(
	ctx context.Context,
	input chan string,
	output chan string,
) error

type MultiplexerFunc func(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error

type SeparatorFunc func(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error

type conveyer interface {
	RegisterDecorator(decoratorFn DecoratorFunc, input string, output string)
	RegisterMultiplexer(multiplexerFn MultiplexerFunc, inputs []string, output string)
	RegisterSeparator(separatorFn SeparatorFunc, input string, outputs []string)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type handlerEntry struct {
	fn      func(ctx context.Context) error
	outputs []string
}

type conveyerImpl struct {
	size     int
	channels map[string]chan string
	handlers []handlerEntry
	mu       sync.Mutex
}

var _ conveyer = (*conveyerImpl)(nil)

func New(size int) *conveyerImpl {
	return &conveyerImpl{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		mu:       sync.Mutex{},
	}
}

func safeClose(channel chan string) {
	defer func() {
		_ = recover()
	}()

	close(channel)
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func (c *conveyerImpl) getOrCreateChannel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *conveyerImpl) RegisterDecorator(decoratorFn DecoratorFunc, input string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getOrCreateChannel(input)
	outputChannel := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return decoratorFn(ctx, inputChannel, outputChannel)
		},
		outputs: []string{output},
	})
}

func (c *conveyerImpl) RegisterMultiplexer(multiplexerFn MultiplexerFunc, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannels := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inputChannels = append(inputChannels, c.getOrCreateChannel(name))
	}

	outputChannel := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return multiplexerFn(ctx, inputChannels, outputChannel)
		},
		outputs: []string{output},
	})
}

func (c *conveyerImpl) RegisterSeparator(separatorFn SeparatorFunc, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getOrCreateChannel(input)

	outputChannels := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outputChannels = append(outputChannels, c.getOrCreateChannel(name))
	}

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return separatorFn(ctx, inputChannel, outputChannels)
		},
		outputs: slices.Clone(outputs),
	})
}

func (c *conveyerImpl) snapshot() ([]handlerEntry, []chan string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	produced := make(map[string]struct{})

	for _, entry := range c.handlers {
		for _, name := range entry.outputs {
			produced[name] = struct{}{}
		}
	}

	sources := make([]chan string, 0, len(c.channels))

	for name, channel := range c.channels {
		if _, ok := produced[name]; !ok {
			sources = append(sources, channel)
		}
	}

	return slices.Clone(c.handlers), sources
}

func (c *conveyerImpl) Run(ctx context.Context) error {
	handlers, sources := c.snapshot()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(handlers))
	waitGroup := sync.WaitGroup{}

	for _, entry := range handlers {
		waitGroup.Add(1)

		go func(handlerFn func(ctx context.Context) error) {
			defer waitGroup.Done()

			err := handlerFn(runCtx)
			if err != nil && !isContextError(err) {
				errCh <- err
			}
		}(entry.fn)
	}

	var runErr error

	select {
	case <-runCtx.Done():
	case runErr = <-errCh:
	}

	cancel()
	closeChannels(sources)

	waitGroup.Wait()
	c.closeAllChannels()

	if runErr == nil {
		select {
		case runErr = <-errCh:
		default:
		}
	}

	return runErr
}

func closeChannels(channels []chan string) {
	for _, channel := range channels {
		safeClose(channel)
	}
}

func (c *conveyerImpl) closeAllChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		safeClose(channel)
	}
}

func (c *conveyerImpl) Send(input string, data string) (err error) {
	c.mu.Lock()
	channel, ok := c.channels[input]
	c.mu.Unlock()

	if !ok {
		return ErrChanNotFound
	}

	defer func() {
		if recover() != nil {
			err = ErrChanClosed
		}
	}()

	channel <- data

	return nil
}

func (c *conveyerImpl) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, ok := c.channels[output]
	c.mu.Unlock()

	if !ok {
		return "", ErrChanNotFound
	}

	value, more := <-channel
	if !more {
		return "undefined", nil
	}

	return value, nil
}
