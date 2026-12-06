package main

// Abmeldung durch den Server merken und den Kopplungs-Leerlauf.
//
// Version 3.20 brachte das schon mit, der Quelltext dazu kam aber nie ins
// Repo (die Datei lag nur auf dem Bau-Rechner). Nachgebaut nach den
// Meldungen und dem Verhalten jener Fassung, mit einer Korrektur: eine
// Code-Anforderung aus dem Zustand "logged_out" legt jetzt ein frisches
// Geraet an und verbindet, statt am fehlenden Verbindungsaufbau zu
// scheitern ("not connected to WhatsApp servers").

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// abmeldungsDatei haelt fest, dass der Server uns abgemeldet hat - damit
// weder App noch Daemon nach einem Neustart in einer Schleife gegen ein
// geloeschtes Geraet anrennen.
const abmeldungsDatei = "abgemeldet"

// pairRequested: jemand hat einen Kopplungscode angefordert. Ohne Geraet
// wird sonst gar nicht verbunden (leerlaufOhneKopplung).
var pairRequested bool

func abmeldungMerken(grund string) {
	text := time.Now().Format(time.RFC3339) + " " + grund + "\n"
	if err := os.WriteFile(abmeldungsDatei, []byte(text), 0600); err != nil {
		fmt.Printf("⚠ Abmeldung nicht merkbar (%v) - naechster Start verbindet wieder\n", err)
		return
	}
	fmt.Println("📝 Abmeldung gemerkt: " + grund)
}

func abmeldungGemerkt() (string, bool) {
	data, err := os.ReadFile(abmeldungsDatei)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(data)), true
}

func abmeldungVergessen() {
	if err := os.Remove(abmeldungsDatei); err == nil {
		fmt.Println("🗑 Abmeldungsmerker entfernt")
	}
}

// startZustand: abgemeldet bleibt abgemeldet, ohne Geraet wird auf eine
// Kopplung gewartet, sonst verbunden.
func startZustand(hatGeraet bool) string {
	if grund, ok := abmeldungGemerkt(); ok {
		lastError = "Logged out by server (" + grund + ")"
		return "logged_out"
	}
	if !hatGeraet {
		return "waiting_for_pair"
	}
	return "connecting"
}

// leerlaufOhneKopplung: ohne gekoppeltes Geraet nur verbinden, wenn jemand
// einen Code will - sonst haelt der Socket das Telefon fuer nichts wach.
func leerlaufOhneKopplung() bool {
	if client == nil || client.Store.ID != nil || pairRequested {
		return false
	}
	fmt.Println("⏸ not connecting: no device and nobody asked to pair")
	return true
}

// kopplungVorbereiten: vor einer Code-Anforderung. Nach einer Abmeldung
// hat whatsmeow das Geraet geloescht; ein neues anlegen und verbinden.
func kopplungVorbereiten() error {
	pairRequested = true
	if connState == "logged_out" || (client != nil && client.Store.ID == nil &&
		!client.IsConnected() && connState != "connecting") {
		fmt.Println("🔄 pairing requested: fresh device, connecting")
		if client != nil {
			client.Disconnect()
		}
		if err := initClient(); err != nil {
			return err
		}
		connState = "waiting_for_pair"
		lastError = ""
	}
	if !client.IsConnected() {
		connectWithGuard("pair-request")
	}
	return nil
}

// storeBereit: whatsmeow legt Kontakt-, LID- und weitere Speicher erst mit
// der Kopplung an. Ohne gekoppeltes Geraet sind sie nil, und die Chatliste
// stuerzte beim Nachschlagen einer Telefonnummer ab.
func storeBereit() bool {
	return client != nil && client.Store != nil && client.Store.ID != nil &&
		client.Store.LIDs != nil && client.Store.Contacts != nil
}
