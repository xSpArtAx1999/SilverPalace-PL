# Silver Palace PL

Nieoficjalny instalator offline polskiej lokalizacji Native v0.6 dla Windows x64 (klient gry 1.0.1.8).

## Użycie

Zamknij grę i launcher, uruchom instalator, wybierz katalog gry i zainstaluj spolszczenie. W grze wybierz English. Deinstalator usuwa wyłącznie rozpoznany pakiet PL.

## Kompilacja z publicznego kodu

Wymagany Go (moduł zgodny z Go 1.23; zalecana wspierana wersja). Nie potrzeba PAK, grafiki ani Pythona do kompilacji i testów.

PowerShell:

```powershell
go test ./...
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -buildvcs=false -ldflags '-s -w -H=windowsgui -buildid=' -o SilverPalacePL.exe .
```

Standardowy EXE ma neutralną grafikę. Do instalacji wymaga oryginalnego pakietu Native v0.6 jako `payload.pak` obok EXE; jego oczekiwany SHA-256 jest zapisany w core.go.

## Jednoplikowe wydanie

Wariant z grafiką i pakietem w EXE: umieść legalnie pozyskane pliki `payload.pak`, `background.bgra` (880 × 500, BGRA od dołu) i `icon.png` w lokalnym katalogu `release-assets/`. Do polecenia build dodaj `-tags bundled`. Test wariantu: `go test -tags bundled ./...` (bez ustawionego GOOS innego niż system hosta).

[Actions](../../actions) testuje publiczny wariant bez danych gry. [SHA256.txt](SHA256.txt) dotyczy lokalnej kompilacji v0.6 CLEAN z Go 1.23.2 i prywatnymi zasobami; nie jest dowodem bezpieczeństwa. Sam EXE nie jest publikowany przez CI. Poprzednie instrukcje i sumy są zachowane w [historii](../../tree/b5cf49a5a6caec37fe1d29efee6955c7ede217cf106f417caf30a38c8fd1e9dd).

## Licencja

MIT obejmuje kod instalatora, nie zasoby gry ani tłumaczenia. Przed dystrybucją i użyciem modyfikacji należy sprawdzić uprawnienia wydawcy. Projekt nie jest oficjalnie związany z producentem gry.

Uwagi i poprawki: Issues oraz Pull Requests są mile widziane.
