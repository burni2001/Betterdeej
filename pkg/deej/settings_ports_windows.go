package deej

import (
	"sort"

	"golang.org/x/sys/windows/registry"
)

// listSerialPorts returns the COM ports Windows currently knows about
func listSerialPorts() []string {
	ports := []string{}

	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DEVICEMAP\SERIALCOMM`, registry.QUERY_VALUE)
	if err != nil {
		return ports
	}
	defer key.Close()

	names, err := key.ReadValueNames(0)
	if err != nil {
		return ports
	}

	for _, name := range names {
		if value, _, err := key.GetStringValue(name); err == nil && value != "" {
			ports = append(ports, value)
		}
	}

	sort.Strings(ports)

	return ports
}
