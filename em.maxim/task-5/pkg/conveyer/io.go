package conveyer

import (
	"errors"
	"fmt"
)

var ErrPipelineClosed = errors.New("pipeline channels closed")

func (p *Pipeline) Send(input string, data string) error {
	p.mu.RLock()
	channel, ok := p.channels[input]
	closed := p.closed
	p.mu.RUnlock()

	if !ok {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	if closed {
		return ErrPipelineClosed
	}

	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()

		return ErrPipelineClosed
	}

	channel <- data
	p.mu.RUnlock()

	return nil
}

func (p *Pipeline) Recv(output string) (string, error) {
	p.mu.RLock()
	channel, ok := p.channels[output]
	p.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, open := <-channel
	if !open {
		return UndefinedValue, nil
	}

	return val, nil
}
