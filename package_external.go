//go:build !bundled

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// The public build accepts only the known v0.8 package next to the executable.
func loadPayload() ([]byte, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "payload.pak"))
	if err != nil {
		return nil, fmt.Errorf("Umieść pakiet Native v0.8 (payload.pak) obok instalatora: %w", err)
	}
	return data, nil
}
