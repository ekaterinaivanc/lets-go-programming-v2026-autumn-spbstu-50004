package conveyer

import (
	"context"
	"sync"
)

func (p *Pipeline) closeAllChannels() {
	p.closeFn.Do(func() {
		p.mu.Lock()
		p.closed = true

		for _, channel := range p.channels {
			close(channel)
		}

		p.mu.Unlock()
	})
}

func (p *Pipeline) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	p.mu.RLock()
	tasksCopy := append([]task(nil), p.tasks...)
	p.mu.RUnlock()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, len(tasksCopy))

	for _, currentTask := range tasksCopy {
		waitGroup.Add(1)

		runTask := func(fn task) {
			defer waitGroup.Done()

			if err := fn(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}

		go runTask(currentTask)
	}

	doneCh := make(chan struct{})
	go func() {
		waitGroup.Wait()
		close(doneCh)
	}()

	var firstErr error

	select {
	case <-ctx.Done():
	case err := <-errCh:
		firstErr = err
	case <-doneCh:
	}

	cancel()
	<-doneCh
	p.closeAllChannels()

	return firstErr
}
