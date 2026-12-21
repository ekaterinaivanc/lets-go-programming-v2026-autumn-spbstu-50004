package handlers

import (
	"context"
	"fmt"
)

func SeparatorFunc(ctx context.Context,
	input chan string,
	output []chan string,
) error {
	chanInd := 0

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("separator : %w", ctx.Err())
		case msg, ok := <-input:
			if !ok {
				return nil
			}
			select {
			case output[chanInd] <- msg:
			case <-ctx.Done():
				return fmt.Errorf("separator : %w", ctx.Err())
			}

			chanInd = (chanInd + 1) % len(output)
		}
	}
}
