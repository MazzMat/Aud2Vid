package media

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"aud2vid/internal/i18n"
)

const (
	PreviewRate = 16000 // mono a 16 bit: circa 115 MB per ora
	peakSamples = 320   // un picco ogni 20 ms
	previewDir  = "aud2vid-ascolto-"
)

// Previews conserva una copia temporanea e leggera di ogni audio, usata per la
// forma d'onda e per l'ascolto: funziona con ogni formato e ci si può spostare
// con precisione.
type Previews struct {
	mu    sync.Mutex
	dir   string
	items map[string]*preview
}

type preview struct {
	cancel context.CancelFunc
	file   *os.File // nil finché l'analisi non è finita
	peaks  []byte
}

func (p *preview) discard() {
	p.cancel()
	if p.file != nil {
		p.file.Close()
		os.Remove(p.file.Name())
	}
}

// Analyze restituisce la durata esatta in secondi.
func (ps *Previews) Analyze(ctx context.Context, t Tools, id, path string, progress func(float64)) (float64, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	item := &preview{cancel: cancel}
	ps.mu.Lock()
	if ps.dir == "" {
		removeOld()
		dir, err := os.MkdirTemp("", previewDir)
		if err != nil {
			ps.mu.Unlock()
			return 0, err
		}
		ps.dir, ps.items = dir, map[string]*preview{}
	}
	if old := ps.items[id]; old != nil {
		old.discard()
	}
	ps.items[id] = item
	dir := ps.dir
	ps.mu.Unlock()

	f, err := os.CreateTemp(dir, "*.pcm")
	if err != nil {
		return 0, err
	}
	samples, peaks, err := decode(ctx, t, path, f, progress)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if err == nil && ps.items[id] != item {
		err = context.Canceled
	}
	if err != nil {
		f.Close()
		os.Remove(f.Name())
		if ps.items[id] == item {
			delete(ps.items, id)
		}
		return 0, err
	}
	item.file, item.peaks = f, peaks
	return float64(samples) / PreviewRate, nil
}

func decode(ctx context.Context, t Tools, path string, out io.Writer, progress func(float64)) (samples int64, peaks []byte, err error) {
	cmd := exec.CommandContext(ctx, t.FFmpeg, "-nostdin", "-v", "error", "-i", path, "-map", "0:a:0",
		"-ac", "1", "-ar", "16000", "-f", "s16le", "pipe:1")
	hideWindow(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return 0, nil, err
	}
	if err := cmd.Start(); err != nil {
		return 0, nil, err
	}
	in, w := bufio.NewReaderSize(stdout, 1<<20), bufio.NewWriterSize(out, 1<<20)
	buf := make([]byte, 2*peakSamples)
	last := time.Now()
	var writeErr error
	for {
		n, rerr := io.ReadFull(in, buf)
		n -= n % 2
		if n > 0 {
			max := 0
			for i := 0; i < n; i += 2 {
				v := int(int16(binary.LittleEndian.Uint16(buf[i:])))
				if v < 0 {
					v = -v
				}
				if v > max {
					max = v
				}
			}
			peaks = append(peaks, byte(min(max>>7, 255)))
			samples += int64(n / 2)
			if _, writeErr = w.Write(buf[:n]); writeErr != nil {
				cmd.Process.Kill()
				break
			}
		}
		if progress != nil && time.Since(last) > 200*time.Millisecond {
			last = time.Now()
			progress(float64(samples) / PreviewRate)
		}
		if rerr != nil {
			break
		}
	}
	err = cmd.Wait()
	if writeErr == nil {
		writeErr = w.Flush()
	}
	switch {
	case writeErr != nil:
		return 0, nil, writeErr
	case err != nil:
		return 0, nil, errors.New(i18n.T("non riesco a leggere tutto il file audio", "the audio file can't be read to the end"))
	case samples == 0:
		return 0, nil, errors.New(i18n.T("il file audio è vuoto", "the audio file is empty"))
	}
	return samples, peaks, nil
}

func (ps *Previews) Peaks(id string) []byte {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if p := ps.items[id]; p != nil {
		return p.peaks
	}
	return nil
}

// Read restituisce count campioni a partire da from.
func (ps *Previews) Read(id string, from, count int64) ([]byte, error) {
	ps.mu.Lock()
	var f *os.File
	if p := ps.items[id]; p != nil {
		f = p.file
	}
	ps.mu.Unlock()
	if f == nil || from < 0 || count <= 0 || count > 60*PreviewRate {
		return nil, os.ErrNotExist
	}
	buf := make([]byte, 2*count)
	n, err := f.ReadAt(buf, 2*from)
	if err == io.EOF {
		err = nil
	}
	return buf[:n-n%2], err
}

func (ps *Previews) Release(id string) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if p := ps.items[id]; p != nil {
		p.discard()
		delete(ps.items, id)
	}
}

func (ps *Previews) Close() {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	for _, p := range ps.items {
		p.discard()
	}
	ps.items = map[string]*preview{}
	if ps.dir != "" {
		os.Remove(ps.dir) // solo se vuota
	}
}

// removeOld elimina le copie lasciate da una chiusura anomala. Tocca solo i
// file .pcm nelle cartelle temporanee dell'app, e solo se vecchi di due giorni.
func removeOld() {
	files, _ := filepath.Glob(filepath.Join(os.TempDir(), previewDir+"*", "*.pcm"))
	for _, f := range files {
		if i, err := os.Lstat(f); err == nil && i.Mode().IsRegular() && time.Since(i.ModTime()) > 48*time.Hour {
			os.Remove(f)
			os.Remove(filepath.Dir(f))
		}
	}
}
