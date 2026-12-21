package conveyer

import (
	"errors"
	"fmt"
)

var errStopped = errors.New("conveyer is stopped")

func (c *Conveyer) Send(channelName string, payload string) error {
	c.stateMu.RLock()
	channel, ok := c.registry[channelName]
	c.stateMu.RUnlock()

	if !ok {
		return ErrChanNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.shutdownCh:
		return fmt.Errorf("send: %w", errStopped)
	default:
	}

	select {
	case <-c.shutdownCh:
		return fmt.Errorf("send: %w", errStopped)
	case channel <- payload:
		return nil
	}
}

func (c *Conveyer) Recv(channelName string) (string, error) {
	c.stateMu.RLock()
	channel, ok := c.registry[channelName]
	c.stateMu.RUnlock()

	if !ok {
		return "", ErrChanNotFound
	}

	val, open := <-channel
	if !open {
		return UndefinedOutput, nil
	}

	return val, nil
}
