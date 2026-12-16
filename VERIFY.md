# Weryfikacja wydania Native v0.6 REPRO

## Co jest potwierdzone

Dwie lokalne kompilacje Windows x64 z tego samego kodu i zasobów w osobnych katalogach dały identyczny SHA-256. Dodatkowo skrypt verify_download.py odtworzył cały EXE z kodu oraz zasobów pobranych z badanego pliku bez uruchamiania tego pliku. Wynik porównania bajt po bajcie: PASS. To nie jest niezależny audyt bezpieczeństwa ani podpis cyfrowy.

Stary EXE v0.6 ma inną sumę; poniższa procedura dotyczy wyłącznie nowego pliku SilverPalace_PL_Instalator_v0.6_REPRO.exe. Pakiet językowy pozostaje ten sam. Raport BUILD_REPORT_v0.6_REPRO.json dokumentuje wejścia i ustawienia kompilacji.

## Sprawdzenie pobranego EXE

PowerShell:
```powershell
Get-FileHash .\SilverPalace_PL_Instalator_v0.6_REPRO.exe -Algorithm SHA256
```

Porównaj wynik z SHA256_REPRO.txt. Suma kontrolna wykrywa różnicę w pliku, ale nie dowodzi bezpieczeństwa kodu.

## Niezależna kompilacja i porównanie

Wymagany Git, Python 3 oraz dokładnie Go 1.23.2, używany dla odtwarzalności tego historycznego wydania. Zalecane odizolowane środowisko Linux/WSL x64 (na nim wykonano test). Kod należy pobrać z zatwierdzonego tagu wydania, po jego utworzeniu.

```bash
git clone https://github.com/xSpArtAx1999/SilverPalace-PL.git
cd SilverPalace-PL
python3 verify_download.py /sciezka/do/SilverPalace_PL_Instalator_v0.6_REPRO.exe
```

Skrypt sprawdza SHA-256 EXE, wyodrębnia lokalnie dokładnie określone, wbudowane zasoby, sprawdza ich sumy i odbudowuje EXE dwa razy. Nie uruchamia pobranego EXE, nie przesyła zasobów i usuwa katalog tymczasowy. PASS oznacza identyczność bajtową. Nie potwierdza praw do grafiki i tłumaczenia ani bezpieczeństwa gry online.

## Automatyczny CI

Workflow .github/workflows/reproducibility.yml buduje i testuje kod z neutralnymi danymi testowymi, bez zasobów gry. Publikuje wyłącznie raport i sumę kontrolną testowego pliku, nie plik EXE. Testowy hash nie jest hashem wydania. Opcjonalny test aktualizacji starego PAK jest pomijany bez odpowiedniego pliku.

## Dystrybucja

Repozytorium pozostaje publiczne na licencji MIT dotyczącej kodu. Nie zawiera gry ani pakietu językowego. Publikacja właściwego EXE wymaga odpowiednich praw do dystrybucji jego zasobów. Po ich uzyskaniu należy dodać nowy EXE i SHA256_REPRO.txt do wydania, którego tag wskazuje wersję kodu z raportu. Nie publikować testowego EXE.
