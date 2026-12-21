package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"ahrameev.vladislav/task-6/internal/wifi"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errExpected = errors.New("ExpectedError")

type rowTestWiFi struct {
	addrs       []string
	errExpected error
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}

func parseMACs(macStr []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStr))

	for _, addr := range macStr {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func mockIfaces(addrs []string) []*mdwifi.Interface {
	interfaces := make([]*mdwifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &mdwifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("eth%d", i+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	wifiTestTable := []rowTestWiFi{
		{
			addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
		},
		{
			errExpected: errExpected,
		},
	}

	for _, row := range wifiTestTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			wifiService := wifi.New(mockWiFi)

			mockWiFi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

			actualAddrs, err := wifiService.GetAddresses()

			if row.errExpected != nil {
				require.Error(t, err)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, parseMACs(row.addrs), actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	wifiTestTable := []rowTestWiFi{
		{
			addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
		},
		{
			errExpected: errExpected,
		},
	}

	for _, row := range wifiTestTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			wifiService := wifi.New(mockWiFi)

			mockWiFi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

			actualNames, err := wifiService.GetNames()

			if row.errExpected != nil {
				require.Error(t, err)
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)

			expectedNames := make([]string, 0, len(row.addrs))
			for j := range row.addrs {
				expectedNames = append(expectedNames, fmt.Sprintf("eth%d", j+1))
			}

			require.Equal(t, expectedNames, actualNames)
		})
	}
}
