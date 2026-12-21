package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrClosed       = errors.New("conveyer is closed")
	ErrAlreadyRun   = errors.New("conveyer is already running or closed")
)

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error

	running   bool
	closed    bool
	stopCh    chan struct{}
	stopOnce  sync.Once
	closeOnce sync.Once
	sendWg    sync.WaitGroup
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		mu:        sync.RWMutex{},
		size:      size,
		channels:  make(map[string]chan string),
		handlers:  nil,
		running:   false,
		closed:    false,
		stopCh:    make(chan struct{}),
		stopOnce:  sync.Once{},
		closeOnce: sync.Once{},
		sendWg:    sync.WaitGroup{},
	}
}

func (c *Conveyer) getOrCreateChanLocked(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.getOrCreateChanLocked(input)
	outputChan := c.getOrCreateChanLocked(output)

	if handler == nil {
		return
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChans := make([]chan string, len(inputs))
	for idx, name := range inputs {
		inputChans[idx] = c.getOrCreateChanLocked(name)
	}

	outputChan := c.getOrCreateChanLocked(output)

	if handler == nil {
		return
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.getOrCreateChanLocked(input)
	outputChans := make([]chan string, len(outputs))

	for idx, name := range outputs {
		outputChans[idx] = c.getOrCreateChanLocked(name)
	}

	if handler == nil {
		return
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.running || c.closed {
		c.mu.Unlock()

		return ErrAlreadyRun
	}

	c.running = true
	handlers := make([]func(ctx context.Context) error, len(c.handlers))

	copy(handlers, c.handlers)
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			if err := handler(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = err
				})
				cancel()
			}
		}()
	}

	<-runCtx.Done()
	cancel()

	c.stop()
	waitGroup.Wait()
	c.sendWg.Wait()
	c.closeChannels()

	return firstErr
}

func (c *Conveyer) stop() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.closed = true

	c.stopOnce.Do(func() {
		close(c.stopCh)
	})
}

func (c *Conveyer) closeChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.closeOnce.Do(func() {
		for _, channel := range c.channels {
			close(channel)
		}

		c.running = false
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	channel, exists := c.channels[input]
	if !exists {
		c.mu.RUnlock()

		return ErrChanNotFound
	}

	if c.closed {
		c.mu.RUnlock()

		return ErrClosed
	}

	c.sendWg.Add(1)
	c.mu.RUnlock()

	defer c.sendWg.Done()

	select {
	case <-c.stopCh:
		return ErrClosed
	default:
	}

	select {
	case <-c.stopCh:
		return ErrClosed
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()

	channel, exists := c.channels[output]

	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	data, isOpen := <-channel
	if !isOpen {
		return Undefined, nil
	}

	return data, nil
}
