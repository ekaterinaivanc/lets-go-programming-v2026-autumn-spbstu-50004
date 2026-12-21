package handlers

import "context"

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	count := len(outputs)
	if count == 0 {
		drainInput(ctx, input)

		return nil
	}

	cursor := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, opened := <-input:
			if !opened {
				return nil
			}

			dest := outputs[cursor]
			cursor++

			if cursor == count {
				cursor = 0
			}

			select {
			case dest <- msg:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func drainInput(ctx context.Context, src <-chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, opened := <-src:
			if !opened {
				return
			}
		}
	}
}
