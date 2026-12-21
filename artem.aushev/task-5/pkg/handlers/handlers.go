package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	targetPrefix = "decorated: "
	skipMarker   = "no decorator"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, opened := <-input:
			if !opened {
				return nil
			}

			if strings.Contains(msg, skipMarker) {
				return ErrCantBeDecorated
			}

			var formatted string
			if strings.HasPrefix(msg, targetPrefix) {
				formatted = msg
			} else {
				formatted = targetPrefix + msg
			}

			select {
			case output <- formatted:
			case <-ctx.Done():
				return nil
			}
		}
	}
}
