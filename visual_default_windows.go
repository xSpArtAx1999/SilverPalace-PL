//go:build windows && !bundled

package main

// The public build draws its own neutral background and uses the system icon.
var backdrop, iconPNG []byte
