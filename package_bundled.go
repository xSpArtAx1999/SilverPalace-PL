//go:build bundled

package main

import _ "embed"

//go:embed release-assets/payload.pak
var bundledPayload []byte

func loadPayload() ([]byte, error) { return bundledPayload, nil }
