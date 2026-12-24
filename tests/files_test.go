// Package tests checks the files of this repository that are written by hand.
package tests

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"
)

// each calls check for every file below the repository that has one of the endings.
func each(t *testing.T, endings string, check func(t *testing.T, path string, data []byte)) {
	t.Helper()
	seen := 0
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "build" {
				return filepath.SkipDir
			}
			return nil
		}
		ending := filepath.Ext(d.Name())
		if ending == "" || !strings.Contains(endings+" ", ending+" ") {
			return nil
		}
		seen++
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		t.Run(strings.TrimPrefix(path, "../"), func(t *testing.T) { check(t, path, data) })
		return nil
	})
	if err != nil || seen == 0 {
		t.Fatalf("%d files, %v", seen, err)
	}
}

func TestPackagesDescribeThemselvesInBothLanguages(t *testing.T) {
	each(t, ".json", func(t *testing.T, path string, data []byte) {
		var file struct {
			KPlugin map[string]any
		}
		if err := json.Unmarshal(data, &file); err != nil {
			t.Fatal(err)
		}
		if filepath.Base(path) != "metadata.json" || strings.Contains(path, "/gallery/") {
			return
		}
		for _, key := range []string{"Id", "Name", "Description", "Description[tr]", "Version"} {
			if s, _ := file.KPlugin[key].(string); s == "" {
				t.Errorf("no %s", key)
			}
		}
	})
}

func TestXML(t *testing.T) {
	each(t, ".rc .xbel .svg", wellFormed)
	data, err := os.ReadFile("../defaults/fontconfig/09-hale-text.conf")
	if err != nil {
		t.Fatal(err)
	}
	wellFormed(t, "09-hale-text.conf", data)
}

func wellFormed(t *testing.T, _ string, data []byte) {
	in := xml.NewDecoder(strings.NewReader(string(data)))
	in.Strict = true
	for {
		if _, err := in.Token(); errors.Is(err, io.EOF) {
			return
		} else if err != nil {
			t.Fatal(err)
		}
	}
}

// KDE writes its own first line before whatever stands in front of the first tag. A comment there makes
// a file that nobody can read any more, and Dolphin loses its places.
func TestPlacesSurviveBeingWritten(t *testing.T) {
	data, err := os.ReadFile("../defaults/skel/.local/share/user-places.xbel")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^<\?xml [^>]*\?>\n<!DOCTYPE xbel>\n<xbel `).Match(data) {
		t.Error("something stands between the document type and <xbel>")
	}
}

// KConfig silently takes the last of two equal keys and ignores what it does not understand.
func TestSettings(t *testing.T) {
	files, err := filepath.Glob("../defaults/xdg/*")
	for _, others := range []string{"../lookandfeel/*/contents/defaults", "../defaults/skel/.local/state/*"} {
		more, _ := filepath.Glob(others)
		files = append(files, more...)
	}
	if err != nil || len(files) < 20 {
		t.Fatalf("%d files, %v", len(files), err)
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		group, seen := "", map[string]bool{}
		for n, line := range strings.Split(string(data), "\n") {
			entry := line
			switch {
			case line == "" || line[0] == '#':
				continue
			case line[0] == '[':
				group = line
				if !strings.HasSuffix(line, "]") {
					t.Errorf("%s:%d: %q is not a group", path, n+1, line)
				}
			default:
				key, _, ok := strings.Cut(line, "=")
				if !ok || key == "" || strings.TrimSpace(line) != line {
					t.Errorf("%s:%d: %q is not a setting", path, n+1, line)
				}
				entry = group + key
			}
			if seen[entry] {
				t.Errorf("%s:%d: %q stands there twice", path, n+1, line)
			}
			seen[entry] = true
		}
	}
}

// Only Qt can write the layout of a window. A part that is missing in there would be put somewhere else.
func TestLayoutOfDolphin(t *testing.T) {
	file, err := os.ReadFile("../defaults/skel/.local/state/dolphinstaterc")
	if err != nil {
		t.Fatal(err)
	}
	_, value, _ := strings.Cut(string(file), "\nState=")
	layout, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil || !bytes.HasPrefix(layout, []byte{0, 0, 0, 0xff, 0, 0, 0, 0, 0xfd}) {
		t.Fatalf("this is no layout: %v", err)
	}
	for _, part := range []string{"placesDock", "foldersDock", "infoDock", "terminalDock", "mainToolBar"} {
		if name, _ := binary.Append(nil, binary.BigEndian, utf16.Encode([]rune(part))); !bytes.Contains(layout, name) {
			t.Errorf("%s is missing", part)
		}
	}
}

// Plasma's settings show these pictures; without them they show KDE's own desktop for both moods.
func TestPreviews(t *testing.T) {
	for _, mood := range []string{"gece", "gunduz"} {
		for name, want := range map[string]image.Point{
			"preview.png": {600, 337}, "splash.png": {600, 337}, "fullscreenpreview.jpg": {1920, 1080},
		} {
			path := filepath.Join("../lookandfeel", mood, "contents/previews", name)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Error(err)
				continue
			}
			is, kind, err := image.DecodeConfig(bytes.NewReader(data))
			if err != nil || (image.Point{X: is.Width, Y: is.Height}) != want || kind != map[string]string{".png": "png", ".jpg": "jpeg"}[filepath.Ext(name)] {
				t.Errorf("%s: %s of %dx%d, %v", path, kind, is.Width, is.Height, err)
			}
			if len(data) > 200_000 {
				t.Errorf("%s: %d bytes", path, len(data))
			}
		}
	}
}

func TestShellScripts(t *testing.T) {
	each(t, ".sh", func(t *testing.T, path string, _ []byte) {
		if out, err := exec.Command("bash", "-n", path).CombinedOutput(); err != nil {
			t.Errorf("%s", out)
		}
	})
}

// The start screen takes over the last picture of the login screen, so its first picture has to be its only one.
func TestSplashStandsStill(t *testing.T) {
	data, err := os.ReadFile("../lookandfeel/common/contents/splash/Splash.qml")
	if err != nil {
		t.Fatal(err)
	}
	for _, moving := range []string{"Animat", "Behavior", "Transition", "Timer", "root.stage", "QtQuick.Shapes"} {
		if bytes.Contains(data, []byte(moving)) {
			t.Errorf("it has %s", moving)
		}
	}
}

// Plasma gives Meta+A to an action of its own as soon as somebody uses activities, and then the stream does not open.
func TestPlasmaLeavesMetaAAlone(t *testing.T) {
	data, err := os.ReadFile("../defaults/skel/.config/kglobalshortcutsrc")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("[plasmashell]\nnext activity=none,Meta+A,")) {
		t.Errorf("%s", data)
	}
}
