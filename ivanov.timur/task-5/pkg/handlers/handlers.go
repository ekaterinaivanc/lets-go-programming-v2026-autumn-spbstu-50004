package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix     = "decorated: "
	noDecoratorSubstr   = "no decorator"
	noMultiplexerSubstr = "no multiplexer"
)

var errCantBeDecorated = errors.New("can't be decorated")

func isContextDone(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	default:
		return false
	}
}

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		if isContextDone(ctx) {
			return nil
		}

		select {
		case <-ctx.Done():
			return nil
		case data, isOpen := <-input:
			if !isOpen {
				return nil
			}

			if strings.Contains(data, noDecoratorSubstr) {
				return errCantBeDecorated
			}

			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}

			if isContextDone(ctx) {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	idx := 0

	for {
		if isContextDone(ctx) {
			return nil
		}

		select {
		case <-ctx.Done():
			return nil
		case data, isOpen := <-input:
			if !isOpen {
				return nil
			}

			if len(outputs) == 0 {
				continue
			}

			if isContextDone(ctx) {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[idx] <- data:
				idx = (idx + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var waitGroup sync.WaitGroup

	for _, inputChan := range inputs {
		waitGroup.Add(1)

		go forwardInput(ctx, inputChan, output, &waitGroup)
	}

	waitGroup.Wait()

	return nil
}

func forwardInput(
	ctx context.Context,
	input chan string,
	output chan string,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	for {
		if isContextDone(ctx) {
			return
		}

		select {
		case <-ctx.Done():
			return
		case data, isOpen := <-input:
			if !isOpen {
				return
			}

			if strings.Contains(data, noMultiplexerSubstr) {
				continue
			}

			if isContextDone(ctx) {
				return
			}

			select {
			case <-ctx.Done():
				return
			case output <- data:
			}
		}
	}
}
