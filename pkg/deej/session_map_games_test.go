package deej

import "testing"

type fakeGameSession struct {
	baseSession
}

func (s *fakeGameSession) GetVolume() float32      { return 0 }
func (s *fakeGameSession) SetVolume(float32) error { return nil }
func (s *fakeGameSession) Release()                {}

func newFakeGameSession(name, device, exePath string) *fakeGameSession {
	return &fakeGameSession{baseSession{name: name, deviceName: device, exePath: exePath}}
}

func TestIsGame(t *testing.T) {
	config := &CanonicalConfig{}
	config.GameDetection.Devices = []string{"cable input"}
	config.GameDetection.Paths = []string{`\steamapps\common\`}
	config.GameDetection.Exclude = []string{"discord.exe"}

	m := &sessionMap{deej: &Deej{config: config}}

	cases := []struct {
		name    string
		session Session
		want    bool
	}{
		{"on cable device", newFakeGameSession("game.exe", "CABLE Input (VB-Audio Virtual Cable)", ""), true},
		{"in steam library", newFakeGameSession("game.exe", "Headset (Realtek)", `D:\SteamLibrary\steamapps\common\Game\game.exe`), true},
		{"normal app", newFakeGameSession("chrome.exe", "Headset (Realtek)", `C:\Program Files\Google\Chrome\chrome.exe`), false},
		{"excluded process on cable", newFakeGameSession("discord.exe", "CABLE Input (VB-Audio Virtual Cable)", ""), false},
		{"unknown device and path", newFakeGameSession("x.exe", "", ""), false},
	}

	for _, tc := range cases {
		if got := m.isGame(tc.session); got != tc.want {
			t.Errorf("%s: isGame = %v, want %v", tc.name, got, tc.want)
		}
	}
}
