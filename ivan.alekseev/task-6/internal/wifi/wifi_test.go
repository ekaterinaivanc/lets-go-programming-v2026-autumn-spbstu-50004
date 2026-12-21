package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWiFi "github.com/alekseev-ii/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces error")

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("testNew", func(t *testing.T) {
		t.Parallel()

		myWiFi.New(NewWiFiHandle(t))
	})
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	mac, err := net.ParseMAC("01:02:03:04:05:06")
	require.NoError(t, err)

	testCases := []struct {
		name    string
		ifaces  []*wifi.Interface
		retErr  error
		want    []net.HardwareAddr
		wantErr bool
	}{
		{
			name:    "success",
			ifaces:  []*wifi.Interface{{HardwareAddr: mac}},
			retErr:  nil,
			want:    []net.HardwareAddr{mac},
			wantErr: false,
		},
		{
			name:    "interfaces error",
			ifaces:  nil,
			retErr:  errInterfaces,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty interfaces",
			ifaces:  []*wifi.Interface{},
			retErr:  nil,
			want:    []net.HardwareAddr{},
			wantErr: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mock := NewWiFiHandle(t)
			mock.On("Interfaces").Return(testCase.ifaces, testCase.retErr)

			got, err := myWiFi.New(mock).GetAddresses()

			if testCase.wantErr {
				require.ErrorIs(t, err, testCase.retErr)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.want, got)
			}
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		ifaces  []*wifi.Interface
		retErr  error
		want    []string
		wantErr bool
	}{
		{
			name:    "success",
			ifaces:  []*wifi.Interface{{Name: "wlan0"}, {Name: "wlan1"}},
			retErr:  nil,
			want:    []string{"wlan0", "wlan1"},
			wantErr: false,
		},
		{
			name:    "interfaces error",
			ifaces:  nil,
			retErr:  errInterfaces,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty interfaces",
			ifaces:  []*wifi.Interface{},
			retErr:  nil,
			want:    []string{},
			wantErr: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mock := NewWiFiHandle(t)
			mock.On("Interfaces").Return(testCase.ifaces, testCase.retErr)

			got, err := myWiFi.New(mock).GetNames()

			if testCase.wantErr {
				require.ErrorIs(t, err, testCase.retErr)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.want, got)
			}
		})
	}
}
