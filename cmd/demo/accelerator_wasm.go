//go:build js && wasm && webgpu

package main

// Only build-wasm.sh enables the accelerator with browser-compatible shaders.
import _ "github.com/gogpu/gg/gpu"
