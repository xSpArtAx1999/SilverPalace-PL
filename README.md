# Silver Palace PL – Native v0.8 TEST

Nieoficjalny instalator offline polskiej lokalizacji dla Windows x64, docelowy klient Global 1.0.1.11. **Działanie w grze niepotwierdzone. Nie jest to wydanie stabilne.** Instaluj wyłącznie za zgodą wydawcy. Modyfikacje mogą grozić blokadą konta.

## Zakres zmian

- 15 tabel językowych, 64 884 rekordy, 60 375 wartości różniących się od angielskich (nie jest to miara jakości tłumaczenia).
- W pakiecie 32 zasoby: 15 tabel Client, 15 kopii Patch oraz manifest i konfiguracja.
- Kontrola SHA-256 wszystkich 16 oryginalnych archiwów angielskich przed instalacją; odmowa zapisu przy nieznanym pliku lub wersji.
- Instalator nie zastępuje oryginalnych archiwów gry; deinstalator usuwa tylko rozpoznany pakiet PL.
- Zasoby referencyjne: [Yuu v1.3.1](https://github.com/xkihuh/Yuu-Viet-Hoa/releases/tag/v1.3.1). Autor również nie potwierdził testu wyświetlania w grze.

## Kompilacja i testy publiczne

Wymagany Go 1.23 lub nowszy; lokalne wyniki z Go 1.23.2. Testy domyślnie używają **wyłącznie syntetycznych danych**; nie wymagają Silver Palace.

```powershell
go test -count=1 -v ./...
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -buildvcs=false -ldflags '-s -w -H=windowsgui -buildid=' -o SilverPalacePL.exe .
```

Publiczny EXE ma neutralną grafikę. Do instalacji wymaga legalnie pozyskanego pliku `payload.pak` obok EXE, o dokładnym SHA-256 zapisanym w [core.go](core.go). Nie wbudowuje danych gry. Wersja publiczna i wariant z osadzonym pakietem to różne pliki.

## Testy z rzeczywistymi danymi (opcjonalne)

Ustaw `SPPL_REFERENCE_DIR` na katalog zawierający 16 oryginalnych archiwów językowych (same nazwy plików). Uruchom `go test -count=1 -v ./...` na swoim systemie. Testy używają kopii w katalogach tymczasowych, nie uruchamiają gry. Porównują rzeczywiste SHA-256 z [compatibility.go](compatibility.go).

Wariant jednoplikowy: umieść legalnie pozyskane pliki `payload.pak`, `background.bgra` (880 × 500, BGRA od dołu) i `icon.png` w lokalnym katalogu `release-assets/`. Do build dodaj `-tags bundled`. Aby odtworzyć pierwotny EXE dokładnie (Go 1.23.2 i te same zasoby), użyj tej kolejności flag linkera:

```powershell
go build -tags bundled -trimpath -buildvcs=false -ldflags '-H windowsgui -s -w' -o SilverPalace_PL_Instalator_v0.8_TEST.exe .
```

 Test: `go test -tags bundled -count=1 -v ./...` (bez zmienionego GOOS). Sumy lokalnych zasobów i obu kompilacji: [SHA256.txt](SHA256.txt).

## Transparentność

[AUDYT_v0.8.md](AUDYT_v0.8.md) opisuje testy i ograniczenia. Pierwotnie użyto innej kolejności flag linkera; to zmieniało identyfikator Go i SHA-256. Po odtworzeniu właściwego polecenia z Go 1.23.2 oraz tymi samymi lokalnymi zasobami uzyskano identyczny EXE, potwierdzony przez SHA-256 i porównanie bajtowe. Wariant bez build ID ma osobną sumę. Publiczna kompilacja nie jest jeszcze przetestowana na żywym kliencie ani w GUI Windows. [GitHub Actions](../../actions) sprawdza kod i buduje wariant publiczny bez zasobów.

MIT obejmuje kod instalatora, nie zasoby gry, grafikę ani tłumaczenia. Repozytorium nie zawiera PAK, EXE innych autorów, oryginalnych tekstów, kluczy, danych konta ani niepublikowanych zasobów gry. Odtworzenie całego pakietu językowego wymaga legalnie pozyskanych danych lokalnych; publiczny kod instalatora nie zastępuje tych danych. Uwagi, niezależne audyty i PR mile widziane.
