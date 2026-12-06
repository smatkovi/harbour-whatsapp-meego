package main

import (
	"os"
	"testing"
)

func TestAbmeldungUeberlebtNeustart(t *testing.T) {
	dir := t.TempDir()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)

	if got := startZustand(true); got != "connecting" {
		t.Fatalf("ohne Merker: %q", got)
	}
	if got := startZustand(false); got != "waiting_for_pair" {
		t.Fatalf("ohne Geraet: %q", got)
	}
	abmeldungMerken("Verbindungsfehler: 401: logged out from another device")
	if got := startZustand(false); got != "logged_out" {
		t.Fatalf("nach Abmeldung: %q", got)
	}
	abmeldungVergessen()
	if _, ok := abmeldungGemerkt(); ok {
		t.Fatal("Merker nach dem Vergessen noch da")
	}
}
