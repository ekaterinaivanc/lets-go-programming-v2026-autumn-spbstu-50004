package conveyer

import "context"

func (p *Pipeline) RegisterDecorator(action DecoratorFunc, input string, output string) {
	p.lock.Lock()
	defer p.lock.Unlock()

	src := p.getOrCreateStream(input)
	dst := p.getOrCreateStream(output)

	p.workers = append(p.workers, func(ctx context.Context) error {
		return action(ctx, src, dst)
	})
}

func (p *Pipeline) RegisterMultiplexer(action MultiplexerFunc, inputs []string, output string) {
	p.lock.Lock()
	defer p.lock.Unlock()

	sources := p.collectStreams(inputs)
	dst := p.getOrCreateStream(output)

	p.workers = append(p.workers, func(ctx context.Context) error {
		return action(ctx, sources, dst)
	})
}

func (p *Pipeline) RegisterSeparator(action SeparatorFunc, input string, outputs []string) {
	p.lock.Lock()
	defer p.lock.Unlock()

	src := p.getOrCreateStream(input)
	destinations := p.collectStreams(outputs)

	p.workers = append(p.workers, func(ctx context.Context) error {
		return action(ctx, src, destinations)
	})
}

func (p *Pipeline) collectStreams(names []string) []chan string {
	result := make([]chan string, len(names))
	for i, name := range names {
		result[i] = p.getOrCreateStream(name)
	}

	return result
}
