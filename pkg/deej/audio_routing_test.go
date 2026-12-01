package deej

import (
	"reflect"
	"testing"
)

type fakePidSession struct {
	baseSession
	pid uint32
}

func (f *fakePidSession) GetVolume() float32      { return 0 }
func (f *fakePidSession) SetVolume(float32) error { return nil }
func (f *fakePidSession) Release()                {}
func (f *fakePidSession) PID() uint32             { return f.pid }

func TestRoutingCandidates(t *testing.T) {
	game := func(pid uint32, device string) Session {
		return &fakePidSession{baseSession{name: "g.exe", deviceName: device}, pid}
	}
	isGame := func(Session) bool { return true }

	sessions := []Session{
		game(10, "Speakers"),            // candidate
		game(11, "CABLE Input (VB)"),    // already on target
		game(12, "Speakers"),            // already routed
		game(10, "Headphones"),          // duplicate pid
		game(0, "Speakers"),             // no pid
	}

	got := routingCandidates(sessions, isGame, "cable input", map[uint32]bool{12: true})
	if want := []uint32{10}; !reflect.DeepEqual(got, want) {
		t.Errorf("candidates = %v, want %v", got, want)
	}
}
