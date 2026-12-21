package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	prefix          = "decorated: "
	noDecoratorMark = "no decorator"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case val, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(val, noDecoratorMark) {
				return ErrCantBeDecorated
			}

			result := val
			if !strings.HasPrefix(val, prefix) {
				result = prefix + val
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- result:
			}
		}
	}
}
