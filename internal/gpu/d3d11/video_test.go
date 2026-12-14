//go:build windows

package d3d11

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/internal/gpu/d3d11/device"
	"github.com/egoist/mygo/internal/gpu/gputest"
	"github.com/egoist/mygo/internal/scene"
)

// TestDrawsVideoAsTheCPURenderer draws frames of video in NV12 from their
// planes in memory, which the shader converts as the CPU renderer does,
// then frames in BGRA that another device drew into textures it shares,
// as Media Foundation does, which the renderer reads where they are.
func TestDrawsVideoAsTheCPURenderer(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	s := gputest.VideoScene()
	r, err := New(hiddenWindow(t, s.Width, s.Height))
	if err != nil {
		t.Skip("no Direct3D 11:", err)
	}
	defer r.Release()
	for range 2 {
		for _, op := range s.Ops {
			op.Image.Changed()
		}
		if err := r.draw(s); err != nil {
			t.Fatal(err)
		}
		pix, stride := r.readBack(t)
		gputest.Compare(t, "d3d11-video", pix, stride, s)
	}
	for _, op := range s.Ops {
		if tex := r.images[op.Image.ID()]; tex == nil || tex.chroma == nil {
			t.Fatal("a frame of video drew from RGBA, not its planes")
		}
	}

	// The frames converted to BGRA, in textures of another device.
	dev, ctx, _, err := device.New()
	if err != nil {
		t.Fatal(err)
	}
	defer free(&dev)
	defer free(&ctx)
	var shared []uintptr
	defer func() {
		for _, h := range shared {
			syscall.CloseHandle(syscall.Handle(h))
		}
	}()
	done := map[*scene.Image]bool{}
	for i, op := range s.Ops {
		img := op.Image
		if done[img] {
			continue
		}
		done[img] = true
		rgba := img.Surface.RGBA(nil, img.W, img.H)
		bgra := make([]byte, len(rgba))
		for k := 0; k < len(rgba); k += 4 {
			bgra[k], bgra[k+1], bgra[k+2], bgra[k+3] = rgba[k+2], rgba[k+1], rgba[k], rgba[k+3]
		}
		h := newSharedTexture(t, dev, ctx, img.W, img.H, bgra)
		shared = append(shared, h)
		img.Surface = &scene.Surface{Format: scene.SurfaceBGRA, Native: h, NativeID: uint64(i + 1)}
		img.Restore = func() []byte { return rgba }
		img.Pix = nil
		img.Changed()
	}
	for range 3 {
		if err := r.draw(s); err != nil {
			t.Fatal(err)
		}
		pix, stride := r.readBack(t)
		gputest.Compare(t, "d3d11-video-shared", pix, stride, s)
	}
	if len(r.video.shared) != len(shared) {
		t.Fatalf("the renderer opened %d shared textures, not %d", len(r.video.shared), len(shared))
	}
	if len(r.video.acquired) != 0 {
		t.Fatal("the frame kept the keyed mutexes of the textures it read")
	}
}

// newSharedTexture returns the NT handle of a w×h texture in BGRA of dev with
// a keyed mutex, holding pix, which dev wrote under the mutex.
func newSharedTexture(t *testing.T, dev, ctx uintptr, w, h int, pix []byte) uintptr {
	const (
		miscSharedKeyedMutex = 0x100
		miscSharedNTHandle   = 0x800
		sharedRead           = 0x80000000
		sharedWrite          = 1
		createSharedHandle   = 13 // IDXGIResource1
	)
	iidIDXGIResource1 := guid{0x30961379, 0x4609, 0x4a41, [8]byte{0x99, 0x8e, 0x54, 0xfe, 0x56, 0x7e, 0xe0, 0xc1}}
	desc := texture2DDesc{Width: uint32(w), Height: uint32(h), MipLevels: 1, ArraySize: 1, Format: formatB8G8R8A8Unorm, SampleCount: 1,
		Usage: usageDefault, BindFlags: bindShaderResource, MiscFlags: miscSharedKeyedMutex | miscSharedNTHandle}
	var tex, mutex, res uintptr
	if hr := call(dev, devCreateTexture2D, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&tex))); failed(hr) {
		t.Fatalf("cannot create a shared texture: %#x", uint32(hr))
	}
	defer free(&tex)
	if failed(call(tex, 0, uintptr(unsafe.Pointer(&iidIDXGIKeyedMutex)), uintptr(unsafe.Pointer(&mutex)))) {
		t.Fatal("no keyed mutex")
	}
	defer free(&mutex)
	call(mutex, keyedAcquireSync, 0, 1000)
	call(ctx, ctxUpdateSubresource, tex, 0, 0, uintptr(unsafe.Pointer(&pix[0])), uintptr(4*w), 0)
	call(mutex, keyedReleaseSync, 0)
	call(ctx, ctxFlush)
	if failed(call(tex, 0, uintptr(unsafe.Pointer(&iidIDXGIResource1)), uintptr(unsafe.Pointer(&res)))) {
		t.Fatal("no IDXGIResource1")
	}
	defer free(&res)
	var handle uintptr
	if hr := call(res, createSharedHandle, 0, sharedRead|sharedWrite, 0, uintptr(unsafe.Pointer(&handle))); failed(hr) {
		t.Fatalf("cannot share the texture: %#x", uint32(hr))
	}
	return handle
}

func TestSharedTextureFeedback(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, err := New(hiddenWindow(t, 64, 48))
	if err != nil {
		t.Skip(err)
	}
	defer r.Release()
	id := adapterInfo(r.device).luid
	if !r.warp && CurrentAdapterLUID() != id {
		t.Fatal("wrong initial video device")
	}
	if id == 0 {
		t.Fatal("missing DXGI adapter LUID")
	}
	var got uint64
	var cause error
	s := &scene.Surface{Native: ^uintptr(0), NativeID: 1, AdapterLUID: id + 1,
		OnSharedError: func(luid uint64, err error) { got, cause = luid, err }}
	if r.sharedView(s) != 0 || got != id || cause != nil {
		t.Fatalf("mismatch: %x %v", got, cause)
	}
	s.AdapterLUID = id
	if r.sharedView(s) != 0 || got != id || cause == nil {
		t.Fatal("invalid texture did not report an import error")
	}
}

func TestRetireOnlyDiscardedVideoTextures(t *testing.T) {
	var r Renderer
	done := make(chan struct{})
	live := make(chan struct{})
	r.video.shared = map[uint64]*sharedTexture{1: {retired: done}, 2: {retired: live}, 3: {}}
	close(done)
	r.releaseShared()
	if r.video.shared[1] != nil || len(r.video.shared) != 2 {
		t.Fatal("retired pool retained or unrelated texture evicted")
	}
}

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

func TestHoldDuringVideoSwitch(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, err := New(hiddenWindow(t, 64, 48))
	if err != nil {
		t.Skip(err)
	}
	defer r.Release()
	dev, ctx, _, err := device.New()
	if err != nil {
		t.Fatal(err)
	}
	defer free(&dev)
	defer free(&ctx)
	bgra := make([]byte, 64*48*4)
	for i := 0; i < len(bgra); i += 4 {
		bgra[i+2], bgra[i+3] = 242, 255
	}
	h := newSharedTexture(t, dev, ctx, 64, 48, bgra)
	defer syscall.CloseHandle(syscall.Handle(h))
	done := make(chan struct{})
	img := scene.NewImageRGBA(64, 48, nil)
	reported := false
	img.Surface = &scene.Surface{Format: scene.SurfaceBGRA, Native: h, NativeID: 1, NativeRetired: done, OnSharedError: func(uint64, error) { reported = true }}
	rect := scene.Rect{W: 64, H: 48}
	s := &scene.Scene{Width: 64, Height: 48, Ops: []scene.Op{{Kind: scene.OpImage, Image: img, Rect: rect, Src: rect}}}
	for i := 0; i < 3; i++ {
		if i == 1 {
			close(done)
			img.Surface.NativeID = 2
			img.Surface.Native = ^uintptr(0)
		}
		img.Changed()
		if err := r.draw(s); err != nil {
			t.Fatal(err)
		}
		pix, pitch := r.readBack(t)
		if pix[24*pitch+32*4+2] != 242 {
			t.Fatalf("lost picture at draw %d", i)
		}
	}
	if !reported {
		t.Fatal("missing import failure")
	}
	if r.previousView(img.ID()+1, 2) != 0 {
		t.Fatal("unrelated image reused video frame")
	}
	img.Surface = &scene.Surface{Format: scene.SurfaceBGRA}
	img.Surface.Planes[0] = scene.Plane{Pix: bgra, Stride: 256}
	img.Changed()
	if err := r.draw(s); err != nil {
		t.Fatal(err)
	}
	if len(r.video.shared) != 0 {
		t.Fatal("held import retained after software draw")
	}
}

func TestVideoMutexTimeout(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, err := New(hiddenWindow(t, 64, 48))
	if err != nil {
		t.Skip(err)
	}
	defer r.Release()
	dev, ctx, _, err := device.New()
	if err != nil {
		t.Fatal(err)
	}
	defer free(&dev)
	defer free(&ctx)
	h := newSharedTexture(t, dev, ctx, 64, 48, make([]byte, 64*48*4))
	defer syscall.CloseHandle(syscall.Handle(h))
	var busy, failures int
	s := &scene.Surface{Format: scene.SurfaceBGRA, Native: h, NativeID: 1,
		OnSharedBusy: func() bool { busy++; return true },
		OnSharedError: func(_ uint64, err error) {
			if err != nil {
				failures++
			}
		}}
	if r.sharedView(s) == 0 {
		t.Fatal("initial import")
	}
	r.releaseShared()
	mutex := r.video.shared[1].mutex
	changeKey := func(from, to uintptr) {
		t.Helper()
		if call(mutex, keyedAcquireSync, from, 200) != 0 || call(mutex, keyedReleaseSync, to) != 0 {
			t.Fatal("key change failed")
		}
	}
	changeKey(0, 1)
	if r.sharedView(s) != 0 || busy != 1 || failures != 0 {
		t.Fatal("first timeout should request a redraw")
	}
	changeKey(1, 0)
	if r.sharedView(s) == 0 {
		t.Fatal("failed to recover")
	}
	r.releaseShared()
	changeKey(0, 1)
	for range 3 {
		if r.sharedView(s) != 0 {
			t.Fatal("wrong key acquired")
		}
	}
	if busy != 3 || failures != 1 {
		t.Fatalf("retries %d, failures %d", busy, failures)
	}
	changeKey(1, 0)
}
