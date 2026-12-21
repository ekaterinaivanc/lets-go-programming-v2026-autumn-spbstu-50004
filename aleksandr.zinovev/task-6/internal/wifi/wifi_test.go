package wifi_test

import (
	"errors"
	"net"
	"testing"

	mywifi "github.com/FShaaM/task-6/internal/wifi"
	mdlayherwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfacesFailed = errors.New("interfaces lookup failed")

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	firstMAC, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	secondMAC, err := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)

	type testCase struct {
		name          string
		interfaces    []*mdlayherwifi.Interface
		mockErr       error
		expectedAddrs []net.HardwareAddr
		expectedErr   error
		errContains   string
	}

	testCases := []testCase{
		{
			name: "success",
			interfaces: []*mdlayherwifi.Interface{
				{HardwareAddr: firstMAC},
				{HardwareAddr: secondMAC},
			},
			expectedAddrs: []net.HardwareAddr{firstMAC, secondMAC},
		},
		{
			name:          "empty interfaces",
			interfaces:    []*mdlayherwifi.Interface{},
			expectedAddrs: []net.HardwareAddr{},
		},
		{
			name:        "interfaces error",
			mockErr:     errInterfacesFailed,
			expectedErr: errInterfacesFailed,
			errContains: "getting interfaces",
		},
	}

	for _, currentCase := range testCases {
		t.Run(currentCase.name, func(subTest *testing.T) {
			subTest.Parallel()

			mockHandle := NewWiFiHandle(subTest)
			mockHandle.On("Interfaces").Return(currentCase.interfaces, currentCase.mockErr).Once()

			service := mywifi.New(mockHandle)
			actualAddrs, err := service.GetAddresses()

			if currentCase.errContains != "" {
				require.Error(subTest, err)
				require.ErrorContains(subTest, err, currentCase.errContains)

				if currentCase.expectedErr != nil {
					require.ErrorIs(subTest, err, currentCase.expectedErr)
				}

				require.Nil(subTest, actualAddrs)
			} else {
				require.NoError(subTest, err)
				require.ElementsMatch(subTest, currentCase.expectedAddrs, actualAddrs)
			}
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name          string
		interfaces    []*mdlayherwifi.Interface
		mockErr       error
		expectedNames []string
		expectedErr   error
		errContains   string
	}

	testCases := []testCase{
		{
			name: "success",
			interfaces: []*mdlayherwifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			expectedNames: []string{"wlan0", "wlan1"},
		},
		{
			name:          "empty interfaces",
			interfaces:    []*mdlayherwifi.Interface{},
			expectedNames: []string{},
		},
		{
			name:        "interfaces error",
			mockErr:     errInterfacesFailed,
			expectedErr: errInterfacesFailed,
			errContains: "getting interfaces",
		},
	}

	for _, currentCase := range testCases {
		t.Run(currentCase.name, func(subTest *testing.T) {
			subTest.Parallel()

			mockHandle := NewWiFiHandle(subTest)
			mockHandle.On("Interfaces").Return(currentCase.interfaces, currentCase.mockErr).Once()

			service := mywifi.New(mockHandle)
			actualNames, err := service.GetNames()

			if currentCase.errContains != "" {
				require.Error(subTest, err)
				require.ErrorContains(subTest, err, currentCase.errContains)

				if currentCase.expectedErr != nil {
					require.ErrorIs(subTest, err, currentCase.expectedErr)
				}

				require.Nil(subTest, actualNames)
			} else {
				require.NoError(subTest, err)
				require.ElementsMatch(subTest, currentCase.expectedNames, actualNames)
			}
		})
	}
}
