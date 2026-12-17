package main

import (
	"os"
	"path/filepath"
	"testing"
)

func experimentalFixture(t *testing.T) string { return fixture(t) }
func TestCompatibilityHashes(t *testing.T) {
	r := fixture(t)
	if err := checkCompatibility(r, supported); err != nil {
		t.Fatal(err)
	}
}
func TestExperimentalMissing(t *testing.T) {
	r := fixture(t)
	for name := range expectedTextHashes {
		if err := os.Remove(filepath.Join(r, "Saved", "PersistentDownloadDir", "Paks", filepath.FromSlash(name))); err != nil {
			t.Fatal(err)
		}
		break
	}
	if _, err := installPackage(r, idle, testSpec()); err == nil {
		t.Fatal("missing accepted")
	}
	requireHash(t, r, "")
}
func TestExperimentalSameSizeMismatch(t *testing.T) {
	r := fixture(t)
	for name := range expectedTextHashes {
		p := filepath.Join(r, "Saved", "PersistentDownloadDir", "Paks", filepath.FromSlash(name))
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		b[0] ^= 1
		write(t, p, b)
		break
	}
	if _, err := installPackage(r, idle, testSpec()); err == nil {
		t.Fatal("changed content accepted")
	}
	requireHash(t, r, "")
}
