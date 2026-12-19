package media

import (
	"context"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"aud2vid/internal/settings"
)

// TestBundled prova gli FFmpeg dei pacchetti con i parametri veri dell'app.
// AUD2VID_TOOLS è la cartella con ffmpeg e ffprobe; AUD2VID_MEDIA contiene audio
// di 6 secondi: 3 a 500 Hz e 3 a 1000 Hz.
func TestBundled(t *testing.T) {
	dir, samples := os.Getenv("AUD2VID_TOOLS"), os.Getenv("AUD2VID_MEDIA")
	if dir == "" || samples == "" {
		t.Skip("servono AUD2VID_TOOLS e AUD2VID_MEDIA")
	}
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	tools := Tools{filepath.Join(dir, "ffmpeg"+exe), filepath.Join(dir, "ffprobe"+exe)}
	ctx, tmp, d := context.Background(), t.TempDir(), settings.Default()

	img := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for x := 0; x < 640; x++ {
		for y := 0; y < 720; y++ {
			img.Set(x, y, color.RGBA{18, 38, 74, 255})
		}
	}
	bg := filepath.Join(tmp, "sfondo.ppm")
	if err := os.WriteFile(bg, PPM(img), 0o600); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(samples, "*"))
	if len(files) == 0 {
		t.Fatal("nessun campione")
	}
	var all []Track
	var ps Previews
	defer ps.Close()
	for _, f := range files {
		info, err := tools.Probe(ctx, f)
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
			continue
		}
		dur, err := ps.Analyze(ctx, tools, "x", f, nil)
		if err != nil || math.Abs(dur-6) > 0.2 {
			t.Errorf("%s: durata %v, %v", info.Name, dur, err)
			continue
		}
		exact, err := tools.ExactDuration(ctx, f)
		if err != nil || math.Abs(exact-6) > 0.2 {
			t.Errorf("%s: durata esatta %v, %v", info.Name, exact, err)
		}
		all = append(all, Track{f, 2, 4})
	}
	for _, strict := range []bool{false, true} {
		d.Video.StrictCBR = strict
		out := filepath.Join(tmp, "v.mp4")
		if err := tools.Encode(ctx, bg, all, out, d.Video, d.Audio, nil); err != nil {
			t.Fatal(err)
		}
		info, err := tools.Probe(ctx, out)
		if err != nil || info.Codec != "aac" || math.Abs(info.Duration-float64(2*len(all))) > 0.2 {
			t.Errorf("risultato: %+v %v", info, err)
		}
		for i, tr := range all {
			for off, want := range map[float64]int{0.25: 500, 1.25: 1000} {
				if got := tone(t, tools, out, float64(2*i)+off); math.Abs(float64(got-want)) > 40 {
					t.Errorf("%s +%v s: %d Hz, attesi %d", filepath.Base(tr.Path), off, got, want)
				}
			}
		}
	}
	t.Logf("%d formati provati", len(all))
}
