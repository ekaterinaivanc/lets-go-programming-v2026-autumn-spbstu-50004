package conveyer

import (
	"context"
	"sync"
)

type handlerFunc func(ctx context.Context) error

type Conveyer struct {
	size      int
	mutex     sync.RWMutex
	channels  map[string]chan string
	handlers  []handlerFunc
	closeOnce sync.Once
	stopped   bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:      size,
		mutex:     sync.RWMutex{},
		channels:  make(map[string]chan string),
		handlers:  make([]handlerFunc, 0),
		closeOnce: sync.Once{},
		stopped:   false,
	}
}
