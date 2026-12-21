package handlers

import (
	"context"
	"errors"
)

const startRoundRobin = 0

var ErrNoOutputChannels = errors.New("no output channels provided")

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return ErrNoOutputChannels
	}

	idx := startRoundRobin

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[idx%len(outputs)]
			idx++

			select {
			case <-ctx.Done():
				return nil
			case target <- data:
			}
		}
	}
}
