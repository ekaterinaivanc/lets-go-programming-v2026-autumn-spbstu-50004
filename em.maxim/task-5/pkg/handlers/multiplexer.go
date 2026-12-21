package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerMark = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, inputCh := range inputs {
		waitGroup.Add(1)

		forward := func(srcCh chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case val, ok := <-srcCh:
					if !ok {
						return
					}

					if strings.Contains(val, noMultiplexerMark) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- val:
					}
				}
			}
		}

		go forward(inputCh)
	}

	done := make(chan struct{})
	go func() {
		waitGroup.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
		return nil
	case <-done:
		return nil
	}
}
