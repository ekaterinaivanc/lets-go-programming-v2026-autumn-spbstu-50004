package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const (
	undefined = "undefined"
)

var (
	errChannelNotFound = errors.New("chan not found")
	errStoppedConveyer = errors.New("call Send on stopped conveyer")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	mu       sync.RWMutex
	done     chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]func(ctx context.Context) error, 0),
		mu:       sync.RWMutex{},
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) RegisterDecorator(
	handlerFunction func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	inputChannel, outputChannel := c.getOrCreate(input), c.getOrCreate(output)
	c.mu.Lock()
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunction(ctx, inputChannel, outputChannel)
	})
	c.mu.Unlock()
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunction func(
		ctx context.Context,
		input []chan string,
		output chan string,
	) error,
	input []string,
	output string,
) {
	inputChannels := make([]chan string, len(input))

	for i, inputID := range input {
		inputChannels[i] = c.getOrCreate(inputID)
	}

	outputChannel := c.getOrCreate(output)

	c.mu.Lock()
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunction(ctx, inputChannels, outputChannel)
	})
	c.mu.Unlock()
}

func (c *Conveyer) RegisterSeparator(
	handlerFunction func(
		ctx context.Context,
		input chan string,
		output []chan string,
	) error,
	input string,
	output []string,
) {
	inputChannel := c.getOrCreate(input)
	outputChannels := make([]chan string, len(output))

	for i, outputID := range output {
		outputChannels[i] = c.getOrCreate(outputID)
	}

	c.mu.Lock()
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunction(ctx, inputChannel, outputChannels)
	})
	c.mu.Unlock()
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	sendChannel, ok := c.channels[input]

	if !ok {
		return errChannelNotFound
	}

	select {
	case sendChannel <- data:
		return nil
	case <-c.done:
		return errStoppedConveyer
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[output]
	c.mu.RUnlock()

	if ok {
		readValue, ok := <-ch
		if !ok {
			return undefined, nil
		}

		return readValue, nil
	}

	return "", errChannelNotFound
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	handlers := append([]func(ctx context.Context) error(nil), c.handlers...)
	c.mu.RUnlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(handlers))

	var wgHandlers sync.WaitGroup

	for _, handler := range handlers {
		wgHandlers.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer wgHandlers.Done()

			if err := handler(ctx); err != nil && !errors.Is(err, context.Canceled) {
				errCh <- err
			}
		}(handler)
	}

	var result error

	select {
	case <-ctx.Done():
	case result = <-errCh:
	}

	cancel()
	close(c.done)
	wgHandlers.Wait()

	c.mu.RLock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.mu.RUnlock()

	if result != nil {
		return fmt.Errorf("run: %w", result)
	}

	return nil
}

func (c *Conveyer) getOrCreate(chanID string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, ok := c.channels[chanID]; ok {
		return ch
	}

	ch := make(chan string, c.size)
	c.channels[chanID] = ch

	return ch
}
