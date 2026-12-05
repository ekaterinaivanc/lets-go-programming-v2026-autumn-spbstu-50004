package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	decoratorPrefix   = "decorated: "
	noDecoratorSubstr = "no decorator"
)

var ErrCannotBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case rawMessage, isOpen := <-input:
			if !isOpen {
				return nil
			}

			if strings.Contains(rawMessage, noDecoratorSubstr) {
				return ErrCannotBeDecorated
			}

			decoratedMessage := rawMessage

			if !strings.HasPrefix(rawMessage, decoratorPrefix) {
				decoratedMessage = decoratorPrefix + rawMessage
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- decoratedMessage:
			}
		}
	}
}
