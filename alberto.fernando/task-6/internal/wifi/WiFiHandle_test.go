package wifi_test

import "github.com/mdlayher/wifi"

type handleMock struct {
	interfaces []*wifi.Interface
	err        error
	calls      int
}

func (m *handleMock) Interfaces() ([]*wifi.Interface, error) {
	m.calls++

	return m.interfaces, m.err
}
