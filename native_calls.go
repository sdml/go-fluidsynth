//go:build (windows || linux || darwin) && (amd64 || arm64)

package fluidsynth

import (
	"fmt"

	"github.com/ebitengine/purego"
)

// registerNative resolves the symbol before registration so missing symbols return errors.
func registerNative(target any, handle uintptr, symbol string) error {
	address, err := lookupNative(handle, symbol)
	if err != nil {
		return fmt.Errorf("resolve symbol %s: %w", symbol, err)
	}
	switch target := target.(type) {
	case *uintptr:
		*target = address
	default:
		purego.RegisterFunc(target, address)
	}
	return nil
}
