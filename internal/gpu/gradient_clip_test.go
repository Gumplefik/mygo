package gpu

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

func TestTranslatedLinearGradientRetainsClipTexture(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		gradient := [4]float32{8, 16, 72, 16}
		if vertical {
			gradient = [4]float32{16, 8, 16, 72}
		}
		s := &scene.Scene{Width: 96, Height: 96, Ops: []scene.Op{
			{Kind: scene.OpPushClip, Rect: scene.Rect{X: 8, Y: 8, W: 64, H: 64},
				Paint: scene.PaintLinear, Gradient: gradient, Color2: scene.Color{A: 255}},
			{Kind: scene.OpFill, Rect: scene.Rect{W: 96, H: 96}, Color: scene.Color{A: 255}},
			{Kind: scene.OpPopClip},
		}}
		var builder Builder
		defer builder.Release()
		var mask *scene.Image
		build := func() {
			builder.Build(s, func(m *scene.Image) uintptr { mask = m; return 1 })
			if mask == nil || len(builder.Instances) != 1 || builder.Instances[0].Transform1[3] != 2 {
				t.Fatal("expected a gradient strip and a separate rectangle clip")
			}
			if vertical && mask.W != 1 || !vertical && mask.H != 1 {
				t.Fatalf("gradient mask is %dx%d", mask.W, mask.H)
			}
		}
		build()
		id, version := mask.ID(), mask.Version()
		for _, offset := range []float32{0.375, 6, -9.5} {
			move := scene.Translation(0, offset)
			if vertical {
				move = scene.Translation(offset, 0)
			}
			s.Ops[0].Transform = move
			build()
			if mask.ID() != id || mask.Version() != version {
				t.Fatalf("translation %v rerasterized the gradient", offset)
			}
		}
		move := scene.Translation(0.375, 0)
		if vertical {
			move = scene.Translation(0, 0.375)
		}
		s.Ops[0].Transform = move
		build()
		if mask.ID() == id && mask.Version() == version {
			t.Fatal("movement along the gradient did not update its samples")
		}
	}
}
