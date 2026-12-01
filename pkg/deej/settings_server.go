package deej

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net"
	"net/http"
	"os/exec"
	"sort"
	"strings"
	"sync"

	"go.uber.org/zap"

	"github.com/omriharel/deej/pkg/deej/util"
)

// settingsServer serves the settings page on the loopback interface only. every URL carries a random
// token, so other web pages (or other local users guessing ports) can't read or change the config
type settingsServer struct {
	deej   *Deej
	logger *zap.SugaredLogger

	startOnce sync.Once
	startErr  error
	baseURL   string
	token     string
	writeLock sync.Mutex
}

func newSettingsServer(d *Deej) *settingsServer {
	return &settingsServer{deej: d, logger: d.logger.Named("settings")}
}

// open starts the server on first use and opens the page in the default browser
func (s *settingsServer) open() error {
	s.startOnce.Do(func() { s.startErr = s.start() })
	if s.startErr != nil {
		return s.startErr
	}

	return openInBrowser(s.baseURL)
}

func (s *settingsServer) start() error {
	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		return fmt.Errorf("generate token: %w", err)
	}
	s.token = hex.EncodeToString(tokenBytes)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	port := listener.Addr().(*net.TCPAddr).Port
	prefix := "/" + s.token + "/"
	s.baseURL = fmt.Sprintf("http://127.0.0.1:%d%s", port, prefix)

	mux := http.NewServeMux()
	mux.HandleFunc(prefix, s.handlePage)
	mux.HandleFunc(prefix+"api/config", s.handleConfig)
	mux.HandleFunc(prefix+"api/hints", s.handleHints)

	go func() {
		if err := http.Serve(listener, s.guard(mux)); err != nil {
			s.logger.Warnw("Settings server stopped", "error", err)
		}
	}()

	s.logger.Infow("Settings server listening", "port", port)

	return nil
}

// guard rejects requests whose Host header isn't the loopback address (DNS rebinding protection)
func (s *settingsServer) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *settingsServer) handlePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/"+s.token+"/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(settingsPageHTML))
}

func (s *settingsServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.currentSettings())

	case http.MethodPut:
		var payload settingsPayload
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON: " + err.Error()})
			return
		}

		if err := payload.validate(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		if err := s.save(&payload); err != nil {
			s.logger.Warnw("Failed to save settings", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// currentSettings reads the values as written in config.yaml (not the lowercased runtime copies)
func (s *settingsServer) currentSettings() settingsPayload {
	uc := s.deej.config.userConfig

	noise := strings.ToLower(uc.GetString(configKeyNoiseReductionLevel))
	if noise != "low" && noise != "high" {
		noise = "default"
	}

	return settingsPayload{
		SliderMapping: uc.GetStringMapStringSlice(configKeySliderMapping),
		InvertSliders: uc.GetBool(configKeyInvertSliders),
		COMPort:       uc.GetString(configKeyCOMPort),
		BaudRate:      uc.GetInt(configKeyBaudRate),
		NoiseLevel:    noise,
		GameDevices:   uc.GetStringSlice(configKeyGameDevices),
		GamePaths:     uc.GetStringSlice(configKeyGamePaths),
		GameExclude:   uc.GetStringSlice(configKeyGameExclude),
		RouteTarget:   uc.GetString(configKeyRouteTargetDevice),
	}
}

// save rewrites config.yaml in place (keeping comments); the file watcher then applies the changes live
func (s *settingsServer) save(payload *settingsPayload) error {
	s.writeLock.Lock()
	defer s.writeLock.Unlock()

	original, err := ioutil.ReadFile(userConfigFilepath)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	updated, err := applySettingsToYAML(original, payload)
	if err != nil {
		return err
	}

	if err := ioutil.WriteFile(userConfigFilepath+".bak", original, 0644); err != nil {
		return fmt.Errorf("write backup: %w", err)
	}

	if err := ioutil.WriteFile(userConfigFilepath, updated, 0644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	s.logger.Info("Saved settings to config file")

	return nil
}

// handleHints returns suggestions for the page's drop-downs
func (s *settingsServer) handleHints(w http.ResponseWriter, r *http.Request) {
	sessionNames := map[string]bool{}
	deviceNames := map[string]bool{}

	if sm := s.deej.sessions; sm != nil {
		sm.lock.Lock()
		for key, sessions := range sm.m {
			sessionNames[key] = true

			for _, session := range sessions {
				if info, ok := session.(gameInfo); ok && info.DeviceName() != "" {
					deviceNames[info.DeviceName()] = true
				}
			}
		}
		sm.lock.Unlock()
	}

	for _, name := range listRenderDevices() {
		deviceNames[name] = true
	}

	for _, special := range []string{
		masterSessionName, inputSessionName, systemSessionName,
		specialTargetTransformPrefix + specialTargetCurrentWindow,
		specialTargetTransformPrefix + specialTargetAllUnmapped,
		specialTargetTransformPrefix + specialTargetGames,
	} {
		sessionNames[special] = true
	}

	writeJSON(w, http.StatusOK, map[string][]string{
		"targets":   sortedKeys(sessionNames),
		"devices":   sortedKeys(deviceNames),
		"com_ports": listSerialPorts(),
	})
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	return keys
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func openInBrowser(url string) error {
	var command *exec.Cmd
	if util.Linux() {
		command = exec.Command("xdg-open", url)
	} else {
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}

	if err := command.Start(); err != nil {
		return fmt.Errorf("open browser: %w", err)
	}

	go func() {
		_ = command.Wait()
	}()

	return nil
}
