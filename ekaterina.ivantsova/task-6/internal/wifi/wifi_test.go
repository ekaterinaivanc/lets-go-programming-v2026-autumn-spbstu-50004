package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	wifiService "github.com/ekaterinaivanc/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errDevice = errors.New("device list unavailable")

func parseTestMAC(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	hwAddr, errParse := net.ParseMAC(macStr)
	require.NoError(t, errParse)

	return hwAddr
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	macFirst := parseTestMAC(t, "00:11:22:33:44:55")
	macSecond := parseTestMAC(t, "66:77:88:99:aa:bb")

	testTable := []struct {
		testName      string
		interfaces    []*wifi.Interface
		interfacesErr error
		expectedAddrs []net.HardwareAddr
	}{
		{
			testName: "valid_addresses",
			interfaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: macFirst},
				{Name: "wlan1", HardwareAddr: macSecond},
			},
			expectedAddrs: []net.HardwareAddr{macFirst, macSecond},
		},
		{
			testName:      "device_error",
			interfacesErr: errDevice,
		},
	}

	for _, testRow := range testTable {
		t.Run(testRow.testName, func(subT *testing.T) {
			subT.Parallel()

			wifiMock := NewWiFiHandle(subT)
			wifiMock.On("Interfaces").Return(testRow.interfaces, testRow.interfacesErr).Once()

			service := wifiService.New(wifiMock)
			actualAddrs, errCall := service.GetAddresses()

			if testRow.interfacesErr != nil {
				require.ErrorIs(subT, errCall, testRow.interfacesErr)
				require.Nil(subT, actualAddrs)

				return
			}

			require.NoError(subT, errCall)
			require.Equal(subT, testRow.expectedAddrs, actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testTable := []struct {
		testName      string
		interfaces    []*wifi.Interface
		interfacesErr error
		expectedNames []string
	}{
		{
			testName: "valid_names",
			interfaces: []*wifi.Interface{
				{Name: "eth0"},
				{Name: "wlan0"},
			},
			expectedNames: []string{"eth0", "wlan0"},
		},
		{
			testName:      "device_error",
			interfacesErr: errDevice,
		},
	}

	for _, testRow := range testTable {
		t.Run(testRow.testName, func(subT *testing.T) {
			subT.Parallel()

			wifiMock := NewWiFiHandle(subT)
			wifiMock.On("Interfaces").Return(testRow.interfaces, testRow.interfacesErr).Once()

			service := wifiService.New(wifiMock)
			actualNames, errCall := service.GetNames()

			if testRow.interfacesErr != nil {
				require.ErrorIs(subT, errCall, testRow.interfacesErr)
				require.Nil(subT, actualNames)

				return
			}

			require.NoError(subT, errCall)
			require.Equal(subT, testRow.expectedNames, actualNames)
		})
	}
}
