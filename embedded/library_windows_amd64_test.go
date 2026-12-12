package embedded

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/sdml/go-fluidsynth"
)

func TestLoadOrder(t *testing.T) {
	dir := t.TempDir()
	if err := extract(dir); err != nil {
		t.Fatal(err)
	}
	synthPath := filepath.Join(dir, synthName)

	// Search only System32 for dependencies of the explicit target. The adjacent sndfile.dll
	// can only be found through the loaded-module list, regardless of the machine's PATH.
	const loadLibrarySearchSystem32 = 0x00000800
	loadLibraryEx := syscall.NewLazyDLL("kernel32.dll").NewProc("LoadLibraryExW")
	path, err := syscall.UTF16PtrFromString(synthPath)
	if err != nil {
		t.Fatal(err)
	}
	handle, _, err := loadLibraryEx.Call(uintptr(unsafe.Pointer(path)), 0, loadLibrarySearchSystem32)
	if handle != 0 {
		syscall.FreeLibrary(syscall.Handle(handle))
		t.Fatal("loading the synth first unexpectedly succeeded")
	}
	if !errors.Is(err, syscall.Errno(126)) { // ERROR_MOD_NOT_FOUND
		t.Fatalf("loading the synth first returned %v, want ERROR_MOD_NOT_FOUND", err)
	}

	library, err := fluidsynth.Load(synthPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLibraryLoadErrors(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.dll")
	_, err := fluidsynth.Load(missing)
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "sndfile.dll") {
		t.Fatalf("with both files absent, got %v, want missing sndfile.dll", err)
	}
	if err := extractAsset(dir, "sndfile.dll"); err != nil {
		t.Fatal(err)
	}
	_, err = fluidsynth.Load(missing)
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), missing) {
		t.Fatalf("missing library returned %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "invalid.dll"), []byte("invalid PE"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = fluidsynth.Load(filepath.Join(dir, "invalid.dll"))
	if !errors.Is(err, syscall.Errno(193)) || !strings.Contains(err.Error(), "invalid.dll") { // ERROR_BAD_EXE_FORMAT
		t.Fatalf("invalid DLL returned %v", err)
	}

	// Copy an unrelated system DLL so it has the required sibling sndfile.dll.
	systemDLL := filepath.Join(os.Getenv("SystemRoot"), "System32", "version.dll")
	data, err := os.ReadFile(systemDLL)
	if err != nil {
		t.Fatal(err)
	}
	unrelated := filepath.Join(dir, "unrelated.dll")
	if err := os.WriteFile(unrelated, data, 0600); err != nil {
		t.Fatal(err)
	}
	_, err = fluidsynth.Load(unrelated)
	if err == nil || !strings.Contains(err.Error(), "resolve symbol fluid_version_str") {
		t.Fatalf("unrelated DLL returned %v", err)
	}
	// Windows refuses to delete loaded DLLs. Both files must have been released on error.
	for _, name := range []string{unrelated, filepath.Join(dir, "sndfile.dll")} {
		if err := os.Remove(name); err != nil {
			t.Fatalf("load error left %s open: %v", name, err)
		}
	}
}

func TestUnloadRemovesExtractedFiles(t *testing.T) {
	library, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	dir := library.dir
	if err := library.Unload(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stat after Unload returned %v, want missing temporary directory", err)
	}
}
