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
	done      chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:      size,
		mutex:     sync.RWMutex{},
		channels:  make(map[string]chan string),
		handlers:  make([]handlerFunc, 0),
		closeOnce: sync.Once{},
		done:      make(chan struct{}),
	}
}

func (conv *Conveyer) getOrCreateChan(channelName string) chan string {
	if existingChan, exists := conv.channels[channelName]; exists {
		return existingChan
	}

	newChan := make(chan string, conv.size)
	conv.channels[channelName] = newChan

	return newChan
}

func (conv *Conveyer) closeAllChannels() {
	conv.closeOnce.Do(func() {
		conv.mutex.Lock()
		defer conv.mutex.Unlock()

		for _, channel := range conv.channels {
			close(channel)
		}
	})
}
