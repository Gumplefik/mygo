// Package engine is the contract of the engines that play video for
// ui.VideoPlayer, for modules outside MyGo to implement: an engine
// decodes, plays the sound and keeps the clock, and the player asks it,
// as each frame of the window builds, which picture is due, and shows it
// where the engine left it (Surface), without a copy. Package ui/video
// opens videos with the system's own engines; NewPlayer is the way to a
// player of an engine of another kind, such as one that links a library.
//
// It is experimental: the contract is MyGo's own, which the engines of
// ui/video need, and it may change in any release, without notice.
//
// An engine needs only the names of this package, none of MyGo's
// internal packages:
//
//	type myEngine struct{ ... }
//
//	func (e *myEngine) Frame(t time.Time) (f engine.Picture, changed, ok bool) { ... }
//	...
//
//	ui.Video(c, engine.NewPlayer(e)).Fill().Fit(ui.Contain)
package engine

import (
	"github.com/egoist/mygo/internal/media"
	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/ui"
)

// An Engine plays one video: see its methods in the contract's own
// words. They are called on the main thread, one at a time, except
// Close, which may be called from any goroutine once nothing else is.
type Engine = media.Engine

// A Picture is a frame of video where the engine left it.
type Picture = media.Picture

// State is the state of an engine.
type State = media.State

const (
	// Loading is before the video's first picture and size are known.
	Loading = media.Loading
	// Ready is playing or paused with pictures to show.
	Ready = media.Ready
	// Buffering waits for data that a stream is still downloading.
	Buffering = media.Buffering
	// Ended is past the end of a video that does not loop.
	Ended = media.Ended
	// Failed is a video that stopped with an error.
	Failed = media.Failed
)

// A Surface is a picture that a decoder left where it decoded it, for
// the renderer to show without a copy.
type Surface = scene.Surface

// SurfaceFormat is the pixel format of a Surface.
type SurfaceFormat = scene.SurfaceFormat

const (
	// SurfaceNV12 is 8-bit YCbCr 4:2:0: a plane of luma, then a plane of
	// interleaved chroma.
	SurfaceNV12 = scene.SurfaceNV12
	// SurfaceBGRA is a plane of 8-bit blue, green, red and alpha.
	SurfaceBGRA = scene.SurfaceBGRA
)

// A Plane is a plane of a Surface in memory: rows of Stride bytes.
type Plane = scene.Plane

// YUVMatrix is how a Surface's YCbCr converts to RGB.
type YUVMatrix = scene.YUVMatrix

const (
	BT601  = scene.BT601
	BT709  = scene.BT709
	BT2020 = scene.BT2020
	// FullRange is added to a matrix for samples of the full range.
	FullRange = scene.FullRange
)

// NewPlayer returns a player of the video that e plays, for ui.Video to
// show. The player holds e paused until a Video shows it, then plays it,
// unless paused. It gives e its wake; closing the player takes it back
// and closes e.
func NewPlayer(e Engine) *ui.VideoPlayer {
	return ui.NewEngineVideoPlayer(e)
}
