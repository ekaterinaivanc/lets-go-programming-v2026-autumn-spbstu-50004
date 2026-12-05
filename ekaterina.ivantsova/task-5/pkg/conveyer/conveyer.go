package conveyer

import (
	"context"
	"sync"
)

type handlerFunc func(ctx context.Context) error

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	handlers  []handlerFunc
	closeOnce sync.Once
	stopped   bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}
