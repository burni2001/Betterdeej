package deej

import (
	"path"
	"strings"
	"sync"
	"time"

	"github.com/omriharel/deej/pkg/deej/util"
)

const (
	configKeyRouteGames = "route_games_to_cable" // key in preferences.yaml

	// how long to wait after routing before re-scanning, so the moved streams show up on the target device
	rescanDelayAfterRouting = 1500 * time.Millisecond

	// how often sessions are re-scanned while routing is enabled
	routingScanInterval = 10 * time.Second
)

var routingPrefsLock sync.Mutex

// RouteGamesEnabled reports whether the tray toggle for game routing is on (persisted in preferences.yaml)
func (cc *CanonicalConfig) RouteGamesEnabled() bool {
	routingPrefsLock.Lock()
	defer routingPrefsLock.Unlock()

	return cc.internalConfig.GetBool(configKeyRouteGames)
}

// SetRouteGamesEnabled flips the toggle and writes it to preferences.yaml
func (cc *CanonicalConfig) SetRouteGamesEnabled(enabled bool) error {
	routingPrefsLock.Lock()
	defer routingPrefsLock.Unlock()

	cc.internalConfig.Set(configKeyRouteGames, enabled)

	if err := util.EnsureDirExists(internalConfigPath); err != nil {
		return err
	}

	return cc.internalConfig.WriteConfigAs(path.Join(internalConfigPath, internalConfigFilepath))
}

// pidSession is implemented by sessions that belong to a known process
type pidSession interface {
	PID() uint32
}

func containsPid(pids []uint32, pid uint32) bool {
	for _, p := range pids {
		if p == pid {
			return true
		}
	}

	return false
}

// returns the pids of game sessions that don't play on the target device yet and weren't routed before
func routingCandidates(sessions []Session, isGame func(Session) bool, target string, routed map[uint32]bool) []uint32 {
	pids := []uint32{}

	for _, session := range sessions {
		ps, ok := session.(pidSession)
		if !ok {
			continue
		}

		pid := ps.PID()
		if pid == 0 || routed[pid] || containsPid(pids, pid) {
			continue
		}

		info, ok := session.(gameInfo)
		if !ok || strings.Contains(strings.ToLower(info.DeviceName()), target) || !isGame(session) {
			continue
		}

		pids = append(pids, pid)
	}

	return pids
}

// while routing is enabled, re-scan sessions periodically so new games are found without moving a slider
func (m *sessionMap) setupRoutingScan() {
	go func() {
		for range time.Tick(routingScanInterval) {
			if m.deej.config.RouteGamesEnabled() {
				m.refreshSessions(false)
			}
		}
	}()
}

// routes newly detected games to the configured target device (when enabled in the tray menu)
func (m *sessionMap) routeGames(sessions []Session) {
	if !m.deej.config.RouteGamesEnabled() || m.deej.config.RouteTargetDevice == "" {
		return
	}

	target := m.deej.config.RouteTargetDevice

	// forget routed pids that no longer have a session, so a reused pid gets routed again
	for pid := range m.routedPids {
		found := false
		for _, session := range sessions {
			if ps, ok := session.(pidSession); ok && ps.PID() == pid {
				found = true
				break
			}
		}

		if !found {
			delete(m.routedPids, pid)
		}
	}

	pids := routingCandidates(sessions, m.isGame, target, m.routedPids)

	if len(pids) == 0 {
		return
	}

	m.logger.Infow("Routing detected games to target device", "pids", pids, "target", target)

	routed, err := routeProcessesToDevice(m.logger, pids, target)
	if err != nil {
		m.logger.Warnw("Failed to route games to target device", "error", err)
		return
	}

	if m.routedPids == nil {
		m.routedPids = make(map[uint32]bool)
	}

	for _, pid := range routed {
		m.routedPids[pid] = true
	}

	m.logger.Infow("Routed games to target device", "routed", routed)

	if len(routed) > 0 {
		go func() {
			time.Sleep(rescanDelayAfterRouting)
			m.refreshSessions(true)
		}()
	}
}
