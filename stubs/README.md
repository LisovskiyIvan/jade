# Test-only dependency stubs

`g3d v0.1.12` tests import `github.com/gogpu/wgpu/hal/noop` and
`github.com/gogpu/wgpu/hal/software`, which existed in wgpu v0.34.9 but were
removed in v0.35.6 (required by `gogpu v0.56.0`). `go mod tidy` resolves test
imports of dependencies, so plain tidy fails without these two empty nested
modules. They are replaced locally in `go.mod` and are never imported by this
module at build or run time.
