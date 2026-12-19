package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"aud2vid/internal/i18n"
	"aud2vid/internal/media"
	"aud2vid/internal/settings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App espone all'interfaccia le funzioni del programma.
type App struct {
	ctx      context.Context
	store    settings.Store
	previews *media.Previews

	mu     sync.Mutex
	cancel context.CancelFunc // diverso da nil durante una conversione
	done   chan struct{}
}

func NewApp() *App {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return &App{ctx: context.Background(), previews: &media.Previews{}, store: settings.Store{Dir: filepath.Join(dir, "Aud2Vid")}}
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.Lock()
	busy := a.cancel != nil
	a.mu.Unlock()
	if !busy {
		return false
	}
	quit, stay := i18n.T("Esci", "Quit"), i18n.T("Continua", "Keep converting")
	res, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type: runtime.QuestionDialog, Title: i18n.T("Conversione in corso", "Conversion in progress"),
		Message: i18n.T("Se esci adesso il video non verrà creato. Vuoi uscire?", "If you quit now, the video won't be created. Quit anyway?"),
		Buttons: []string{quit, stay}, DefaultButton: stay, CancelButton: stay,
	})
	return err == nil && res != quit && res != "Yes"
}

// shutdown aspetta che ffmpeg si fermi e che il file provvisorio sia rimosso.
func (a *App) shutdown(context.Context) {
	defer a.previews.Close()
	a.mu.Lock()
	cancel, done := a.cancel, a.done
	a.mu.Unlock()
	if cancel != nil {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
	}
}

// dataHandler fornisce immagini, forme d'onda e audio da ascoltare. È un tipo
// separato perché i metodi pubblici di App diventano funzioni dell'interfaccia.
type dataHandler struct {
	store    settings.Store
	previews *media.Previews
}

func (h dataHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	kind, name, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	var data []byte
	switch kind {
	case "immagini":
		http.ServeFile(w, r, h.store.AssetPath(name))
		return
	case "onda":
		data = h.previews.Peaks(name)
	case "ascolto":
		from, _ := strconv.ParseInt(r.URL.Query().Get("da"), 10, 64)
		count, _ := strconv.ParseInt(r.URL.Query().Get("n"), 10, 64)
		data, _ = h.previews.Read(name, from, count)
	}
	if len(data) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}

type InitialState struct {
	Settings  settings.Settings `json:"settings"`
	Defaults  settings.Settings `json:"defaults"`
	Language  string            `json:"language"` // lingua effettiva, "it" o "en"
	ToolError string            `json:"toolError"`
	Version   string            `json:"version"`
}

// Init riceve la lingua del sistema, che il browser integrato già conosce.
func (a *App) Init(systemLanguage string) InitialState {
	s := InitialState{Settings: a.store.Load(), Defaults: settings.Default(), Version: version()}
	l := a.SetLanguage(s.Settings.Language, systemLanguage)
	s.Language, s.ToolError = l.Language, l.ToolError
	return s
}

type LanguageState struct {
	Language  string `json:"language"`
	ToolError string `json:"toolError"`
}

// SetLanguage cambia la lingua dei messaggi; choice vuoto segue il sistema.
func (a *App) SetLanguage(choice, systemLanguage string) LanguageState {
	s := LanguageState{Language: i18n.Resolve(choice, systemLanguage)}
	i18n.Set(s.Language)
	a.updateMenu()
	if _, err := media.FindTools(); err != nil {
		s.ToolError = err.Error()
	}
	return s
}

func (a *App) SaveSettings(s settings.Settings) error { return a.store.Save(s) }

// ChooseAudio restituisce un elenco vuoto se l'utente annulla.
func (a *App) ChooseAudio(multiple bool) ([]string, error) {
	opts := runtime.OpenDialogOptions{
		Title: i18n.T("Scegli la registrazione", "Choose the recording"),
		Filters: []runtime.FileFilter{
			{DisplayName: i18n.T("Audio e video", "Audio and video"), Pattern: "*.mp3;*.wav;*.m4a;*.aac;*.ogg;*.opus;*.flac;*.wma;*.aif;*.aiff;*.amr;*.3gp;*.mp4;*.mov;*.mkv;*.webm"},
			{DisplayName: i18n.T("Tutti i file", "All files"), Pattern: "*.*"},
		},
	}
	if multiple {
		return runtime.OpenMultipleFilesDialog(a.ctx, opts)
	}
	path, err := runtime.OpenFileDialog(a.ctx, opts)
	if path == "" {
		return nil, err
	}
	return []string{path}, err
}

func (a *App) ProbeAudio(path string) (media.AudioInfo, error) {
	t, err := media.FindTools()
	if err != nil {
		return media.AudioInfo{}, err
	}
	return t.Probe(a.ctx, path)
}

type AnalysisProgress struct {
	ID      string  `json:"id"`
	Seconds float64 `json:"seconds"`
}

// Analyze prepara forma d'onda e ascolto, e restituisce la durata esatta.
func (a *App) Analyze(id, path string) (float64, error) {
	t, err := media.FindTools()
	if err != nil {
		return 0, err
	}
	return a.previews.Analyze(a.ctx, t, id, path, func(sec float64) {
		runtime.EventsEmit(a.ctx, "analysis", AnalysisProgress{id, sec})
	})
}

func (a *App) Release(id string) { a.previews.Release(id) }

func (a *App) ChooseImage() (string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   i18n.T("Scegli l'immagine", "Choose the image"),
		Filters: []runtime.FileFilter{{DisplayName: i18n.T("Immagini", "Images"), Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.svg;*.gif;*.bmp"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return a.store.ImportImage(path)
}

func (a *App) ImportImage(path string) (string, error) { return a.store.ImportImage(path) }

// SuggestOutput propone un nome libero, vicino all'audio se non c'è una cartella preferita.
func (a *App) SuggestOutput(audio, dir string) string {
	if i, err := os.Stat(dir); dir == "" || err != nil || !i.IsDir() {
		dir = filepath.Dir(audio)
	}
	base := strings.TrimSuffix(filepath.Base(audio), filepath.Ext(audio))
	for n := 1; ; n++ {
		name := base + ".mp4"
		if n > 1 {
			name = fmt.Sprintf("%s (%d).mp4", base, n)
		}
		p := filepath.Join(dir, name)
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) || n > 999 {
			return p
		}
	}
}

func (a *App) ChooseOutput(current string) (string, error) {
	p, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: i18n.T("Salva il video", "Save the video"), DefaultDirectory: filepath.Dir(current), DefaultFilename: filepath.Base(current),
		Filters: []runtime.FileFilter{{DisplayName: i18n.T("Video MP4", "MP4 video"), Pattern: "*.mp4"}},
	})
	if err == nil && p != "" && !strings.EqualFold(filepath.Ext(p), ".mp4") {
		p += ".mp4"
	}
	return p, err
}

func (a *App) Exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

type Progress struct {
	Seconds float64 `json:"seconds"`
	Total   float64 `json:"total"`
}

// CreateVideo restituisce false se l'utente ha annullato.
func (a *App) CreateVideo(pngBase64 string, tracks []media.Track, out string, overwrite bool, s settings.Settings) (bool, error) {
	s.Normalize()
	if a.Exists(out) {
		for _, tr := range tracks {
			if !same(tr.Path, out) {
				continue
			}
			return false, errors.New(i18n.T("il video non può sostituire la registrazione originale: scegli un altro nome", "the video can't replace the original recording: choose another name"))
		}
		if !overwrite {
			return false, errors.New(i18n.T("esiste già un file con questo nome", "a file with this name already exists"))
		}
	}
	data, err := base64.StdEncoding.DecodeString(pngBase64)
	if err != nil {
		return false, err
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Dx() != s.Video.Width || img.Bounds().Dy() != s.Video.Height {
		return false, errors.New(i18n.T("lo sfondo non è stato preparato correttamente", "the background wasn't prepared correctly"))
	}
	tools, err := media.FindTools()
	if err != nil {
		return false, err
	}

	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.mu.Lock()
	if a.cancel != nil {
		a.mu.Unlock()
		return false, errors.New(i18n.T("c'è già una conversione in corso", "a conversion is already running"))
	}
	done := make(chan struct{})
	a.cancel, a.done = cancel, done
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.cancel = nil
		a.mu.Unlock()
		close(done)
	}()

	dir, err := os.MkdirTemp("", "aud2vid-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	// Immagine non compressa: FFmpeg la legge senza bisogno di altre librerie.
	bg := filepath.Join(dir, "sfondo.ppm")
	if err := os.WriteFile(bg, media.PPM(img), 0o600); err != nil {
		return false, err
	}
	err = tools.Encode(ctx, bg, tracks, out, s.Video, s.Audio, func(sec, total float64) {
		runtime.EventsEmit(a.ctx, "progress", Progress{sec, total})
	})
	if errors.Is(err, context.Canceled) {
		return false, nil
	}
	return err == nil, err
}

func same(x, y string) bool {
	i, err1 := os.Stat(x)
	j, err2 := os.Stat(y)
	return err1 == nil && err2 == nil && os.SameFile(i, j)
}

func (a *App) Cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *App) Reveal(path string) error {
	var c *exec.Cmd
	switch goruntime.GOOS {
	case "darwin":
		c = exec.Command("open", "-R", path)
	case "windows":
		c = exec.Command("explorer", "/select,", path)
	default:
		c = exec.Command("xdg-open", filepath.Dir(path))
	}
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait()
	return nil
}
