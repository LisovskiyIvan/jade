// Package software exists only so go mod tidy can resolve g3d's test-only
// import of github.com/gogpu/wgpu/hal/software. The real wgpu v0.35.6 dropped
// this package; nothing in this module imports it at runtime.
package software
