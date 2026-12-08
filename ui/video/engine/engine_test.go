package engine_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui/video/engine"
)

// fakeEngine is an engine written with the names of this package alone,
// as a module outside mygo writes one.
type fakeEngine struct {
	wake   func()
	seeks  []time.Duration
	pauses int
	closed bool
}

var _ engine.Engine = (*fakeEngine)(nil)

func (f *fakeEngine) SetWake(wake func()) { f.wake = wake }
func (f *fakeEngine) Frame(t time.Time) (engine.Picture, bool, bool) {
	s := &engine.Surface{Format: engine.SurfaceBGRA, Matrix: engine.BT709 + engine.FullRange}
	s.Planes[0] = engine.Plane{}
	return engine.Picture{Surface: s}, false, false
}
func (f *fakeEngine) Interval() time.Duration      { return 0 }
func (f *fakeEngine) State() (engine.State, error) { return engine.Loading, nil }
func (f *fakeEngine) Size() (w, h int)             { return 0, 0 }
func (f *fakeEngine) Duration() time.Duration      { return 3 * time.Second }
func (f *fakeEngine) Position() time.Duration      { return 0 }
func (f *fakeEngine) Play()                        {}
func (f *fakeEngine) Pause()                       { f.pauses++ }
func (f *fakeEngine) Seek(d time.Duration)         { f.seeks = append(f.seeks, d) }
func (f *fakeEngine) SetLoop(bool)                 {}
func (f *fakeEngine) SetRate(float64)              {}
func (f *fakeEngine) SetVolume(float64)            {}
func (f *fakeEngine) SetMuted(bool)                {}
func (f *fakeEngine) Close() error                 { f.closed = true; return nil }

func TestNewPlayerDrivesEngine(t *testing.T) {
	f := &fakeEngine{}
	p := engine.NewPlayer(f)
	if f.wake == nil {
		t.Fatal("NewPlayer did not give the engine its wake")
	}
	p.Seek(2 * time.Second)
	if len(f.seeks) != 1 || f.seeks[0] != 2*time.Second {
		t.Fatalf("seeks = %v, want [2s]", f.seeks)
	}
	p.Close()
	if !f.closed {
		t.Fatal("Close did not close the engine")
	}
	if f.wake != nil {
		t.Fatal("Close did not clear the engine's wake")
	}
}
