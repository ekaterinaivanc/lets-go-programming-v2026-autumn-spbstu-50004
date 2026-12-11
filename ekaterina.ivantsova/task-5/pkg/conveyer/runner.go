package conveyer

import (
	"context"
	"fmt"
	"sync"
)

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
	close(conv.done)
	workersGroup.Wait()
	conv.closeAllChannels()

	return runErr
}

func (conv *Conveyer) Send(input string, data string) error {
	conv.mutex.RLock()
	targetChan, exists := conv.channels[input]
	conv.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	select {
	case <-conv.done:
		return ErrConveyerStopped
	case targetChan <- data:
		return nil
	}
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
