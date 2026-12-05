package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerSubstr = "no multiplexer"

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var readersGroup sync.WaitGroup

	for _, currentInput := range inputs {
		readersGroup.Add(1)

		go func(inputChan chan string) {
			defer readersGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case message, isOpen := <-inputChan:
					if !isOpen {
						return
					}

					if strings.Contains(message, noMultiplexerSubstr) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- message:
					}
				}
			}
		}(currentInput)
	}

	readersGroup.Wait()

	return nil
}
