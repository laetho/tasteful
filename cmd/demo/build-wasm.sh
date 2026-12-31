#!/bin/sh
# Run from the module root. Keep these gg v0.52.14 workarounds local to
# the browser build, without modifying the module cache or desktop renderer.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gg=$(go list -f '{{.Dir}}' github.com/gogpu/gg)
cp -R "$gg" "$tmp/gg"
chmod -R u+w "$tmp/gg"
gpu="$tmp/gg/internal/gpu"

# WGSL aligns vec3 to 16 bytes. After the matrix and opacity, three scalar
# pads instead keep ImageUniforms at the 80 bytes the Go encoder binds.
shader="$gpu/shaders/textured_quad.wgsl"
grep -q '^    _pad: vec3<f32>,' "$shader" || {
    echo "Review gg's ImageUniforms layout before applying the WebGPU patch" >&2
    exit 1
}
sed 's/^    _pad: vec3<f32>,/    _pad0: f32, _pad1: f32, _pad2: f32,/' "$shader" > "$tmp/quad"
mv "$tmp/quad" "$shader"

# Vello coarse requires nine storage buffers (WebGPU guarantees eight)
# and its path-tiling shader fails browser validation. Keep the render
# pipelines enabled without initializing the optional compute pipelines.
grep -q 'if CheckGPUComputeSupport(provider) {' "$gpu/gpu_shared.go" || {
    echo "Review gg's compute support check before applying the WebGPU patch" >&2
    exit 1
}
sed -e '/^import ($/a\
    "runtime"
' -e 's/if CheckGPUComputeSupport(provider) {/if runtime.GOOS != "js" \&\& CheckGPUComputeSupport(provider) {/' \
    "$gpu/gpu_shared.go" > "$tmp/shared"
mv "$tmp/shared" "$gpu/gpu_shared.go"

cp go.mod "$tmp/demo.mod"
cp go.sum "$tmp/demo.sum"
go mod edit -modfile="$tmp/demo.mod" -replace="github.com/gogpu/gg=$tmp/gg"
GOOS=js GOARCH=wasm go build -modfile="$tmp/demo.mod" -tags=webgpu -o cmd/demo/web/demo.wasm ./cmd/demo
