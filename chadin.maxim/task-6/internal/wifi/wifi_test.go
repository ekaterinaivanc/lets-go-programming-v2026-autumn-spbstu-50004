package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/maxchadin/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errWifiInterfaces = errors.New("failed to get wifi interfaces")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	macFirst, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	macSecond, err := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)

	testCases := []struct {
		name          string
		interfaces    []*mdwifi.Interface
		mockErr       error
		expectedAddrs []net.HardwareAddr
		expectedErr   error
	}{
		{
			name: "success",
			interfaces: []*mdwifi.Interface{
				{
					Index:        1,
					Name:         "wlan0",
					HardwareAddr: macFirst,
				},
				{
					Index:        2,
					Name:         "wlan1",
					HardwareAddr: macSecond,
				},
			},
			mockErr:       nil,
			expectedAddrs: []net.HardwareAddr{macFirst, macSecond},
			expectedErr:   nil,
		},
		{
			name:          "interfaces error",
			interfaces:    nil,
			mockErr:       errWifiInterfaces,
			expectedAddrs: nil,
			expectedErr:   errWifiInterfaces,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewMockWiFiHandle(t)
			service := wifi.New(mockHandle)

			mockHandle.On("Interfaces").Return(testCase.interfaces, testCase.mockErr).Once()

			addrs, err := service.GetAddresses()
			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, addrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedAddrs, addrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		interfaces    []*mdwifi.Interface
		mockErr       error
		expectedNames []string
		expectedErr   error
	}{
		{
			name: "success",
			interfaces: []*mdwifi.Interface{
				{
					Index: 1,
					Name:  "wlan0",
				},
				{
					Index: 2,
					Name:  "wlan1",
				},
			},
			mockErr:       nil,
			expectedNames: []string{"wlan0", "wlan1"},
			expectedErr:   nil,
		},
		{
			name:          "interfaces error",
			interfaces:    nil,
			mockErr:       errWifiInterfaces,
			expectedNames: nil,
			expectedErr:   errWifiInterfaces,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewMockWiFiHandle(t)
			service := wifi.New(mockHandle)

			mockHandle.On("Interfaces").Return(testCase.interfaces, testCase.mockErr).Once()

			names, err := service.GetNames()
			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedNames, names)
		})
	}
}
