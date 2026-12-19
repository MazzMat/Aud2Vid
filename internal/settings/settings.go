// Package settings salva le preferenze dell'utente e le copie di loghi e sfondi.
package settings

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"aud2vid/internal/i18n"
)

type Video struct {
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	FPS         int    `json:"fps"`
	BitrateK    int    `json:"bitrateK"`
	KeyframeSec int    `json:"keyframeSec"`
	Profile     string `json:"profile"`
	// StrictCBR aggiunge dati di riempimento per un bitrate davvero costante.
	StrictCBR bool `json:"strictCBR"`
}

type Audio struct {
	BitrateK   int `json:"bitrateK"`
	SampleRate int `json:"sampleRate"`
	Channels   int `json:"channels"`
}

type Background struct {
	UseImage  bool   `json:"useImage"`
	UseText   bool   `json:"useText"`
	Image     string `json:"image"` // nome del file copiato tra i dati dell'app
	Logo      string `json:"logo"`
	Color     string `json:"color"`
	TextColor string `json:"textColor"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
}

// Template è un modello salvato dall'utente: grafica e parametri, senza i testi.
type Template struct {
	Name       string     `json:"name"`
	Video      Video      `json:"video"`
	Audio      Audio      `json:"audio"`
	Background Background `json:"background"`
}

type Settings struct {
	Advanced  bool       `json:"advanced"`
	Templates []Template `json:"templates"`
	// Language è "it", "en" oppure vuoto per seguire il sistema operativo.
	Language   string     `json:"language"`
	Video      Video      `json:"video"`
	Audio      Audio      `json:"audio"`
	Background Background `json:"background"`
	OutputDir  string     `json:"outputDir"`
	// Titolo e audio dell'ultimo video riuscito, per avvisare se il titolo è rimasto uguale.
	LastTitle string `json:"lastTitle"`
	LastAudio string `json:"lastAudio"`
}

func Default() Settings {
	return Settings{
		Templates:  []Template{},
		Video:      Video{Width: 1280, Height: 720, FPS: 25, BitrateK: 100, KeyframeSec: 2, Profile: "high"},
		Audio:      Audio{BitrateK: 160, SampleRate: 48000, Channels: 2},
		Background: Background{UseText: true, Color: "#12264a", TextColor: "#ffffff"},
	}
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Normalize sostituisce i valori non validi con quelli predefiniti.
func (s *Settings) Normalize() {
	normalize(&s.Video, &s.Audio, &s.Background)
	if s.Templates == nil {
		s.Templates = []Template{}
	}
	for i := range s.Templates {
		t := &s.Templates[i]
		t.Background.Title, t.Background.Subtitle = "", ""
		normalize(&t.Video, &t.Audio, &t.Background)
	}
	if s.Language != "it" && s.Language != "en" {
		s.Language = ""
	}
}

func normalize(v *Video, a *Audio, b *Background) {
	d := Default()
	if v.Width < 160 || v.Width > 3840 || v.Height < 90 || v.Height > 2160 || v.Width%2 != 0 || v.Height%2 != 0 {
		v.Width, v.Height = d.Video.Width, d.Video.Height
	}
	fix(&v.FPS, 1, 60, d.Video.FPS)
	fix(&v.BitrateK, 50, 50000, d.Video.BitrateK)
	fix(&v.KeyframeSec, 1, 30, d.Video.KeyframeSec)
	if v.Profile != "high" && v.Profile != "main" && v.Profile != "baseline" {
		v.Profile = d.Video.Profile
	}
	fix(&a.BitrateK, 32, 320, d.Audio.BitrateK)
	if a.SampleRate != 44100 && a.SampleRate != 48000 {
		a.SampleRate = d.Audio.SampleRate
	}
	fix(&a.Channels, 1, 2, d.Audio.Channels)
	if !hexColor.MatchString(b.Color) {
		b.Color = d.Background.Color
	}
	if !hexColor.MatchString(b.TextColor) {
		b.TextColor = d.Background.TextColor
	}
}

func fix(v *int, min, max, def int) {
	if *v < min || *v > max {
		*v = def
	}
}

type Store struct{ Dir string }

func (st Store) file() string { return filepath.Join(st.Dir, "impostazioni.json") }

// Load restituisce i valori predefiniti se il file manca o è danneggiato.
func (st Store) Load() Settings {
	s := Default()
	data, err := os.ReadFile(st.file())
	if err != nil || json.Unmarshal(data, &s) != nil {
		return Default()
	}
	s.Normalize()
	names := []*string{&s.Background.Image, &s.Background.Logo}
	for i := range s.Templates {
		names = append(names, &s.Templates[i].Background.Image, &s.Templates[i].Background.Logo)
	}
	for _, name := range names {
		if _, err := os.Stat(st.AssetPath(*name)); err != nil {
			*name = ""
		}
	}
	return s
}

func (st Store) Save(s Settings) error {
	s.Normalize()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(st.Dir, 0o755); err != nil {
		return err
	}
	tmp := st.file() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, st.file())
}

// AssetPath accetta solo nomi semplici, così non si può uscire dalla cartella.
func (st Store) AssetPath(name string) string {
	if name == "" || name != filepath.Base(name) || strings.ContainsAny(name, `/\`) || name == ".." || name == "." {
		return filepath.Join(st.Dir, "immagini", "non-valido")
	}
	return filepath.Join(st.Dir, "immagini", name)
}

var imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".svg": true, ".gif": true, ".bmp": true}

const maxImage = 50 << 20

// ImportImage copia l'immagine tra i dati dell'app e restituisce il nome della copia.
func (st Store) ImportImage(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if !imageExt[ext] {
		return "", fmt.Errorf("%s: %s", i18n.T("formato immagine non supportato", "unsupported image format"), ext)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxImage+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxImage {
		return "", errors.New(i18n.T("l'immagine supera i 50 MB", "the image is larger than 50 MB"))
	}
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:12]) + ext
	dst := st.AssetPath(name)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", err
	}
	return name, os.WriteFile(dst, data, 0o644)
}
