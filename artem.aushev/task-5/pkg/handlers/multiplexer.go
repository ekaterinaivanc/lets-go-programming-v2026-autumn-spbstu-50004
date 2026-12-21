package handlers

import (
	"context"
	"strings"
	"sync"
)

const ignoreToken = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readersGroup sync.WaitGroup

	for _, stream := range inputs {
		readersGroup.Add(1)

		srcStream := stream
		go pipeChannel(ctx, srcStream, output, &readersGroup)
	}

	finished := make(chan struct{})
	go func() {
		readersGroup.Wait()
		close(finished)
	}()

	select {
	case <-finished:
		return nil
	case <-ctx.Done():
		return nil
	}
}

func pipeChannel(ctx context.Context, src <-chan string, dst chan<- string, readersGroup *sync.WaitGroup) {
	defer readersGroup.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case item, isOpen := <-src:
			if !isOpen {
				return
			}

			if strings.Contains(item, ignoreToken) {
				continue
			}

			select {
			case dst <- item:
			case <-ctx.Done():
				return
			}
		}
	}
}
