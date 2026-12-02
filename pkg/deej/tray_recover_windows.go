package deej

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/win"
	"go.uber.org/zap"

	"github.com/omriharel/deej/pkg/deej/icon"
)

// walk (used by systray) never re-adds its notification icon after explorer.exe restarts,
// so the tray icon vanishes until deej is restarted. This watches the taskbar window and
// re-adds the icon with the same window, id and callback message walk used.

const (
	walkMainWindowClass = `\o/ Walk_MainWindow_Class \o/`
	walkNotifyMessage   = win.WM_APP // walk's notifyIconMessageId
)

func (d *Deej) watchTrayIconRecovery(logger *zap.SugaredLogger) {
	go func() {
		taskbar := findTaskbar()

		for range time.Tick(2 * time.Second) {
			current := findTaskbar()
			if current == taskbar {
				continue
			}

			taskbar = current
			if current == 0 {
				continue
			}

			logger.Info("Taskbar was recreated, restoring tray icon")

			// the notification area may not accept icons right away
			for attempt := 0; attempt < 10; attempt++ {
				time.Sleep(2 * time.Second)
				if readdTrayIcon(logger) {
					break
				}
			}
		}
	}()
}

func findTaskbar() win.HWND {
	return win.FindWindow(syscall.StringToUTF16Ptr("Shell_TrayWnd"), nil)
}

func readdTrayIcon(logger *zap.SugaredLogger) bool {
	hwnd := win.FindWindow(syscall.StringToUTF16Ptr(walkMainWindowClass), nil)
	if hwnd == 0 {
		logger.Warn("Tray window not found, can't restore tray icon")
		return false
	}

	path := filepath.Join(os.TempDir(), "deej-tray.ico")
	if err := ioutil.WriteFile(path, icon.DeejLogo, 0644); err != nil {
		logger.Warnw("Failed to write tray icon file", "error", err)
		return false
	}
	defer os.Remove(path)

	hIcon := win.LoadImage(0, syscall.StringToUTF16Ptr(path), win.IMAGE_ICON,
		win.GetSystemMetrics(win.SM_CXSMICON), win.GetSystemMetrics(win.SM_CYSMICON), win.LR_LOADFROMFILE)
	if hIcon == 0 {
		logger.Warn("Failed to load tray icon, can't restore it")
		return false
	}

	nid := win.NOTIFYICONDATA{
		HWnd:             hwnd,
		UFlags:           win.NIF_MESSAGE | win.NIF_ICON | win.NIF_TIP,
		UCallbackMessage: walkNotifyMessage,
		HIcon:            win.HICON(hIcon),
	}
	nid.CbSize = uint32(unsafe.Sizeof(nid) - unsafe.Sizeof(win.HICON(0)))
	copy(nid.SzTip[:], syscall.StringToUTF16("deej"))

	if !win.Shell_NotifyIcon(win.NIM_ADD, &nid) {
		return false
	}

	nid.UVersion = win.NOTIFYICON_VERSION
	win.Shell_NotifyIcon(win.NIM_SETVERSION, &nid)

	logger.Info("Tray icon restored")
	return true
}
