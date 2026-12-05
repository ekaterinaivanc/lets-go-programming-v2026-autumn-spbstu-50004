package conveyer

import (
	"context"
	"fmt"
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

func (conv *Conveyer) getOrCreateChan(channelName string) chan string {
	if existingChan, exists := conv.channels[channelName]; exists {
		return existingChan
	}

	newChan := make(chan string, conv.size)
	conv.channels[channelName] = newChan

	return newChan
}

func (conv *Conveyer) RegisterDecorator(
	decoratorFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreateChan(input)
	outputChan := conv.getOrCreateChan(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return decoratorFn(ctx, inputChan, outputChan)
	})
}

func (conv *Conveyer) RegisterMultiplexer(
	multiplexerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChans := make([]chan string, len(inputs))
	for index, channelName := range inputs {
		inputChans[index] = conv.getOrCreateChan(channelName)
	}

	outputChan := conv.getOrCreateChan(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return multiplexerFn(ctx, inputChans, outputChan)
	})
}

func (conv *Conveyer) RegisterSeparator(
	separatorFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreateChan(input)
	outputChans := make([]chan string, len(outputs))

	for index, channelName := range outputs {
		outputChans[index] = conv.getOrCreateChan(channelName)
	}

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return separatorFn(ctx, inputChan, outputChans)
	})
}

func (conv *Conveyer) closeAllChannels() {
	conv.closeOnce.Do(func() {
		conv.mutex.Lock()
		defer conv.mutex.Unlock()

		conv.stopped = true
		for _, channel := range conv.channels {
			close(channel)
		}
	})
}

func (conv *Conveyer) Run(ctx context.Context) error {
	runCtx, cancelFunc := context.WithCancel(ctx)
	defer cancelFunc()

	conv.mutex.RLock()
	registeredHandlers := make([]handlerFunc, len(conv.handlers))
	copy(registeredHandlers, conv.handlers)
	conv.mutex.RUnlock()

	var workersGroup sync.WaitGroup

	errChan := make(chan error, 1)

	for _, currentHandler := range registeredHandlers {
		workersGroup.Add(1)

		go func(workerFn handlerFunc) {
			defer workersGroup.Done()

			if workerErr := workerFn(runCtx); workerErr != nil {
				select {
				case errChan <- workerErr:
					cancelFunc()
				default:
				}
			}
		}(currentHandler)
	}

	var runErr error
	select {
	case <-ctx.Done():
		runErr = nil
	case handlerErr := <-errChan:
		runErr = handlerErr
	}

	cancelFunc()
	conv.closeAllChannels()
	workersGroup.Wait()

	return runErr
}

func (conv *Conveyer) Send(input string, data string) error {
	conv.mutex.RLock()
	defer conv.mutex.RUnlock()

	if conv.stopped {
		return ErrConveyerStopped
	}

	targetChan, exists := conv.channels[input]
	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	targetChan <- data

	return nil
}

func (conv *Conveyer) Recv(output string) (string, error) {
	conv.mutex.RLock()
	sourceChan, exists := conv.channels[output]
	conv.mutex.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	message, isOpen := <-sourceChan
	if !isOpen {
		return Undefined, nil
	}

	return message, nil
}
