package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	wifi "github.com/emiraydgn/lets-go-programming-v2026-autumn-spbstu-50004/emir.aydogan/task-6/internal/wifi"
)

var errListInterfaces = errors.New("could not list network interfaces")

func TestWiFiServiceListsNamesAndAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0x10, 0x20, 0x30, 0x40, 0x01}
	second := net.HardwareAddr{0x02, 0x10, 0x20, 0x30, 0x40, 0x02}

	handle := NewMockWiFiHandle(t)
	handle.On("Interfaces").Return([]*mdwifi.Interface{
		{Name: "en0", HardwareAddr: first},
		{Name: "en1", HardwareAddr: second},
	}, nil).Twice()

	service := wifi.New(handle)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"en0", "en1"}, names)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestWiFiServiceWithNoInterfaces(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)
	handle.On("Interfaces").Return(nil, nil).Twice()

	service := wifi.New(handle)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{}, names)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{}, addresses)
}

func TestWiFiServiceReturnsInterfaceError(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)
	handle.On("Interfaces").Return(nil, errListInterfaces).Twice()

	service := wifi.New(handle)

	names, err := service.GetNames()
	require.Nil(t, names)
	require.ErrorIs(t, err, errListInterfaces)

	addresses, err := service.GetAddresses()
	require.Nil(t, addresses)
	require.ErrorIs(t, err, errListInterfaces)
}
