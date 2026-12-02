package deej

import (
	"github.com/getlantern/systray"

	"github.com/omriharel/deej/pkg/deej/icon"
	"github.com/omriharel/deej/pkg/deej/util"
)

func (d *Deej) initializeTray(onDone func()) {
	logger := d.logger.Named("tray")

	onReady := func() {
		logger.Debug("Tray instance ready")
		d.watchTrayIconRecovery(logger)

		systray.SetTemplateIcon(icon.DeejLogo, icon.DeejLogo)
		systray.SetTitle("deej")
		systray.SetTooltip("deej")

		settings := systray.AddMenuItem("Settings…", "Open the settings page in your browser")
		settingsServer := newSettingsServer(d)

		editConfig := systray.AddMenuItem("Edit config.yaml in editor", "Open config file with notepad")
		editConfig.SetIcon(icon.EditConfig)

		refreshSessions := systray.AddMenuItem("Re-scan audio sessions", "Manually refresh audio sessions if something's stuck")
		refreshSessions.SetIcon(icon.RefreshSessions)

		routeGames := systray.AddMenuItem("Auto change game audio output device", "Send detected games to the virtual cable output")
		if d.config.RouteGamesEnabled() {
			routeGames.Check()
		}
		if util.Linux() {
			routeGames.Hide()
		}

		if d.version != "" {
			systray.AddSeparator()
			versionInfo := systray.AddMenuItem(d.version, "")
			versionInfo.Disable()
		}

		systray.AddSeparator()
		quit := systray.AddMenuItem("Quit", "Stop deej and quit")

		// wait on things to happen
		go func() {
			for {
				select {

				// quit
				case <-quit.ClickedCh:
					logger.Info("Quit menu item clicked, stopping")

					d.signalStop()

				// settings page
				case <-settings.ClickedCh:
					logger.Info("Settings menu item clicked, opening settings page")

					if err := settingsServer.open(); err != nil {
						logger.Warnw("Failed to open settings page", "error", err)
					}

				// edit config
				case <-editConfig.ClickedCh:
					logger.Info("Edit config menu item clicked, opening config for editing")

					editor := "notepad.exe"
					if util.Linux() {
						editor = "gedit"
					}

					if err := util.OpenExternal(logger, editor, userConfigFilepath); err != nil {
						logger.Warnw("Failed to open config file for editing", "error", err)
					}

				// toggle game routing
				case <-routeGames.ClickedCh:
					enabled := !d.config.RouteGamesEnabled()
					if err := d.config.SetRouteGamesEnabled(enabled); err != nil {
						logger.Warnw("Failed to save game routing preference", "error", err)
					}

					if enabled {
						routeGames.Check()
					} else {
						routeGames.Uncheck()
					}

					logger.Infow("Game routing toggled", "enabled", enabled)
					d.sessions.refreshSessions(true)

				// refresh sessions
				case <-refreshSessions.ClickedCh:
					logger.Info("Refresh sessions menu item clicked, triggering session map refresh")

					// performance: the reason that forcing a refresh here is okay is that users can't spam the
					// right-click -> select-this-option sequence at a rate that's meaningful to performance
					d.sessions.refreshSessions(true)
				}
			}
		}()

		// actually start the main runtime
		onDone()
	}

	onExit := func() {
		logger.Debug("Tray exited")
	}

	// start the tray icon
	logger.Debug("Running in tray")
	systray.Run(onReady, onExit)
}

func (d *Deej) stopTray() {
	d.logger.Debug("Quitting tray")
	systray.Quit()
}
