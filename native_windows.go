//go:build windows && (amd64 || arm64)

package fluidsynth

import (
	"syscall"
	"unsafe"
)

func openNative(path string) (uintptr, error) {
	handle, err := syscall.LoadLibrary(path)
	return uintptr(handle), err
}

func closeNative(handle uintptr) error {
	return syscall.FreeLibrary(syscall.Handle(handle))
}

func lookupNative(handle uintptr, symbol string) (uintptr, error) {
	return syscall.GetProcAddress(syscall.Handle(handle), symbol)
}

type renderCall struct{}

// writeFloat uses the pointer-and-integer ABI directly to avoid per-call reflection allocations.
func (renderCall) writeFloat(fn, synth uintptr, frames int32, left *float32, leftOffset, leftStride int32,
	right *float32, rightOffset, rightStride int32,
) int32 {
	result, _, _ := syscall.SyscallN(fn, synth, uintptr(frames), uintptr(unsafe.Pointer(left)),
		uintptr(leftOffset), uintptr(leftStride), uintptr(unsafe.Pointer(right)), uintptr(rightOffset), uintptr(rightStride))
	return int32(result)
}
