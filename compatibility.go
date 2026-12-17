package main

import (
	"fmt"
	"path/filepath"
)

const experimental = supported

// SHA-256 of the original English resources supplied for client 1.0.1.11.
var expectedTextHashes = map[string]string{
	"DLC-1.0.1.9-Text-001/pakchunk11000-EnglishChapter000Text-WindowsClient.pak": "448db3c03ad3d827d4b0eb1eac9f52d114d7da2dd95ce2c81af7bc6988670329",
	"DLC-1.0.1.9-Text-001/pakchunk11001-EnglishChapter001Text-WindowsClient.pak": "43f12b4e016639bc773657522cdd57669275beeae0d7c02d6d19a4c5bff295b8",
	"DLC-1.0.1.9-Text-001/pakchunk11002-EnglishChapter002Text-WindowsClient.pak": "a597a44558391f54c6d9c843d204d081f58fbad786c7b6ae59a9a143df818dd2",
	"DLC-1.0.1.9-Text-001/pakchunk11300-EnglishChapter300Text-WindowsClient.pak": "c19a0899a2e92bbedfe9e34c610301ea197f966ee77d90b69edf5388386cd91b",
	"DLC-1.0.1.9-Text-001/pakchunk11400-EnglishChapter400Text-WindowsClient.pak": "f4bc8e064020daf40cef18b998368ce98da9bd9ce73c057eccb6ebbd9dbb1f27",
	"DLC-1.0.1.9-Text-001/pakchunk11500-EnglishChapter500Text-WindowsClient.pak": "cf17bdf49be9ef1c769dc2a9f27b86060d718c8eaaef534b6ddecd3c2af1dd68",
	"DLC-1.0.1.9-Text-001/pakchunk11600-EnglishChapter600Text-WindowsClient.pak": "ccb655ce71fa85a758add3f221d8a6d90478333ecc15ba0fe23746042d57f77f",
	"DLC-1.0.1.9-Text-001/pakchunk11700-EnglishChapter700Text-WindowsClient.pak": "9a61989a6dcc4407a2d479672de93c9931c2396278bd206bf62740f25930e6b7",
	"DLC-1.0.1.9-Text-001/pakchunk11702-EnglishChapter702Text-WindowsClient.pak": "8d8309cf607453aded25baceefa1b4febb426adb07c361914a5cd993079640af",
	"DLC-1.0.1.9-Text-001/pakchunk11703-EnglishChapter703Text-WindowsClient.pak": "0ec20eadcb52fdafd52df5636a11e110eaf4cdfa649d2c70a427afe8f244e454",
	"DLC-1.0.1.9-Text-001/pakchunk11800-EnglishChapter800Text-WindowsClient.pak": "51571feb6304490741becef0466325a104204770ac7b803c4e453675a1921f35",
	"DLC-1.0.1.9-Text-001/pakchunk11801-EnglishChapter801Text-WindowsClient.pak": "edd195208e1793b4e756e158736c8a6fcf0872a6d4996d6f1ab70a927a3e5e07",
	"DLC-1.0.1.9-Text-001/pakchunk11802-EnglishChapter802Text-WindowsClient.pak": "7b036fe10a25ecea2914bb46814a7772569dade000428f1ce5fe0929ede5e51a",
	"DLC-1.0.1.9-Text-001/pakchunk11900-EnglishChapter900Text-WindowsClient.pak": "474267a8256798a184e9a61faaddbac93d26f29f27cce16a1593f626342f8cb4",
	"DLC-1.0.1.9-Text-001/pakchunk11999-EnglishChapter999Text-WindowsClient.pak": "86ea12e98c2b1e3411013c2bddf425229ab0e5c21e976c78f2f5dae865837c21",
	"Text-1.0.1.9-001/pakchunk81-EnglishText-WindowsClient.pak":                  "1c2940d7d52a52e5046b9902fd42f760b5764abbfb746da8142019817f0ac574",
}

func checkCompatibility(root, v string) error {
	if v != supported {
		return fmt.Errorf("Nieobsługiwana wersja gry: %s. Instalacja zablokowana.", v)
	}
	for name, want := range expectedTextHashes {
		p := filepath.Join(root, "Saved", "PersistentDownloadDir", "Paks", filepath.FromSlash(name))
		got, err := hashFile(p)
		if err != nil || got != want {
			return fmt.Errorf("Niezgodny oryginalny pakiet: %s. Instalacja zablokowana.", filepath.Base(name))
		}
	}
	return nil
}
