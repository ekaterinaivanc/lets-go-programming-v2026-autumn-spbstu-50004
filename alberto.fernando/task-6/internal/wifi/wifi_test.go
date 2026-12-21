package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	"github.com/mdlayher/wifi"

	service "github.com/AlbertoFernando10/lets-go-programming-v2026-autumn-spbstu-50004/alberto.fernando/task-6/internal/wifi"
)

var errDriver = errors.New("driver not responding")

func check[T any](t *testing.T, mock *handleMock, got T, err error, want T) {
	t.Helper()

	if mock.calls != 1 {
		t.Fatalf("Interfaces called %d times, want 1", mock.calls)
	}

	if !errors.Is(err, mock.err) {
		t.Fatalf("error = %v, want %v", err, mock.err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("result = %#v, want %#v", got, want)
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	macOne := net.HardwareAddr{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01}
	macTwo := net.HardwareAddr{0xde, 0xad, 0xbe, 0xef, 0x00, 0x02}

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		err        error
		want       []net.HardwareAddr
	}{
		{
			name:       "two interfaces",
			interfaces: []*wifi.Interface{{HardwareAddr: macOne}, {HardwareAddr: macTwo}},
			want:       []net.HardwareAddr{macOne, macTwo},
		},
		{name: "no interfaces", want: []net.HardwareAddr{}},
		{name: "driver error", err: errDriver},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mock := &handleMock{interfaces: tc.interfaces, err: tc.err}
			got, err := service.New(mock).GetAddresses()
			check(t, mock, got, err, tc.want)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		err        error
		want       []string
	}{
		{
			name:       "two interfaces",
			interfaces: []*wifi.Interface{{Name: "wlp2s0"}, {Name: "wlan1"}},
			want:       []string{"wlp2s0", "wlan1"},
		},
		{name: "no interfaces", want: []string{}},
		{name: "driver error", err: errDriver},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mock := &handleMock{interfaces: tc.interfaces, err: tc.err}
			got, err := service.New(mock).GetNames()
			check(t, mock, got, err, tc.want)
		})
	}
}
