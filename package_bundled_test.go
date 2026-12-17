//go:build bundled

package main

import "testing"

func TestBundledPayload(t *testing.T) {
	r := fixture(t)
	if _, err := install(r, idle); err != nil {
		t.Fatal(err)
	}
	requireHash(t, r, current)
	if _, err := uninstall(r, idle); err != nil {
		t.Fatal(err)
	}
	requireHash(t, r, "")
}

func TestBundledExperimentalPayload(t *testing.T) {
	r := experimentalFixture(t)
	if _, err := install(r, idle); err != nil {
		t.Fatal(err)
	}
	requireHash(t, r, current)
	if _, err := uninstall(r, idle); err != nil {
		t.Fatal(err)
	}
	requireHash(t, r, "")
}
