package i18n

import "testing"

func TestResolve(t *testing.T) {
	for _, c := range [][3]string{
		{"", "it", "it"}, {"", "it-IT", "it"}, {"", "it_CH.UTF-8", "it"}, {"", "IT-it", "it"},
		{"", "en-US", "en"}, {"", "de-DE", "en"}, {"", "", "en"}, {"", "ita", "en"},
		{"it", "en-US", "it"}, {"en", "it-IT", "en"}, {"fr", "it-IT", "it"},
	} {
		if got := Resolve(c[0], c[1]); got != c[2] {
			t.Errorf("Resolve(%q, %q) = %q, atteso %q", c[0], c[1], got, c[2])
		}
	}
}
