package deej

import (
	"strings"
	"testing"
)

func TestApplySettingsToYAMLKeepsComments(t *testing.T) {
	original := "# my slider notes\nslider_mapping:\n  0: master\n  1: chrome.exe\n\n# serial\ncom_port: COM4\nbaud_rate: 9600\nunknown_key: keep-me\n"

	payload := &settingsPayload{
		SliderMapping: map[string][]string{"0": {"master"}, "2": {"a.exe", "b.exe"}},
		COMPort:       "COM7",
		BaudRate:      115200,
		NoiseLevel:    "high",
		GameDevices:   []string{"cable input"},
		RouteTarget:   "cable input",
	}

	if err := payload.validate(); err != nil {
		t.Fatal(err)
	}

	out, err := applySettingsToYAML([]byte(original), payload)
	if err != nil {
		t.Fatal(err)
	}

	text := string(out)
	for _, want := range []string{"# my slider notes", "# serial", "unknown_key: keep-me", "com_port: COM7", "baud_rate: 115200", "noise_reduction: high", "game_routing:", "target_device: cable input"} {
		if !strings.Contains(text, want) {
			t.Errorf("output is missing %q:\n%s", want, text)
		}
	}

	if strings.Contains(text, "chrome.exe") {
		t.Errorf("removed slider 1 is still present:\n%s", text)
	}
}

func TestValidateRejectsBadInput(t *testing.T) {
	base := func() settingsPayload {
		return settingsPayload{SliderMapping: map[string][]string{}, COMPort: "COM4", BaudRate: 9600, NoiseLevel: "default"}
	}

	bad := base()
	bad.BaudRate = 0
	if bad.validate() == nil {
		t.Error("expected error for zero baud rate")
	}

	bad = base()
	bad.SliderMapping = map[string][]string{"x": {"master"}}
	if bad.validate() == nil {
		t.Error("expected error for non-numeric slider index")
	}

	bad = base()
	bad.NoiseLevel = "extreme"
	if bad.validate() == nil {
		t.Error("expected error for unknown noise level")
	}
}
