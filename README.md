# Silver Palace PL — instalator offline

Kod źródłowy uproszczonego, nieoficjalnego instalatora polskiej lokalizacji Native v0.6 dla Windows x64. Instalator nie zawiera systemu aktualizacji online. Wykrywa typowe katalogi gry, pozwala wybrać katalog ręcznie, sprawdza wersję klienta 1.0.1.8 i sumy kontrolne znanych pakietów, obsługuje instalację, kopie zapasowe poprzedniego pakietu PL i deinstalację. Nie jest powiązany z wydawcą gry.

## Zakres repozytorium

Repozytorium obejmuje kod instalatora i testy, nie obejmuje tekstów, grafiki ani pakietów PAK gry. Plik EXE zawierający te zasoby nie jest tutaj dystrybuowany. Przed dystrybucją spolszczenia i grafiki należy uzyskać odpowiednie uprawnienia. Modyfikowanie klienta może naruszać regulamin gry.

## Budowanie lokalne

Wymagany Go 1.23 lub nowszy. W katalogu projektu umieść pozyskany zgodnie z prawem pakiet Native v0.6 jako `payload.pak` (SHA-256 `eb64826f648138731e2513bc377ffe32981b4f8b7cf118ca23272abd77086329`). Bez niego kompilacja nie jest możliwa. Kod pozostaje zgodny z wydaną wersją; zasoby trzeba dostarczyć oddzielnie.

Do interfejsu przygotuj `background.bgra` (880 × 500, BGRA, wiersze od dołu) i `icon.png` (np. 48 × 48). Możesz wygenerować neutralne, niezależne od gry zasoby skryptem `python make_neutral_assets.py` (wymaga Python 3 i Pillow: `python -m pip install Pillow`). Jeśli masz prawo do użycia własnej grafiki `artwork.webp`, skrypt `make_background.py` pozwala przygotować oryginalny układ tła (wymaga Pillow i NumPy). Zasób ikony EXE `.syso` z wcześniejszego wydania jest opcjonalny i nie jest częścią repozytorium.

PowerShell:

```powershell
go test -v ./...
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -ldflags '-s -w -H=windowsgui' -o SilverPalace_PL_Instalator_v0.6.exe .
```

Opcjonalny test aktualizacji wymaga wskazania zgodnie pozyskanego pakietu v0.4.1 w zmiennej `SPPL_OLD_PAK_TEST`. Testy wykonują operacje na katalogach tymczasowych, nie na zainstalowanej grze. Kompilacja z innymi zasobami lub inną wersją narzędzi nie daje identycznego pliku EXE co wcześniejsze wydanie.

## Licencja

Licencja MIT (LICENSE) dotyczy wyłącznie własnego kodu instalatora. Nie obejmuje zasobów gry ani tłumaczeń. Projekt nie jest oficjalnym produktem wydawcy.

## Suma kontrolna

Plik SHA256.txt dokumentuje sumę kontrolną istniejącego instalatora v0.6. Sam plik EXE nie jest publikowany w tym repozytorium. Suma kontrolna nie jest podpisem cyfrowym ani dowodem bezpieczeństwa.

## Weryfikacja odtwarzalnej kompilacji

Nowa kompilacja **v0.6 REPRO** zachowuje ten sam pakiet językowy i interfejs. Dwie lokalne kompilacje oraz ponowna kompilacja z zasobów wyodrębnionych z EXE dały identyczny wynik.

- [Instrukcja weryfikacji](VERIFY.md)
- [SHA-256 nowego EXE](SHA256_REPRO.txt)
- [Raport kompilacji](BUILD_REPORT_v0.6_REPRO.json)
- [GitHub Actions — testy z neutralnymi danymi](https://github.com/xSpArtAx1999/SilverPalace-PL/actions)

Stary SHA256.txt dotyczy poprzedniej binarki. Nowa binarka nie jest jeszcze załączona do Releases. CI nie publikuje zasobów gry i nie stanowi niezależnego audytu bezpieczeństwa.
