package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	wifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/knopkloop/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errWiFiFailed = errors.New("wifi interfaces error")

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		macAddrs      []string
		interfacesErr error
		expectError   bool
	}{
		{
			name:          "success",
			macAddrs:      []string{"02:42:ac:11:00:02", "08:00:27:8e:15:3a"},
			interfacesErr: nil,
			expectError:   false,
		},
		{
			name:          "empty interfaces",
			macAddrs:      []string{},
			interfacesErr: nil,
			expectError:   false,
		},
		{
			name:          "interfaces error",
			macAddrs:      nil,
			interfacesErr: errWiFiFailed,
			expectError:   true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			mockWifi.On("Interfaces").Return(mockIfaces(testCase.macAddrs), testCase.interfacesErr).Once()

			actualAddrs, err := wifiService.GetAddresses()

			if testCase.expectError {
				require.ErrorIs(t, err, testCase.interfacesErr)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.ElementsMatch(t, parseMACs(testCase.macAddrs), actualAddrs)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		macAddrs      []string
		interfacesErr error
		expectedNames []string
		expectError   bool
	}{
		{
			name:          "success",
			macAddrs:      []string{"02:42:ac:11:00:02", "08:00:27:8e:15:3a"},
			interfacesErr: nil,
			expectedNames: []string{"eth1", "eth2"},
			expectError:   false,
		},
		{
			name:          "empty interfaces",
			macAddrs:      []string{},
			interfacesErr: nil,
			expectedNames: []string{},
			expectError:   false,
		},
		{
			name:          "interfaces error",
			macAddrs:      nil,
			interfacesErr: errWiFiFailed,
			expectedNames: nil,
			expectError:   true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			mockWifi.On("Interfaces").Return(mockIfaces(testCase.macAddrs), testCase.interfacesErr).Once()

			actualNames, err := wifiService.GetNames()

			if testCase.expectError {
				require.ErrorIs(t, err, testCase.interfacesErr)
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.ElementsMatch(t, testCase.expectedNames, actualNames)
		})
	}
}

func mockIfaces(addrs []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for idx, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &wifi.Interface{
			Index:        idx + 1,
			Name:         fmt.Sprintf("eth%d", idx+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func parseMACs(macStrs []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStrs))

	for _, addr := range macStrs {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}
