//go:build windows && bundled

package main

import _ "embed"

//go:embed release-assets/background.bgra
var backdrop []byte

//go:embed release-assets/icon.png
var iconPNG []byte
