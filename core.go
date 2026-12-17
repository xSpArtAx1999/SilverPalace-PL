package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const pakName = "pakchunk99999-PlMod-WindowsClient_99_P.pak"
const current = "001d974adecf7a6832a3d0f52351524928ba0ccd35a6c4d040aab2dcaa01f647"
const old041 = "6ef64bae56940c3c862ead8d5844a09c9b07bb17fb771dd85ff301e11023fe24"
const old051 = "1bf8aeeb08dce7ae959f5c394a21e37394b2d4212bb64d55d3b1cac50ece8290"
const supported = "1.0.1.11"

// packageSpec keeps the expected hashes separate from the package bytes.
// Tests can supply synthetic packages without changing production hashes.
type packageSpec struct {
	data     []byte
	hash     string
	previous []string
}

func productionSpec() packageSpec {
	return packageSpec{hash: current, previous: []string{"1bf8aeeb08dce7ae959f5c394a21e37394b2d4212bb64d55d3b1cac50ece8290", "3a88bcf07ef4b70e849394225acf925ffca4ca095cdb67c74f47822e0967326d", "6ef64bae56940c3c862ead8d5844a09c9b07bb17fb771dd85ff301e11023fe24", "bf78db7ef25444f410b84380434a24cd90809d9fafd66ece3a76126f43038bc3", "eb64826f648138731e2513bc377ffe32981b4f8b7cf118ca23272abd77086329", "f783c24e767ff5b23ba67ee6a320dfcc750c9785a79a80ccbf26006e0bdfad3b"}}
}

func (p packageSpec) known(h string) bool {
	if h == "" {
		return false
	}
	if h == p.hash {
		return true
	}
	for _, old := range p.previous {
		if h == old {
			return true
		}
	}
	return false
}

func known(h string) bool { return productionSpec().known(h) }

func hashBytes(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func hashFile(p string) (string, error) {
	f, e := os.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func regular(p string) bool { s, e := os.Stat(p); return e == nil && s.Mode().IsRegular() }
func folder(p string) bool  { s, e := os.Stat(p); return e == nil && s.IsDir() }
func resolve(input string) (string, error) {
	input = strings.Trim(strings.TrimSpace(input), "\"")
	if input == "" {
		return "", fmt.Errorf("Wskaż katalog gry.")
	}
	p, e := filepath.Abs(input)
	if e != nil {
		return "", e
	}
	for _, r := range []string{p, filepath.Join(p, "SilverPalace"), filepath.Join(p, "Silver Palace", "SilverPalace")} {
		if regular(filepath.Join(r, "Binaries", "Win64", "SilverPalaceClient-Win64-Shipping.exe")) && folder(filepath.Join(r, "Content", "Paks")) {
			return r, nil
		}
	}
	return "", fmt.Errorf("Nie znaleziono klienta Silver Palace. Wybierz folder gry zawierający Binaries, Content i Saved.")
}
func version(root string) (string, error) {
	b, e := os.ReadFile(filepath.Join(root, "Saved", "Version", "Version.txt"))
	if e != nil {
		return "", fmt.Errorf("Nie można odczytać wersji gry: %w", e)
	}
	s := strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
	if strings.HasPrefix(strings.ToLower(s), "version:") {
		s = strings.TrimSpace(s[8:])
	}
	return s, nil
}
func dest(root string) string { return filepath.Join(root, "Content", "Paks", pakName) }
func installed(root string) (string, error) {
	p := dest(root)
	fi, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf("Plik docelowy nie jest zwykłym plikiem.")
	}
	return hashFile(p)
}
func conflicts(root string) error {
	for _, d := range []string{filepath.Join(root, "Content", "Paks"), filepath.Join(root, "Saved", "Paks"), filepath.Join(root, "Saved", "PersistentDownloadDir", "Paks")} {
		if !folder(d) {
			continue
		}
		e := filepath.WalkDir(d, func(p string, f os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if f.IsDir() {
				return nil
			}
			n := strings.ToLower(f.Name())
			if strings.HasSuffix(n, ".pak") && (strings.Contains(n, "-vimod") || strings.Contains(n, "-plmod")) && !strings.EqualFold(p, dest(root)) {
				return fmt.Errorf("Wykryto inny pakiet językowy: %s. Usuń go jego własnym deinstalatorem.", f.Name())
			}
			return nil
		})
		if e != nil {
			return e
		}
	}
	return nil
}
func inspect(input string) (string, string, string, error) {
	r, e := resolve(input)
	if e != nil {
		return "", "", "", e
	}
	v, e := version(r)
	if e != nil {
		return r, "", "", e
	}
	h, e := installed(r)
	return r, v, h, e
}
func backupPath(root, hash string) (string, error) {
	base, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	key := hashBytes([]byte(strings.ToLower(root)))
	return filepath.Join(base, "SilverPalacePL", "Backups", key, hash+".pak.bak"), nil
}
func writeTemp(dir string, data []byte) (string, error) {
	f, e := os.CreateTemp(dir, ".sppl-*.tmp")
	if e != nil {
		return "", e
	}
	p := f.Name()
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(p)
		return "", e
	}
	return p, nil
}
func backup(root, h string) error {
	p, e := backupPath(root, h)
	if e != nil {
		return e
	}
	if regular(p) {
		b, e := hashFile(p)
		if e != nil {
			return e
		}
		if b != h {
			return fmt.Errorf("Nieprawidłowa istniejąca kopia zapasowa.")
		}
		return nil
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	b, e := os.ReadFile(dest(root))
	if e != nil {
		return e
	}
	if hashBytes(b) != h {
		return fmt.Errorf("Plik zmienił się przed wykonaniem kopii.")
	}
	tmp, e := writeTemp(filepath.Dir(p), b)
	if e != nil {
		return e
	}
	defer os.Remove(tmp)
	return os.Rename(tmp, p)
}
func install(input string, busy func() error) (string, error) {
	spec := productionSpec()
	data, err := loadPayload()
	if err != nil {
		return "", err
	}
	spec.data = data
	return installPackage(input, busy, spec)
}

func installPackage(input string, busy func() error, spec packageSpec) (string, error) {
	r, v, h, e := inspect(input)
	if e != nil {
		return "", e
	}
	if e = checkCompatibility(r, v); e != nil {
		return "", e
	}
	if e = busy(); e != nil {
		return "", e
	}
	if e = conflicts(r); e != nil {
		return "", e
	}
	if hashBytes(spec.data) != spec.hash {
		return "", fmt.Errorf("Błędna suma kontrolna pakietu.")
	}
	if h == spec.hash {
		return "Pakiet v0.8 jest już zainstalowany i zgodny z SHA-256.", nil
	}
	if h != "" && !spec.known(h) {
		return "", fmt.Errorf("Nieznany plik docelowy. Niczego nie nadpisano.")
	}
	if h != "" {
		if e = backup(r, h); e != nil {
			return "", e
		}
	}
	p := dest(r)
	tmp, e := writeTemp(filepath.Dir(p), spec.data)
	if e != nil {
		return "", e
	}
	defer os.Remove(tmp)
	if hh, e := hashFile(tmp); e != nil || hh != spec.hash {
		return "", fmt.Errorf("Weryfikacja pliku tymczasowego nieudana.")
	}
	if e = busy(); e != nil {
		return "", e
	}
	if hh, e := installed(r); e != nil || hh != h {
		return "", fmt.Errorf("Plik docelowy zmienił się podczas instalacji.")
	}
	if e = replaceFile(tmp, p, h != ""); e != nil {
		return "", e
	}
	if hh, e := installed(r); e != nil || hh != spec.hash {
		if h != "" {
			bp, _ := backupPath(r, h)
			b, be := os.ReadFile(bp)
			if be == nil && hashBytes(b) == h {
				t, te := writeTemp(filepath.Dir(p), b)
				if te == nil {
					_ = replaceFile(t, p, true)
					_ = os.Remove(t)
				}
			}
		}
		return "", fmt.Errorf("Weryfikacja po instalacji nieudana. Nie uruchamiaj gry.")
	}
	return "Zainstalowano i zweryfikowano pakiet v0.8. Wybierz English w grze.", nil
}
func uninstall(input string, busy func() error) (string, error) {
	return uninstallPackage(input, busy, productionSpec())
}

func uninstallPackage(input string, busy func() error, spec packageSpec) (string, error) {
	r, e := resolve(input)
	if e != nil {
		return "", e
	}
	if e = busy(); e != nil {
		return "", e
	}
	h, e := installed(r)
	if e != nil {
		return "", e
	}
	if h == "" {
		return "Nie ma zainstalowanego pakietu PL.", nil
	}
	if !spec.known(h) {
		return "", fmt.Errorf("Nieznany plik. Niczego nie usunięto.")
	}
	if hh, e := installed(r); e != nil || hh != h {
		return "", fmt.Errorf("Plik docelowy zmienił się.")
	}
	if e = os.Remove(dest(r)); e != nil {
		return "", e
	}
	return "Usunięto wyłącznie rozpoznany pakiet PL. Oryginalne zasoby pozostawiono bez zmian.", nil
}
