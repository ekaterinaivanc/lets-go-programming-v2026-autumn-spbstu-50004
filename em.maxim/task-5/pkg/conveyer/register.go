package conveyer

import "context"

func (p *Pipeline) RegisterDecorator(handler DecoratorFunc, input string, output string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	inCh := p.ensureChan(input)
	outCh := p.ensureChan(output)

	p.tasks = append(p.tasks, func(ctx context.Context) error {
		return handler(ctx, inCh, outCh)
	})
}

func (p *Pipeline) RegisterMultiplexer(handler MultiplexerFunc, inputs []string, output string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	inChs := make([]chan string, 0, len(inputs))
	for _, id := range inputs {
		inChs = append(inChs, p.ensureChan(id))
	}

	outCh := p.ensureChan(output)

	p.tasks = append(p.tasks, func(ctx context.Context) error {
		return handler(ctx, inChs, outCh)
	})
}

func (p *Pipeline) RegisterSeparator(handler SeparatorFunc, input string, outputs []string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	inCh := p.ensureChan(input)

	outChs := make([]chan string, 0, len(outputs))
	for _, id := range outputs {
		outChs = append(outChs, p.ensureChan(id))
	}

	p.tasks = append(p.tasks, func(ctx context.Context) error {
		return handler(ctx, inCh, outChs)
	})
}
