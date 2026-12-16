package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) string {
	r := t.TempDir()
	for _, d := range []string{"Binaries/Win64", "Content/Paks", "Saved/Version"} {
		if e := os.MkdirAll(filepath.Join(r, d), 0755); e != nil {
			t.Fatal(e)
		}
	}
	os.WriteFile(filepath.Join(r, "Binaries/Win64/SilverPalaceClient-Win64-Shipping.exe"), []byte("fixture"), 0600)
	os.WriteFile(filepath.Join(r, "Saved/Version/Version.txt"), []byte("1.0.1.8\r\n"), 0600)
	return r
}
func idle() error { return nil }
func TestInstallUninstall(t *testing.T) {
	r := fixture(t)
	if _, e := install(r, idle); e != nil {
		t.Fatal(e)
	}
	h, e := installed(r)
	if e != nil || h != current {
		t.Fatal(h, e)
	}
	if _, e = install(r, idle); e != nil {
		t.Fatal(e)
	}
	if _, e = uninstall(r, idle); e != nil {
		t.Fatal(e)
	}
	if h, e = installed(r); e != nil || h != "" {
		t.Fatal(h, e)
	}
}
func TestVersion(t *testing.T) {
	r := fixture(t)
	os.WriteFile(filepath.Join(r, "Saved/Version/Version.txt"), []byte("1.0.1.9"), 0600)
	if _, e := install(r, idle); e == nil {
		t.Fatal("wrong version allowed")
	}
}
func TestUnknown(t *testing.T) {
	r := fixture(t)
	os.WriteFile(dest(r), []byte("unknown"), 0600)
	if _, e := install(r, idle); e == nil {
		t.Fatal("overwrite")
	}
	if _, e := uninstall(r, idle); e == nil {
		t.Fatal("delete")
	}
	b, _ := os.ReadFile(dest(r))
	if string(b) != "unknown" {
		t.Fatal("changed")
	}
}
func TestBusy(t *testing.T) {
	r := fixture(t)
	if _, e := install(r, func() error { return errors.New("busy") }); e == nil {
		t.Fatal("busy allowed")
	}
}
func TestConflict(t *testing.T) {
	r := fixture(t)
	os.WriteFile(filepath.Join(r, "Content/Paks/pakchunk9999-ViMod.pak"), []byte("test"), 0600)
	if _, e := install(r, idle); e == nil {
		t.Fatal("conflict allowed")
	}
}
func TestSource(t *testing.T) {
	if hashBytes(payload) != current {
		t.Fatal("bad embedded payload")
	}
}
func TestResolve(t *testing.T) {
	r := fixture(t)
	if p, e := resolve(r); e != nil || p != r {
		t.Fatal(p, e)
	}
}

func TestUpgradeBackup(t *testing.T) {
	oldPath := os.Getenv("SPPL_OLD_PAK_TEST")
	if oldPath == "" {
		t.Skip("Set SPPL_OLD_PAK_TEST to the original v0.4.1 PAK for the optional upgrade test.")
	}
	b, e := os.ReadFile(oldPath)
	if e != nil {
		t.Fatal(e)
	}
	if hashBytes(b) != old041 {
		t.Fatal("wrong old payload")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	r := fixture(t)
	if e = os.WriteFile(dest(r), b, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := install(r, idle); e != nil {
		t.Fatal(e)
	}
	if h, e := installed(r); e != nil || h != current {
		t.Fatal(h, e)
	}
	bp, e := backupPath(r, old041)
	if e != nil {
		t.Fatal(e)
	}
	if h, e := hashFile(bp); e != nil || h != old041 {
		t.Fatal(h, e)
	}
}
