package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	prefix      = "decorated: "
	noDecorator = "no decorator"
)

var errNoDecorator = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("decorator : %w", ctx.Err())
		case msg, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(msg, noDecorator) {
				return errNoDecorator
			}

			if !strings.HasPrefix(msg, prefix) {
				msg = prefix + msg
			}
			select {
			case output <- msg:
			case <-ctx.Done():
				return fmt.Errorf("decorator : %w", ctx.Err())
			}
		}
	}
}
