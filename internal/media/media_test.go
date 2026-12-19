package media

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"aud2vid/internal/settings"
)

func setup(t *testing.T, audioArgs ...string) (Tools, string, string) {
	t.Helper()
	tools, err := FindTools()
	if err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	png, audio := filepath.Join(dir, "s.png"), filepath.Join(dir, "è un'audio.mp3")
	run(t, tools.FFmpeg, "-v", "error", "-f", "lavfi", "-i", "color=c=0x12264a:s=1280x720", "-frames:v", "1", png)
	run(t, tools.FFmpeg, append(append([]string{"-v", "error"}, audioArgs...), audio)...)
	return tools, png, audio
}

func run(t *testing.T, name string, args ...string) []byte {
	t.Helper()
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out
}

func TestEncode(t *testing.T) {
	for _, strict := range []bool{false, true} {
		t.Run("cbr rigoroso "+strconv.FormatBool(strict), func(t *testing.T) {
			t.Parallel()
			tools, png, audio := setup(t, "-f", "lavfi", "-i", "sine=r=44100:d=31.3")
			info, err := tools.Probe(context.Background(), audio)
			if err != nil || math.Abs(info.Duration-31.3) > 0.2 || info.SampleRate != 44100 || info.Channels != 1 {
				t.Fatalf("probe: %+v %v", info, err)
			}
			d := settings.Default()
			d.Video.StrictCBR = strict
			out := filepath.Join(filepath.Dir(png), "v.mp4")
			last := 0.0
			if err := tools.Encode(context.Background(), png, []Track{{Path: audio}}, out, d.Video, d.Audio, func(s, _ float64) { last = s }); err != nil {
				t.Fatal(err)
			}
			if last < 30 {
				t.Errorf("avanzamento fermo a %v", last)
			}
			var r struct {
				Streams []map[string]any `json:"streams"`
			}
			json.Unmarshal(run(t, tools.FFprobe, "-v", "error", "-show_streams", "-of", "json", out), &r)
			v, a := r.Streams[0], r.Streams[1]
			for k, want := range map[string]any{"codec_name": "h264", "profile": "High", "width": 1280.0, "height": 720.0,
				"pix_fmt": "yuv420p", "r_frame_rate": "25/1", "color_space": "bt709"} {
				if v[k] != want {
					t.Errorf("video %s = %v, atteso %v", k, v[k], want)
				}
			}
			if a["codec_name"] != "aac" || a["sample_rate"] != "48000" || a["channels"] != 2.0 {
				t.Errorf("audio: %v", a)
			}
			vd, _ := strconv.ParseFloat(v["duration"].(string), 64)
			ad, _ := strconv.ParseFloat(a["duration"].(string), 64)
			if math.Abs(vd-ad) > 0.1 || math.Abs(ad-info.Duration) > 0.1 {
				t.Errorf("durate: video %v audio %v sorgente %v", vd, ad, info.Duration)
			}
			br, _ := strconv.Atoi(v["bit_rate"].(string))
			if br > 110000 || strict && br < 95000 {
				t.Errorf("bitrate video %d", br)
			}
			keys := string(run(t, tools.FFprobe, "-v", "error", "-select_streams", "v", "-skip_frame", "nokey",
				"-show_entries", "frame=pts_time", "-of", "csv=p=0", out))
			if len(keys) < 20 || keys[:8] != "0.000000" || keys[9:17] != "2.000000" {
				t.Errorf("keyframe: %q", keys)
			}
		})
	}
}

func TestCancelLeavesNothing(t *testing.T) {
	t.Parallel()
	tools, png, audio := setup(t, "-f", "lavfi", "-i", "sine=d=600")
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d := settings.Default()
	err := tools.Encode(ctx, png, []Track{{Path: audio}}, filepath.Join(dir, "v.mp4"), d.Video, d.Audio, func(_, _ float64) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("errore: %v", err)
	}
	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Fatalf("file rimasti: %v", files)
	}
}

func TestProbeRejectsNonAudio(t *testing.T) {
	t.Parallel()
	tools, png, _ := setup(t, "-f", "lavfi", "-i", "sine=d=1")
	if _, err := tools.Probe(context.Background(), png); err == nil {
		t.Fatal("un'immagine non è un audio")
	}
}
