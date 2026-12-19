package media

import (
	"context"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"aud2vid/internal/settings"
)

// tone stima la frequenza (passaggi per lo zero) in mezzo secondo di audio.
func tone(t *testing.T, tools Tools, file string, at float64) int {
	t.Helper()
	pcm := run(t, tools.FFmpeg, "-v", "error", "-i", file, "-af", "atrim=start="+strconv.FormatFloat(at, 'f', 3, 64)+":duration=0.5",
		"-ac", "1", "-ar", "16000", "-f", "s16le", "-")
	n, prev := 0, int16(0)
	for i := 0; i+1 < len(pcm); i += 2 {
		v := int16(binary.LittleEndian.Uint16(pcm[i:]))
		if prev < 0 && v >= 0 {
			n++
		}
		prev = v
	}
	return n * 2
}

func TestJoinAndTrim(t *testing.T) {
	t.Parallel()
	tools, png, _ := setup(t, "-f", "lavfi", "-i", "sine=d=1")
	dir := filepath.Dir(png)
	// Ogni file cambia nota: 0-10 s grave, 10-20 s media, 20-30 s acuta.
	make3 := func(name string, f1, f2, f3, rate, ch string) string {
		p := filepath.Join(dir, name)
		run(t, tools.FFmpeg, "-v", "error", "-f", "lavfi", "-i", "sine=d=10:r="+rate+":f="+f1, "-f", "lavfi", "-i", "sine=d=10:r="+rate+":f="+f2,
			"-f", "lavfi", "-i", "sine=d=10:r="+rate+":f="+f3, "-filter_complex", "[0][1][2]concat=n=3:v=0:a=1", "-ac", ch, p)
		return p
	}
	a := make3("a.mp3", "300", "500", "700", "44100", "2")
	b := make3("b.wav", "1000", "1300", "1600", "16000", "1")
	c := make3("c.aac", "2000", "2400", "2800", "32000", "1")
	// b: 5 s di 1300; a: 2 s di 300 + 10 di 500 + 3 di 700; c: intero
	tracks := []Track{{b, 12, 17}, {a, 8, 23}, {c, 0, 0}}
	out := filepath.Join(dir, "v.mp4")
	d := settings.Default()
	if err := tools.Encode(context.Background(), png, tracks, out, d.Video, d.Audio, nil); err != nil {
		t.Fatal(err)
	}
	info, err := tools.Probe(context.Background(), out)
	if err != nil || math.Abs(info.Duration-50) > 0.2 {
		t.Errorf("durata %v, attesa 50 (%v)", info.Duration, err)
	}
	for at, want := range map[float64]int{0.1: 1300, 4.4: 1300, 5.1: 300, 6.4: 300, 7.1: 500, 16.4: 500, 17.1: 700, 19.4: 700, 20.2: 2000, 45: 2800} {
		if got := tone(t, tools, out, at); math.Abs(float64(got-want)) > float64(want)*0.03+4 {
			t.Errorf("a %v s: %d Hz, attesi %d", at, got, want)
		}
	}
	if err := tools.Encode(context.Background(), png, []Track{{a, 9, 9}}, out, d.Video, d.Audio, nil); err == nil {
		t.Error("accettato un audio senza durata")
	}
}

func TestPreview(t *testing.T) {
	t.Parallel()
	tools, _, audio := setup(t, "-f", "lavfi", "-i", "sine=d=5:r=44100", "-af", "volume=0:enable='lt(t,2)'")
	var ps Previews
	dur, err := ps.Analyze(context.Background(), tools, "x", audio, nil)
	if err != nil || math.Abs(dur-5) > 0.1 {
		t.Fatalf("durata %v %v", dur, err)
	}
	pk := ps.Peaks("x")
	if math.Abs(float64(len(pk))-dur*50) > 1 || pk[50] > 3 || pk[200] < 10 {
		t.Errorf("picchi: n=%d silenzio=%d suono=%d", len(pk), pk[50], pk[200])
	}
	if b, err := ps.Read("x", 4*PreviewRate, 1000); err != nil || len(b) != 2000 {
		t.Errorf("lettura: %d %v", len(b), err)
	}
	if b, _ := ps.Read("x", int64(dur*PreviewRate)-100, 1000); len(b) < 198 || len(b) > 202 {
		t.Errorf("lettura in coda: %d", len(b))
	}
	dir := ps.dir
	ps.Release("x")
	if _, err := ps.Read("x", 0, 10); err == nil {
		t.Error("ancora leggibile")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ps.Analyze(ctx, tools, "y", audio, nil); err == nil {
		t.Error("analisi annullata senza errore")
	}
	ps.Close()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("cartella temporanea rimasta")
	}
}
