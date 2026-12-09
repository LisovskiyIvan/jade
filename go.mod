module jade

go 1.27.4

require (
	github.com/gataengine/box3d-go v0.0.0-20261019212002-2a00e926a8d9
	github.com/go-gl/mathgl v1.2.0
	github.com/gogpu/g3d v0.1.12
	github.com/gogpu/gg v0.52.9
	github.com/gogpu/gogpu v0.56.0
	github.com/gogpu/gpucontext v0.32.1
)

require (
	github.com/go-webgpu/goffi v0.6.8 // indirect
	github.com/go-webgpu/webgpu v0.5.5 // indirect
	github.com/gogpu/gputypes v0.9.2 // indirect
	github.com/gogpu/naga v0.22.7 // indirect
	github.com/gogpu/wgpu v0.35.6 // indirect
	github.com/gogpu/wgpu/hal/noop v0.0.0 // indirect
	github.com/gogpu/wgpu/hal/software v0.0.0 // indirect
	golang.org/x/image v0.45.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace github.com/gogpu/wgpu/hal/noop => ./stubs/wgpu-hal-noop

replace github.com/gogpu/wgpu/hal/software => ./stubs/wgpu-hal-software
