package sounds_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"gopkg.in/yaml.v3"
)

const (
	// Rune decodes sounds to 48 kHz stereo signed 16-bit PCM and plays at
	// most their first 10 seconds.
	sampleRate = 48_000
	frameBytes = 4
	maxBytes   = 10 * sampleRate * frameBytes

	pkgDir = "$RUNE_DATADIR/lib/$RUNE_PKG_ID/"
)

type overlay struct {
	Sounds   map[string]string `yaml:"sounds"`
	Terminal struct {
		Bell string `yaml:"bell"`
	} `yaml:"terminal"`
}

func loadOverlay(t *testing.T) overlay {
	t.Helper()
	data, err := os.ReadFile("../config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var ret overlay
	if err := yaml.Unmarshal(data, &ret); err != nil {
		t.Fatal(err)
	}
	return ret
}

// soundFiles returns the pack's audio files, relative to the repository
// root, by the sound name they must be registered under.
func soundFiles(t *testing.T) map[string]string {
	t.Helper()
	paths, err := filepath.Glob("../sounds/*/*.mp3")
	if err != nil || len(paths) == 0 {
		t.Fatalf("sound files: %v, %v", paths, err)
	}
	ret := make(map[string]string, len(paths))
	for _, path := range paths {
		rel := filepath.ToSlash(strings.TrimPrefix(path, "../"))
		pack := filepath.Base(filepath.Dir(path))
		cue := strings.TrimSuffix(filepath.Base(path), ".mp3")
		ret["uisfx-"+pack+"-"+cue] = rel
	}
	return ret
}

func TestEverySoundIsRegistered(t *testing.T) {
	registered := loadOverlay(t).Sounds
	files := soundFiles(t)
	for name, rel := range files {
		if got, want := registered[name], pkgDir+rel; got != want {
			t.Errorf("sounds.%s = %q, want %q", name, got, want)
		}
	}
	for name, value := range registered {
		if !strings.Contains(value, "/") {
			continue
		}
		if _, ok := files[name]; !ok {
			t.Errorf("sounds.%s = %q names no file in sounds/", name, value)
		}
	}
}

func TestInstallPlaysTheMinimalPack(t *testing.T) {
	cfg := loadOverlay(t)
	files := soundFiles(t)
	for _, tc := range []struct {
		setting string
		got     string
		want    string
	}{
		{setting: "sounds.error", got: cfg.Sounds["error"], want: "uisfx-minimal-error"},
		{setting: "sounds.warning", got: cfg.Sounds["warning"], want: "uisfx-minimal-warning"},
		{setting: "sounds.info", got: cfg.Sounds["info"], want: "uisfx-minimal-info"},
		{setting: "sounds.success", got: cfg.Sounds["success"], want: "uisfx-minimal-success"},
		{setting: "terminal.bell", got: cfg.Terminal.Bell, want: "uisfx-minimal-blocked"},
	} {
		t.Run(tc.setting, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("%s = %q, want %q", tc.setting, tc.got, tc.want)
			}
			if _, ok := files[tc.want]; !ok {
				t.Errorf("%s names %q, which the pack does not ship", tc.setting, tc.want)
			}
		})
	}
}

func TestSoundsDecode(t *testing.T) {
	for name, rel := range soundFiles(t) {
		t.Run(name, func(t *testing.T) {
			f, err := os.Open(filepath.Join("..", rel))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = f.Close() }()
			stream, err := mp3.DecodeWithSampleRate(sampleRate, f)
			if err != nil {
				t.Fatal(err)
			}
			pcm, err := io.ReadAll(io.LimitReader(stream, maxBytes+1))
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case len(pcm) < frameBytes:
				t.Error("decodes to no audio")
			case len(pcm) > maxBytes:
				t.Error("is longer than the 10 seconds Rune plays")
			}
		})
	}
}