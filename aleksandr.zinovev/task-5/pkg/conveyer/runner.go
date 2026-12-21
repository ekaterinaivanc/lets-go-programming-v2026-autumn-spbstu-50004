package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	workers := make([]handlerFunc, len(c.workers))
	copy(workers, c.workers)
	c.mu.RUnlock()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, worker := range workers {
		waitGroup.Add(1)

		go func(workerFn handlerFunc) {
			defer waitGroup.Done()

			if err := workerFn(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = fmt.Errorf("worker execution failed: %w", err)

					cancel()
				})
			}
		}(worker)
	}

	waitGroup.Wait()
	c.closeAllChannels()

	return firstErr
}

func (c *Conveyer) Send(input string, data string) (err error) {
	c.mu.RLock()
	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	defer func() {
		if r := recover(); r != nil {
			err = ErrConveyerStopped
		}
	}()

	select {
	case <-c.doneCh:
		return ErrConveyerStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, ok := <-channel
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}
