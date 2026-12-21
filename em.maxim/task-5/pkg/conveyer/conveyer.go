package conveyer

import (
	"context"
	"errors"
	"sync"
)

const UndefinedValue = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type DecoratorFunc func(ctx context.Context, input chan string, output chan string) error

type MultiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error

type SeparatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

type Conveyer interface {
	RegisterDecorator(fn DecoratorFunc, input string, output string)
	RegisterMultiplexer(fn MultiplexerFunc, inputs []string, output string)
	RegisterSeparator(fn SeparatorFunc, input string, outputs []string)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type task runnerTask

type runnerTask func(ctx context.Context) error

type Pipeline struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	tasks    []task
	closed   bool
	closeFn  sync.Once
}

func New(size int) *Pipeline {
	if size < 0 {
		size = 0
	}

	return &Pipeline{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		tasks:    nil,
		closed:   false,
		closeFn:  sync.Once{},
	}
}

func (p *Pipeline) ensureChan(chanID string) chan string {
	if channel, ok := p.channels[chanID]; ok {
		return channel
	}

	channel := make(chan string, p.size)
	p.channels[chanID] = channel

	return channel
}
