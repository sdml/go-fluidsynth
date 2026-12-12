//go:build !(windows || linux || darwin) || !(amd64 || arm64)

package fluidsynth

import (
	"fmt"
	"runtime"
)

func openNative(string) (uintptr, error) {
	return 0, fmt.Errorf("native FluidSynth loading is unsupported for %s/%s", runtime.GOOS, runtime.GOARCH)
}

func closeNative(uintptr) error {
	return nil
}

func registerNative(any, uintptr, string) error {
	return fmt.Errorf("native FluidSynth loading is unsupported for %s/%s", runtime.GOOS, runtime.GOARCH)
}

type renderCall struct{}

func (renderCall) writeFloat(uintptr, uintptr, int32, *float32, int32, int32, *float32, int32, int32) int32 {
	return fluidFailed
}
