package conveyer

import (
	"context"
	"errors"
	"sync"
)

const (
	undefinedValue = "undefined"
	minChanSize    = 0
)

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer is stopped")
)

type handlerFunc func(ctx context.Context) error

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	workers   []handlerFunc
	doneCh    chan struct{}
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	if size < minChanSize {
		size = minChanSize
	}

	return &Conveyer{
		size:      size,
		mu:        sync.RWMutex{},
		channels:  make(map[string]chan string),
		workers:   make([]handlerFunc, 0),
		doneCh:    make(chan struct{}),
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		close(c.doneCh)

		c.mu.Lock()
		defer c.mu.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}
