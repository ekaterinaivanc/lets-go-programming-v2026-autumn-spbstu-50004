package conveyer

import "context"

func (conv *Conveyer) RegisterDecorator(
	decoratorFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreateChan(input)
	outputChan := conv.getOrCreateChan(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return decoratorFn(ctx, inputChan, outputChan)
	})
}

func (conv *Conveyer) RegisterMultiplexer(
	multiplexerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChans := make([]chan string, len(inputs))

	for index, channelName := range inputs {
		inputChans[index] = conv.getOrCreateChan(channelName)
	}

	outputChan := conv.getOrCreateChan(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return multiplexerFn(ctx, inputChans, outputChan)
	})
}

func (conv *Conveyer) RegisterSeparator(
	separatorFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreateChan(input)
	outputChans := make([]chan string, len(outputs))

	for index, channelName := range outputs {
		outputChans[index] = conv.getOrCreateChan(channelName)
	}

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return separatorFn(ctx, inputChan, outputChans)
	})
}
