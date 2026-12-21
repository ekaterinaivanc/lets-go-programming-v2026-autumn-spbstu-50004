package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrAlreadyRunning = errors.New("conveyer is already running")
)

const UndefinedOutput = "undefined"

type pipelineStep func(ctx context.Context) error

type Conveyer struct {
	bufferSize int
	registry   map[string]chan string
	steps      []pipelineStep

	stateMu      sync.RWMutex
	sendMu       sync.RWMutex
	isRunning    bool
	shutdownOnce sync.Once
	shutdownCh   chan struct{}
}

func New(bufSize int) *Conveyer {
	if bufSize < 0 {
		bufSize = 0
	}

	return &Conveyer{
		bufferSize: bufSize,
		registry:   make(map[string]chan string),
		steps:      make([]pipelineStep, 0),

		stateMu:      sync.RWMutex{},
		sendMu:       sync.RWMutex{},
		isRunning:    false,
		shutdownOnce: sync.Once{},
		shutdownCh:   make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if channel, ok := c.registry[name]; ok {
		return channel
	}

	channel := make(chan string, c.bufferSize)

	c.registry[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, in chan string, out chan string) error,
	input, output string,
) {
	inCh, outCh := c.getOrCreateChannel(input), c.getOrCreateChannel(output)

	c.stateMu.Lock()
	c.steps = append(c.steps, func(ctx context.Context) error {
		return handler(ctx, inCh, outCh)
	})
	c.stateMu.Unlock()
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, ins []chan string, out chan string) error,
	inputs []string,
	output string,
) {
	inChans := make([]chan string, len(inputs))

	for i, in := range inputs {
		inChans[i] = c.getOrCreateChannel(in)
	}

	outCh := c.getOrCreateChannel(output)

	c.stateMu.Lock()
	c.steps = append(c.steps, func(ctx context.Context) error {
		return handler(ctx, inChans, outCh)
	})
	c.stateMu.Unlock()
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, in chan string, outs []chan string) error,
	input string,
	outputs []string,
) {
	inCh := c.getOrCreateChannel(input)

	outChans := make([]chan string, len(outputs))

	for i, out := range outputs {
		outChans[i] = c.getOrCreateChannel(out)
	}

	c.stateMu.Lock()
	c.steps = append(c.steps, func(ctx context.Context) error {
		return handler(ctx, inCh, outChans)
	})
	c.stateMu.Unlock()
}
