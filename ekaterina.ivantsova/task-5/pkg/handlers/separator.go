package handlers

import (
	"context"
	"errors"
)

var ErrNoOutputChannels = errors.New("no output channels provided")

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return ErrNoOutputChannels
	}

	messageIndex := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case message, isOpen := <-input:
			if !isOpen {
				return nil
			}

			targetChan := outputs[messageIndex%len(outputs)]
			messageIndex++

			select {
			case <-ctx.Done():
				return nil
			case targetChan <- message:
			}
		}
	}
}
