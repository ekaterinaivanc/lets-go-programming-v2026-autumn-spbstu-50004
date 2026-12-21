package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerWord = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	readChan := func(inCh chan string) {
		defer waitGroup.Done()

		for {
			select {
			case <-ctx.Done():
				return
			case val, ok := <-inCh:
				if !ok {
					return
				}

				if strings.Contains(val, noMultiplexerWord) {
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

	for _, ch := range inputs {
		waitGroup.Add(1)

		go readChan(ch)
	}

	waitGroup.Wait()

	return nil
}
