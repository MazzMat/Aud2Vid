// Package media pilota ffmpeg e ffprobe.
package media

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"aud2vid/internal/i18n"
	"aud2vid/internal/settings"
)

type Tools struct{ FFmpeg, FFprobe string }

// FindTools cerca prima le copie incluse nell'app, poi quelle installate.
func FindTools() (Tools, error) {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		d := filepath.Dir(exe)
		dirs = append(dirs, d, filepath.Join(d, "ffmpeg"), filepath.Join(d, "..", "Resources"))
	}
	// Le app avviate dal Finder non ereditano il PATH del terminale.
	extra := []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin"}
	find := func(name string) string {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		for _, d := range dirs {
			if p := filepath.Join(d, name); isFile(p) {
				return p
			}
		}
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
		for _, d := range extra {
			if p := filepath.Join(d, name); isFile(p) {
				return p
			}
		}
		return ""
	}
	t := Tools{find("ffmpeg"), find("ffprobe")}
	if t.FFmpeg == "" || t.FFprobe == "" {
		return t, errors.New(i18n.T("FFmpeg non trovato: deve stare nella cartella dell'app", "FFmpeg not found: it must be in the app folder"))
	}
	return t, nil
}

func isFile(p string) bool {
	i, err := os.Stat(p)
	return err == nil && i.Mode().IsRegular()
}

type AudioInfo struct {
	Path       string  `json:"path"`
	Name       string  `json:"name"`
	Duration   float64 `json:"duration"` // 0 se sconosciuta
	Codec      string  `json:"codec"`
	SampleRate int     `json:"sampleRate"`
	Channels   int     `json:"channels"`
}

func (t Tools) Probe(ctx context.Context, path string) (AudioInfo, error) {
	info := AudioInfo{Path: path, Name: filepath.Base(path)}
	cmd := exec.CommandContext(ctx, t.FFprobe, "-v", "error", "-select_streams", "a:0",
		"-show_entries", "stream=codec_name,sample_rate,channels:format=duration", "-of", "json", "-i", path)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return info, errors.New(i18n.T("il file non si può leggere: forse è danneggiato o non è un audio", "the file can't be read: it may be damaged or not an audio file"))
	}
	var r struct {
		Streams []struct {
			Codec      string `json:"codec_name"`
			SampleRate string `json:"sample_rate"`
			Channels   int    `json:"channels"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return info, err
	}
	if len(r.Streams) == 0 {
		return info, errors.New(i18n.T("il file non contiene audio", "the file contains no audio"))
	}
	info.Codec, info.Channels = r.Streams[0].Codec, r.Streams[0].Channels
	info.SampleRate, _ = strconv.Atoi(r.Streams[0].SampleRate)
	info.Duration, _ = strconv.ParseFloat(r.Format.Duration, 64)
	return info, nil
}

// ExactDuration scorre tutto il file senza decodificarlo: la durata dichiarata
// può essere solo una stima (per esempio in alcuni MP3) o mancare.
func (t Tools) ExactDuration(ctx context.Context, path string) (float64, error) {
	cmd := exec.CommandContext(ctx, t.FFmpeg, "-nostdin", "-v", "error", "-progress", "pipe:1", "-nostats",
		"-i", path, "-map", "0:a:0", "-c", "copy", "-f", "null", "-")
	hideWindow(cmd)
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	if err != nil {
		return 0, errors.New(i18n.T("non riesco a leggere tutto il file audio", "the audio file can't be read to the end"))
	}
	last := 0.0
	for _, line := range strings.Split(string(out), "\n") {
		if s, ok := outTime(strings.TrimSpace(line)); ok {
			last = s
		}
	}
	if last <= 0 {
		return 0, errors.New(i18n.T("il file audio è vuoto", "the audio file is empty"))
	}
	return last, nil
}

// outTime legge i secondi da una riga di -progress.
func outTime(line string) (float64, bool) {
	val, ok := strings.CutPrefix(line, "out_time_us=")
	if !ok {
		return 0, false
	}
	us, err := strconv.ParseInt(val, 10, 64)
	return float64(us) / 1e6, err == nil && us >= 0
}

// Track è un audio con i suoi tagli, in secondi. End zero significa fino alla fine.
type Track struct {
	Path  string  `json:"path"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// Args costruisce il comando. Serve -t con la durata esatta: con -shortest il
// video supererebbe l'audio di qualche secondo.
func Args(png string, tracks []Track, out string, duration float64, v settings.Video, a settings.Audio) []string {
	rate := fmt.Sprintf("%dk", v.BitrateK)
	fps, gop := strconv.Itoa(v.FPS), strconv.Itoa(v.FPS*v.KeyframeSec)
	// L'immagine si converte una volta sola e poi si ripete. BT.709 esplicito
	// perché altrimenti i lettori mostrerebbero colori leggermente diversi.
	filter := fmt.Sprintf("[0:v]scale=%d:%d:out_color_matrix=bt709:out_range=tv,format=yuv420p,"+
		"loop=loop=-1:size=1:start=0,setpts=N/(%s*TB)[v]", v.Width, v.Height, fps)
	layout := "stereo"
	if a.Channels == 1 {
		layout = "mono"
	}
	// I tempi si contano in campioni decodificati, come nella copia di ascolto.
	sec := func(x float64) string { return strconv.FormatFloat(x, 'f', 6, 64) }
	labels := ""
	for i, tr := range tracks {
		trim := "atrim=start=" + sec(tr.Start)
		if tr.End > 0 {
			trim += ":end=" + sec(tr.End)
		}
		filter += fmt.Sprintf(";[%d:a:0]asetpts=N/SR/TB,%s,asetpts=PTS-STARTPTS,aresample=%d,aformat=sample_fmts=fltp:channel_layouts=%s[a%d]",
			i+1, trim, a.SampleRate, layout, i)
		labels += fmt.Sprintf("[a%d]", i)
	}
	filter += fmt.Sprintf(";%sconcat=n=%d:v=0:a=1[a]", labels, len(tracks))
	args := []string{"-hide_banner", "-nostdin", "-v", "error", "-progress", "pipe:1", "-nostats", "-y",
		"-framerate", fps, "-i", png}
	for _, tr := range tracks {
		args = append(args, "-i", tr.Path)
	}
	args = append(args,
		"-filter_complex", filter, "-map", "[v]", "-map", "[a]", "-map_metadata", "-1", "-map_chapters", "-1", "-r", fps,
		"-c:v", "libx264", "-preset", "medium", "-tune", "stillimage", "-profile:v", v.Profile,
		"-b:v", rate, "-minrate", rate, "-maxrate", rate, "-bufsize", fmt.Sprintf("%dk", 2*v.BitrateK),
		"-g", gop, "-keyint_min", gop, "-sc_threshold", "0",
		"-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv")
	if v.StrictCBR {
		args = append(args, "-x264-params", "nal-hrd=cbr")
	}
	return append(args,
		"-c:a", "aac", "-b:a", fmt.Sprintf("%dk", a.BitrateK), "-ar", strconv.Itoa(a.SampleRate), "-ac", strconv.Itoa(a.Channels),
		"-t", strconv.FormatFloat(duration, 'f', 6, 64), "-movflags", "+faststart", "-f", "mp4", out)
}

// Encode scrive in un file provvisorio e lo rinomina solo a conversione
// riuscita: un annullamento non lascia video incompleti.
func (t Tools) Encode(ctx context.Context, png string, tracks []Track, out string, v settings.Video, a settings.Audio, progress func(seconds, total float64)) error {
	total := 0.0
	for _, tr := range tracks {
		end := tr.End
		if end <= 0 {
			var err error
			if end, err = t.ExactDuration(ctx, tr.Path); err != nil {
				return err
			}
		}
		if tr.Start < 0 || end <= tr.Start {
			return fmt.Errorf("%s: %s", filepath.Base(tr.Path), i18n.T("con questi tagli non resta audio", "these cuts leave no audio"))
		}
		total += end - tr.Start
	}
	if total == 0 {
		return errors.New(i18n.T("manca la registrazione", "there is no recording"))
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), ".aud2vid-*.mp4")
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("non posso scrivere nella cartella di destinazione", "can't write to the destination folder"), err)
	}
	part := tmp.Name()
	tmp.Close()
	defer os.Remove(part) // dopo la rinomina non trova nulla

	cmd := exec.CommandContext(ctx, t.FFmpeg, Args(png, tracks, part, total, v, a)...)
	hideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		if s, ok := outTime(sc.Text()); ok && progress != nil {
			progress(s, total)
		}
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if len(msg) > 600 {
			msg = msg[len(msg)-600:]
		}
		return fmt.Errorf("%s: %s", i18n.T("conversione non riuscita", "conversion failed"), msg)
	}
	if err := os.Chmod(part, 0o644); err != nil {
		return err
	}
	return os.Rename(part, out)
}
