package conveyer

import (
	"errors"
	"fmt"
)

var ErrPipelineClosed = errors.New("pipeline channels closed")

func (p *Pipeline) Send(input string, data string) error {
	p.lock.RLock()
	defer p.lock.RUnlock()

	stream, exists := p.streams[input]
	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	if p.isClosed {
		return ErrPipelineClosed
	}

	stream <- data

	return nil
}

func (p *Pipeline) Recv(output string) (string, error) {
	p.lock.RLock()
	stream, exists := p.streams[output]
	p.lock.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	msg, isOpen := <-stream
	if !isOpen {
		return UndefinedValue, nil
	}

	return msg, nil
}
