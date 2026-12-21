package handlers

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

const (
	noMultiplexer = "no multiplexer"
)

func MultiplexerFunc(ctx context.Context,
	input []chan string,
	output chan string,
) error {
	var wgChanFunctions sync.WaitGroup
	for _, inputChan := range input {
		wgChanFunctions.Add(1)

		go func(inputChan chan string) {
			defer wgChanFunctions.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case msg, ok := <-inputChan:
					if !ok {
						return
					}

					if !strings.Contains(msg, noMultiplexer) {
						select {
						case output <- msg:
						case <-ctx.Done():
							return
						}
					}
				}
			}
		}(inputChan)
	}

	wgChanFunctions.Wait()

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("multiplexer: %w", err)
	}

	return nil
}
