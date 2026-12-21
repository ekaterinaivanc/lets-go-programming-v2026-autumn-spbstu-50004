package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChs := make([]chan string, len(inputs))
	for i, name := range inputs {
		inChs[i] = c.getOrCreateChan(name)
	}

	outCh := c.getOrCreateChan(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)

	outChs := make([]chan string, len(outputs))
	for i, name := range outputs {
		outChs[i] = c.getOrCreateChan(name)
	}

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outChs)
	})
}
