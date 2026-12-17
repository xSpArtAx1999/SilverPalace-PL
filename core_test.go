package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	r := t.TempDir()
	for _, d := range []string{"Binaries/Win64", "Content/Paks", "Saved/Version"} {
		if err := os.MkdirAll(filepath.Join(r, d), 0755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(r, "Binaries/Win64/SilverPalaceClient-Win64-Shipping.exe"), []byte("fixture"))
	write(t, filepath.Join(r, "Saved/Version/Version.txt"), []byte(supported+"\r\n"))
	ref := os.Getenv("SPPL_REFERENCE_DIR")
	if ref == "" {
		original := expectedTextHashes
		expectedTextHashes = make(map[string]string, len(original))
		t.Cleanup(func() { expectedTextHashes = original })
		for name := range original {
			expectedTextHashes[name] = hashBytes([]byte("synthetic fixture: " + name))
		}
	}
	for name := range expectedTextHashes {
		p := filepath.Join(r, "Saved", "PersistentDownloadDir", "Paks", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		b := []byte("synthetic fixture: " + name)
		if ref != "" {
			var err error
			b, err = os.ReadFile(filepath.Join(ref, filepath.Base(name)))
			if err != nil {
				t.Fatal(err)
			}
		}
		write(t, p, b)
	}
	return r
}

func idle() error { return nil }
func testSpec() packageSpec {
	data := []byte("TEST ONLY - not a game PAK")
	return packageSpec{data: data, hash: hashBytes(data), previous: []string{hashBytes([]byte("old test package"))}}
}
func requireHash(t *testing.T, root, want string) {
	t.Helper()
	got, err := installed(root)
	if err != nil || got != want {
		t.Fatalf("installed hash = %q, err = %v; want %q", got, err, want)
	}
}
func TestInstallUninstall(t *testing.T) {
	r, p := fixture(t), testSpec()
	for i := 0; i < 2; i++ {
		if _, err := installPackage(r, idle, p); err != nil {
			t.Fatal(err)
		}
		requireHash(t, r, p.hash)
	}
	if _, err := uninstallPackage(r, idle, p); err != nil {
		t.Fatal(err)
	}
	requireHash(t, r, "")
}
func TestVersion(t *testing.T) {
	r := fixture(t)
	write(t, filepath.Join(r, "Saved/Version/Version.txt"), []byte("1.0.1.9"))
	if _, err := installPackage(r, idle, testSpec()); err == nil {
		t.Fatal("wrong version allowed")
	}
	requireHash(t, r, "")
}
func TestUnknown(t *testing.T) {
	r, p := fixture(t), testSpec()
	write(t, dest(r), []byte("unknown"))
	if _, err := installPackage(r, idle, p); err == nil {
		t.Fatal("overwrite")
	}
	if _, err := uninstallPackage(r, idle, p); err == nil {
		t.Fatal("delete")
	}
	requireHash(t, r, hashBytes([]byte("unknown")))
}
func TestBusy(t *testing.T) {
	r := fixture(t)
	if _, err := installPackage(r, func() error { return errors.New("busy") }, testSpec()); err == nil {
		t.Fatal("busy allowed")
	}
	requireHash(t, r, "")
}
func TestConflict(t *testing.T) {
	r := fixture(t)
	write(t, filepath.Join(r, "Content/Paks/pakchunk9999-ViMod.pak"), []byte("test"))
	if _, err := installPackage(r, idle, testSpec()); err == nil {
		t.Fatal("conflict allowed")
	}
	requireHash(t, r, "")
}
func TestCorruptPackage(t *testing.T) {
	r, p := fixture(t), testSpec()
	p.data = []byte("corrupted")
	if _, err := installPackage(r, idle, p); err == nil {
		t.Fatal("corruption allowed")
	}
	requireHash(t, r, "")
}
func TestProductionRejectsFixture(t *testing.T) {
	r, p := fixture(t), productionSpec()
	p.data = testSpec().data
	if _, err := installPackage(r, idle, p); err == nil {
		t.Fatal("production accepted fixture")
	}
	requireHash(t, r, "")
}
func TestResolve(t *testing.T) {
	r := fixture(t)
	if p, err := resolve(r); err != nil || p != r {
		t.Fatal(p, err)
	}
}
func TestUpgradeBackup(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("APPDATA", config)
	r, p := fixture(t), testSpec()
	old := []byte("old test package")
	write(t, dest(r), old)
	if _, err := installPackage(r, idle, p); err != nil {
		t.Fatal(err)
	}
	requireHash(t, r, p.hash)
	bp, err := backupPath(r, hashBytes(old))
	if err != nil {
		t.Fatal(err)
	}
	if h, err := hashFile(bp); err != nil || h != hashBytes(old) {
		t.Fatal(h, err)
	}
}
