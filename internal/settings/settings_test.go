package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRoundTripAndAssets(t *testing.T) {
	st := Store{Dir: t.TempDir()}
	if !reflect.DeepEqual(st.Load(), Default()) {
		t.Fatal("senza file servono i valori predefiniti")
	}
	src := filepath.Join(t.TempDir(), "logo.PNG")
	os.WriteFile(src, []byte("x"), 0o644)
	name, err := st.ImportImage(src)
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(src)
	s := Default()
	s.Background.Logo, s.Background.Title = name, "Seduta è aperta"
	s.Templates = []Template{{Name: "Comune", Video: s.Video, Audio: s.Audio, Background: Background{UseText: true, Logo: name, Color: "#000000", TextColor: "#ffffff"}}}
	if err := st.Save(s); err != nil {
		t.Fatal(err)
	}
	if got := st.Load(); !reflect.DeepEqual(got, s) {
		t.Fatalf("diverso: %+v", got)
	}
	os.Remove(st.AssetPath(name))
	if got := st.Load(); got.Background.Logo != "" || got.Templates[0].Background.Logo != "" {
		t.Fatal("un logo mancante va ignorato")
	}
	os.WriteFile(st.file(), []byte("{rotto"), 0o644)
	if !reflect.DeepEqual(st.Load(), Default()) {
		t.Fatal("file danneggiato: servono i valori predefiniti")
	}
}

func TestInvalidInput(t *testing.T) {
	st := Store{Dir: t.TempDir()}
	for _, n := range []string{"../a.png", "..", "", `..\a.png`, "/etc/passwd"} {
		if filepath.Base(st.AssetPath(n)) != "non-valido" {
			t.Errorf("accettato %q", n)
		}
	}
	if _, err := st.ImportImage("a.txt"); err == nil {
		t.Error("accettato un .txt")
	}
	s := Settings{Video: Video{Width: 1281, Height: 720, Profile: "x"}}
	s.Normalize()
	if s.Video != Default().Video || s.Audio != Default().Audio {
		t.Errorf("non corretto: %+v", s)
	}
}
