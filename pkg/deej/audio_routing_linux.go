package deej

import (
	"errors"

	"go.uber.org/zap"
)

// per-application output routing is only implemented on Windows
func routeProcessesToDevice(logger *zap.SugaredLogger, pids []uint32, targetSubstr string) ([]uint32, error) {
	return nil, errors.New("game routing is not supported on this platform")
}

// listRenderDevices is only implemented on Windows
func listRenderDevices() []string {
	return nil
}
