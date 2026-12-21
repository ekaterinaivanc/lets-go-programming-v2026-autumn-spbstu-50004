package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	appwifi "github.com/ryouta25/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfacesLoad = errors.New("failed to load wifi interfaces")

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	cases := []struct {
		title     string
		macList   []string
		returnErr error
		wantErr   bool
	}{
		{
			title:     "valid interfaces",
			macList:   []string{"02:42:ac:11:00:05", "08:00:27:8e:15:4b"},
			returnErr: nil,
			wantErr:   false,
		},
		{
			title:     "no interfaces",
			macList:   []string{},
			returnErr: nil,
			wantErr:   false,
		},
		{
			title:     "handle error",
			macList:   nil,
			returnErr: errInterfacesLoad,
			wantErr:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			srv := appwifi.New(mockHandle)

			mockHandle.On("Interfaces").Return(buildMockInterfaces(tc.macList), tc.returnErr).Once()

			gotAddrs, err := srv.GetAddresses()

			if tc.wantErr {
				require.ErrorIs(t, err, tc.returnErr)
				require.Nil(t, gotAddrs)

				return
			}

			require.NoError(t, err)
			require.ElementsMatch(t, parseHardwareAddrs(tc.macList), gotAddrs)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		title     string
		macList   []string
		returnErr error
		wantNames []string
		wantErr   bool
	}{
		{
			title:     "valid interfaces",
			macList:   []string{"02:42:ac:11:00:05", "08:00:27:8e:15:4b"},
			returnErr: nil,
			wantNames: []string{"wlan1", "wlan2"},
			wantErr:   false,
		},
		{
			title:     "no interfaces",
			macList:   []string{},
			returnErr: nil,
			wantNames: []string{},
			wantErr:   false,
		},
		{
			title:     "handle error",
			macList:   nil,
			returnErr: errInterfacesLoad,
			wantNames: nil,
			wantErr:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			srv := appwifi.New(mockHandle)

			mockHandle.On("Interfaces").Return(buildMockInterfaces(tc.macList), tc.returnErr).Once()

			gotNames, err := srv.GetNames()

			if tc.wantErr {
				require.ErrorIs(t, err, tc.returnErr)
				require.Nil(t, gotNames)

				return
			}

			require.NoError(t, err)
			require.ElementsMatch(t, tc.wantNames, gotNames)
		})
	}
}

func buildMockInterfaces(macList []string) []*wifi.Interface {
	result := make([]*wifi.Interface, 0, len(macList))

	for i, rawMAC := range macList {
		parsed := parseSingleMAC(rawMAC)
		if parsed == nil {
			continue
		}

		result = append(result, &wifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("wlan%d", i+1),
			HardwareAddr: parsed,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		})
	}

	return result
}

func parseHardwareAddrs(macList []string) []net.HardwareAddr {
	result := make([]net.HardwareAddr, 0, len(macList))

	for _, rawMAC := range macList {
		result = append(result, parseSingleMAC(rawMAC))
	}

	return result
}

func parseSingleMAC(rawMAC string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(rawMAC)
	if err != nil {
		return nil
	}

	return hwAddr
}
