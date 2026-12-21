package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

type WiFiHandle interface {
	Interfaces() ([]*wifi.Interface, error)
}

type WiFiService struct {
	WiFi WiFiHandle
}

func New(handle WiFiHandle) WiFiService {
	return WiFiService{WiFi: handle}
}

func (srv WiFiService) GetAddresses() ([]net.HardwareAddr, error) {
	ifaces, err := srv.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("fetch interfaces: %w", err)
	}

	hwAddrs := make([]net.HardwareAddr, 0, len(ifaces))

	for _, item := range ifaces {
		hwAddrs = append(hwAddrs, item.HardwareAddr)
	}

	return hwAddrs, nil
}

func (srv WiFiService) GetNames() ([]string, error) {
	ifaces, err := srv.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("fetch interfaces: %w", err)
	}

	ifaceNames := make([]string, 0, len(ifaces))

	for _, item := range ifaces {
		ifaceNames = append(ifaceNames, item.Name)
	}

	return ifaceNames, nil
}
