//go:build windows

package d3d11

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

func TestDirectBGRA(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, err := New(hiddenWindow(t, 64, 48))
	if err != nil {
		t.Skip(err)
	}
	defer r.Release()
	img := scene.NewImageRGBA(64, 48, nil)
	img.Restore = func() []byte { t.Fatal("unexpected CPU conversion"); return nil }
	rect := scene.Rect{W: 64, H: 48}
	s := &scene.Scene{Width: 64, Height: 48, Ops: []scene.Op{{Kind: scene.OpImage, Image: img, Rect: rect, Src: rect}}}
	const pitch = 64*4 + 16
	data := make([]byte, pitch*48)
	img.Surface = &scene.Surface{Format: scene.SurfaceBGRA}
	img.Surface.Planes[0] = scene.Plane{Pix: data, Stride: pitch}
	for _, red := range []byte{250, 70} {
		for y := range 48 {
			for x := range 64 {
				i := y*pitch + 4*x
				data[i], data[i+2], data[i+3] = 10, red, 255
			}
		}
		img.Changed()
		if err := r.draw(s); err != nil {
			t.Fatal(err)
		}
		pixels, stride := r.readBack(t)
		i := stride*24 + 32*4
		if pixels[i] != 10 || pixels[i+2] != red || pixels[i+3] != 255 {
			t.Fatalf("BGRA %v", pixels[i:i+4])
		}
	}
	img.Surface = nil
	img.Pix = make([]byte, 64*48*4)
	img.Changed()
	if r.imageView(img) == 0 || r.images[img.ID()].bgra {
		t.Fatal("stale BGRA texture")
	}
}
