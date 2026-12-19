// Package i18n gestisce la lingua dei messaggi: italiano o inglese.
package i18n

import (
	"strings"
	"sync/atomic"
)

var english atomic.Bool

// Resolve decide la lingua: vale la scelta dell'utente, altrimenti italiano se
// il sistema è in italiano e inglese in tutti gli altri casi.
func Resolve(choice, system string) string {
	if choice == "it" || choice == "en" {
		return choice
	}
	lang, _, _ := strings.Cut(strings.ReplaceAll(strings.ToLower(system), "_", "-"), "-")
	if lang == "it" {
		return "it"
	}
	return "en"
}

func Set(lang string) { english.Store(lang == "en") }

// T sceglie il testo nella lingua corrente.
func T(it, en string) string {
	if english.Load() {
		return en
	}
	return it
}
