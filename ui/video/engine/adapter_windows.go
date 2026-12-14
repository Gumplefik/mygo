package engine

import "github.com/egoist/mygo/internal/gpu/d3d11"

// AdapterLUID identifies the current MyGo D3D11 hardware adapter. It returns
// zero before a renderer is available or while using software. A video
// engine should still handle changes reported through Surface.OnSharedError.
func AdapterLUID() uint64 { return d3d11.CurrentAdapterLUID() }
