//go:build !windows

package main

import (
	"os"
)

func replaceFile(src, dst string, exists bool) error {
	if !exists {
		if err := os.Link(src, dst); err != nil {
			return err
		}
		return os.Remove(src)
	}
	return os.Rename(src, dst)
}
