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

type workerFn func(ctx context.Context) error

type Pipeline struct {
	bufSize   int
	lock      sync.RWMutex
	streams   map[string]chan string
	workers   []workerFn
	isClosed  bool
	closeOnce sync.Once
}

func New(size int) *Pipeline {
	capacity := max(0, size)

	return &Pipeline{
		bufSize:   capacity,
		lock:      sync.RWMutex{},
		streams:   make(map[string]chan string),
		workers:   nil,
		isClosed:  false,
		closeOnce: sync.Once{},
	}
}

func (p *Pipeline) getOrCreateStream(name string) chan string {
	stream, exists := p.streams[name]
	if !exists {
		stream = make(chan string, p.bufSize)
		p.streams[name] = stream
	}

	return stream
}
