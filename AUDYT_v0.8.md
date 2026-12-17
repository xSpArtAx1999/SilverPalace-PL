# Audyt v0.8 TEST — 17.12.2026

## Wyniki lokalne (Linux, Go 1.23.2)

| Test | Wynik |
|---|---|
| Publiczne testy instalatora, syntetyczne dane | 12/12 PASS |
| Testy z 16 rzeczywistymi archiwami referencyjnymi | 12/12 PASS |
| Wariant bundled, rzeczywiste archiwa i lokalny PAK | 14/14 PASS |
| Kompilacja Windows x64, wariant publiczny | PASS |
| Kompilacja Windows x64, wariant bundled | PASS |
| Dwukrotna kompilacja bundled, zgodność SHA-256 | PASS |
| Odtworzenie wcześniej przekazanego EXE bajt w bajt | PASS (SHA-256 i cmp) |
| Uruchomienie GUI na Windows | NIE TESTOWANO |
| Wyświetlanie lokalizacji w grze 1.0.1.11 | NIE TESTOWANO |

Publiczne testy: zgodność hashy, brak zasobu, zmieniona zawartość o tym samym rozmiarze, instalacja/deinstalacja, błędna wersja, nieznany plik, aktywny proces (symulacja), konflikt pakietów, uszkodzony pakiet, odmowa danych testowych w produkcji, wykrycie katalogu, kopia zapasowa.

Oryginalny EXE odtworzono za pomocą Go 1.23.2, GOOS=windows, GOARCH=amd64, CGO_ENABLED=0 oraz `go build -tags bundled -trimpath -buildvcs=false -ldflags '-H windowsgui -s -w'`. Początkowa różnica wynikała z innych flag linkera i identyfikatora kompilacji, a nie zmiany lokalizacji.

## Raport lokalnego pakietu (nie dowód działania gry)

- 10 740 521 B, 32 zasoby, 15 unikalnych tabel, 64 884 rekordy, 60 375 wartości różniących się od EN.
- 1 nowy i 14 zmienionych wpisów źródłowych w c_en. Pozostałe tabele bez zmian źródłowych względem poprzedniej referencji.
- Odczyt wszystkich rekordów, kontrola indeksów i SHA-1 danych, zgodność dwóch kopii tabel weryfikowane podczas kompilacji offline.
- Hash oryginalnego PAK i binariów w SHA256.txt; hashe 16 wejściowych archiwów w compatibility.go.
- Referencja Yuu v1.3.1 EXE SHA-256: 33198c93c9497e681579f718a3c281826937d337123ef223429752efc2644b1b.

Nie publikujemy tekstów ani zasobów gry. Nie udowodniono zgodności z klientem online, bezpieczeństwa konta ani pełnej jakości tłumaczenia. Testy publiczne nie zawierają oryginalnych zasobów. Ten raport nie jest niezależnym audytem bezpieczeństwa.
