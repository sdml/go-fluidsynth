//go:build windows && amd64

package embedded

import (
	"compress/gzip"
	"embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const synthName = "libfluidsynth-3.dll"

//go:embed assets/*.gz
var assets embed.FS

func extract(dir string) error {
	for _, name := range []string{"sndfile.dll", synthName} {
		if err := extractAsset(dir, name); err != nil {
			return fmt.Errorf("embedded FluidSynth: extract %s: %w", name, err)
		}
	}
	return nil
}

func extractAsset(dir, name string) error {
	file, err := assets.Open("assets/" + name + ".gz")
	if err != nil {
		return err
	}
	defer file.Close()

	reader, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer reader.Close()

	dst, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dst, reader)
	return errors.Join(copyErr, dst.Close())
}
