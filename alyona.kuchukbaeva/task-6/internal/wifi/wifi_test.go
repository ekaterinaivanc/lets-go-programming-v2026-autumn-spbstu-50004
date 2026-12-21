package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	mywifi "github.com/SoundwaveAI/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfacesFailure = errors.New("interfaces failure")

func parseTestMAC(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(macStr)
	require.NoError(t, err)

	return addr
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		ifaces  []*wifi.Interface
		want    []net.HardwareAddr
		wantErr error
	}{
		{
			name: "success",
			ifaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: parseTestMAC(t, "00:11:22:33:44:55")},
				{Name: "wlan1", HardwareAddr: parseTestMAC(t, "aa:bb:cc:dd:ee:ff")},
			},
			want:    []net.HardwareAddr{parseTestMAC(t, "00:11:22:33:44:55"), parseTestMAC(t, "aa:bb:cc:dd:ee:ff")},
			wantErr: nil,
		},
		{
			name:    "empty",
			ifaces:  nil,
			want:    []net.HardwareAddr{},
			wantErr: nil,
		},
		{
			name:    "interfaces error",
			ifaces:  nil,
			want:    nil,
			wantErr: errInterfacesFailure,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewMockWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(testCase.ifaces, testCase.wantErr).Once()

			service := mywifi.New(mockWiFi)

			addrs, err := service.GetAddresses()

			if testCase.wantErr != nil {
				require.ErrorIs(t, err, testCase.wantErr)
				require.Nil(t, addrs)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.want, addrs)
			}

			mockWiFi.AssertExpectations(t)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		ifaces  []*wifi.Interface
		want    []string
		wantErr error
	}{
		{
			name: "success",
			ifaces: []*wifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want:    []string{"wlan0", "wlan1"},
			wantErr: nil,
		},
		{
			name:    "empty",
			ifaces:  nil,
			want:    []string{},
			wantErr: nil,
		},
		{
			name:    "interfaces error",
			ifaces:  nil,
			want:    nil,
			wantErr: errInterfacesFailure,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewMockWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(testCase.ifaces, testCase.wantErr).Once()

			service := mywifi.New(mockWiFi)

			names, err := service.GetNames()

			if testCase.wantErr != nil {
				require.ErrorIs(t, err, testCase.wantErr)
				require.Nil(t, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.want, names)
			}

			mockWiFi.AssertExpectations(t)
		})
	}
}
