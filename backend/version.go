package main

// The WhatsApp Web version this client announces.
//
// whatsmeow ships a fixed version that WhatsApp eventually refuses with
// "Client outdated (405)". Before connecting, fetch the current version
// from web.whatsapp.com once per run (again after a 405) and never go below
// a known-good floor. Same approach as whats4linux.

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
)

// minWAVersion: accepted by the server on 2026-11-24 (whats4linux).
var minWAVersion = store.WAVersionContainer{2, 3000, 1056039834}

var (
	versionMu      sync.Mutex
	versionFetched bool
)

func versionLess(a, b store.WAVersionContainer) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

func raiseVersion(v store.WAVersionContainer) bool {
	if !versionLess(store.GetWAVersion(), v) {
		return false
	}
	store.SetWAVersion(v)
	return true
}

// ensureCurrentVersion reports whether the announced version was raised.
func ensureCurrentVersion(force bool) bool {
	versionMu.Lock()
	defer versionMu.Unlock()
	changed := raiseVersion(minWAVersion)
	if versionFetched && !force {
		return changed
	}
	c, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	latest, err := whatsmeow.GetLatestVersion(c, nil)
	if err != nil {
		fmt.Printf("ℹ WhatsApp Web version not fetched, using %s: %v\n", store.GetWAVersion(), err)
		return changed
	}
	versionFetched = true
	if raiseVersion(*latest) {
		fmt.Printf("ℹ using WhatsApp Web version %s\n", latest)
		changed = true
	}
	return changed
}
