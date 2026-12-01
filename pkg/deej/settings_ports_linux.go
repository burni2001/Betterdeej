package deej

import "path/filepath"

// listSerialPorts returns the serial devices that usually belong to an arduino board
func listSerialPorts() []string {
	ports := []string{}

	for _, pattern := range []string{"/dev/ttyUSB*", "/dev/ttyACM*"} {
		if matches, err := filepath.Glob(pattern); err == nil {
			ports = append(ports, matches...)
		}
	}

	return ports
}
