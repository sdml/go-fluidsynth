// Package embedded loads the FluidSynth binaries bundled for the current platform.
package embedded

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/sdml/go-fluidsynth"
)

// ErrUnavailable indicates that this platform has no bundled FluidSynth libraries.
var ErrUnavailable = errors.New("no embedded FluidSynth for " + runtime.GOOS + "/" + runtime.GOARCH)

// Library owns a FluidSynth library and the temporary directory used for extraction.
// A Library must not be copied. Serialize calls to Close and Unload.
type Library struct {
	*fluidsynth.Library
	dir string
}

// Load extracts the embedded libraries and loads them. It returns ErrUnavailable on platforms without assets.
func Load() (*Library, error) {
	if synthName == "" {
		return nil, ErrUnavailable
	}
	dir, err := os.MkdirTemp("", "go-fluidsynth-")
	if err != nil {
		return nil, fmt.Errorf("embedded FluidSynth: create temporary directory: %w", err)
	}
	if err := extract(dir); err != nil {
		return nil, errors.Join(err, removeDirectory(dir))
	}
	library, err := fluidsynth.Load(filepath.Join(dir, synthName))
	if err != nil {
		return nil, errors.Join(err, removeDirectory(dir))
	}
	return &Library{Library: library, dir: dir}, nil
}

// Close unloads the library and removes the extracted files. It is equivalent to Unload.
func (l *Library) Close() error {
	return l.Unload()
}

// Unload closes the native modules before removing the extracted files.
// Close all Synth and Settings values first. Unload can be retried after an error.
func (l *Library) Unload() error {
	if l.dir == "" {
		return nil
	}
	if err := l.Library.Close(); err != nil {
		return err
	}
	if err := removeDirectory(l.dir); err != nil {
		return err
	}
	l.dir = ""
	return nil
}

func removeDirectory(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("embedded FluidSynth: remove temporary directory %q: %w", dir, err)
	}
	return nil
}
