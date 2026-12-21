package conveyer

import (
	"context"
	"slices"
	"sync"
)

func (p *Pipeline) shutdownStreams() {
	p.closeOnce.Do(func() {
		p.lock.Lock()
		defer p.lock.Unlock()

		p.isClosed = true
		for _, stream := range p.streams {
			close(stream)
		}
	})
}

func (p *Pipeline) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	p.lock.RLock()
	activeWorkers := slices.Clone(p.workers)
	p.lock.RUnlock()

	var (
		workersGroup sync.WaitGroup
		errOnce      sync.Once
		firstErr     error
	)

	for _, worker := range activeWorkers {
		workersGroup.Add(1)

		currentWorker := worker
		go p.launchWorker(runCtx, currentWorker, &workersGroup, &errOnce, &firstErr, cancel)
	}

	workersGroup.Wait()
	p.shutdownStreams()

	return firstErr
}

func (p *Pipeline) launchWorker(
	ctx context.Context,
	action workerFn,
	workersGroup *sync.WaitGroup,
	errOnce *sync.Once,
	targetErr *error,
	cancel context.CancelFunc,
) {
	defer workersGroup.Done()

	if err := action(ctx); err != nil {
		errOnce.Do(func() {
			*targetErr = err
		})
		cancel()
	}
}
