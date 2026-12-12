//go:build !windows || !amd64

package embedded

import (
	"errors"
	"runtime"
	"testing"
)

func TestUnavailable(t *testing.T) {
	library, err := Load()
	message := "no embedded FluidSynth for " + runtime.GOOS + "/" + runtime.GOARCH
	if library != nil || !errors.Is(err, ErrUnavailable) || err.Error() != message {
		t.Fatalf("Load() = (%v, %v), want (nil, %q)", library, err, message)
	}
}
