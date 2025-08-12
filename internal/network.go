package internal

import (
	"errors"
	"net"
)

var ErrCannotGetNetworkInterfaces = errors.New("error getting network interfaces")
var ErrUnknownMacAddress = errors.New("unknown mac address")

func GetMacAddress() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", errors.Join(err, ErrCannotGetNetworkInterfaces)
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback == 0 && iface.HardwareAddr != nil {
			mac := iface.HardwareAddr.String()
			if mac != "" {
				return mac, nil
			}
		}
	}
	return "", ErrUnknownMacAddress
}
