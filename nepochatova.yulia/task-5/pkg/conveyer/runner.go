package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(parentCtx context.Context) error {
	c.stateMu.Lock()

	if c.isRunning {
		c.stateMu.Unlock()

		return ErrAlreadyRunning
	}

	c.isRunning = true

	stepsToRun := make([]pipelineStep, len(c.steps))
	copy(stepsToRun, c.steps)
	c.stateMu.Unlock()

	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	var waitGroup sync.WaitGroup

	var firstErr error

	var errMu sync.Mutex

	for _, step := range stepsToRun {
		waitGroup.Add(1)

		go c.executeStep(ctx, step, &waitGroup, &errMu, &firstErr, cancel)
	}

	waitGroup.Wait()

	c.shutdownOnce.Do(func() {
		c.sendMu.Lock()
		defer c.sendMu.Unlock()

		close(c.shutdownCh)

		c.stateMu.Lock()
		defer c.stateMu.Unlock()

		for _, channel := range c.registry {
			close(channel)
		}
	})

	if firstErr != nil {
		return fmt.Errorf("run: %w", firstErr)
	}

	return nil
}

func (c *Conveyer) executeStep(
	ctx context.Context,
	step pipelineStep,
	waitGroup *sync.WaitGroup,
	errMu *sync.Mutex,
	firstErr *error,
	cancel context.CancelFunc,
) {
	defer waitGroup.Done()

	if err := step(ctx); err != nil {
		errMu.Lock()

		if *firstErr == nil {
			*firstErr = err

			cancel()
		}

		errMu.Unlock()
	}
}
