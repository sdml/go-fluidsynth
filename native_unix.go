//go:build (linux || darwin) && (amd64 || arm64)

package fluidsynth

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

func openNative(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
}

func closeNative(handle uintptr) error {
	return purego.Dlclose(handle)
}

func lookupNative(handle uintptr, symbol string) (uintptr, error) {
	return purego.Dlsym(handle, symbol)
}

// renderCall reuses the escaping argument array required by purego.SyscallN.
type renderCall struct {
	args [8]uintptr
}

// writeFloat uses the pointer-and-integer ABI directly to avoid per-call reflection allocations.
func (c *renderCall) writeFloat(fn, synth uintptr, frames int32, left *float32, leftOffset, leftStride int32,
	right *float32, rightOffset, rightStride int32,
) int32 {
	return c.invoke(fn, synth, uintptr(frames), uintptr(unsafe.Pointer(left)), uintptr(leftOffset), uintptr(leftStride),
		uintptr(unsafe.Pointer(right)), uintptr(rightOffset), uintptr(rightStride))
}

// invoke keeps the converted buffer pointers live and stable until the synchronous native call returns.
//
//go:uintptrescapes
func (c *renderCall) invoke(fn, synth, frames, left, leftOffset, leftStride, right, rightOffset, rightStride uintptr) int32 {
	c.args = [8]uintptr{synth, frames, left, leftOffset, leftStride, right, rightOffset, rightStride}
	result, _, _ := purego.SyscallN(fn, c.args[:]...)
	c.args = [8]uintptr{}
	return int32(result)
}
