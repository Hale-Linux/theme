// Command halegen writes the parts of the theme that follow from tokens.json: colour schemes, the
// Plasma style, the colours of the text editor and the terminal, the values for QML files.
//
//	halegen -root build/root -kdeglobals build/kdeglobals.colors
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Hale-Linux/theme/tools/gtk"
	"github.com/Hale-Linux/theme/tools/ink"
	"github.com/Hale-Linux/theme/tools/qml"
	"github.com/Hale-Linux/theme/tools/scheme"
	"github.com/Hale-Linux/theme/tools/style"
	"github.com/Hale-Linux/theme/tools/tokens"
	"github.com/Hale-Linux/theme/tools/windows"
)

func main() {
	root := flag.String("root", "build/root", "directory that stands for /")
	globals := flag.String("kdeglobals", "", "also write the colours of the night scheme there, without its name")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "halegen: unexpected argument", flag.Arg(0))
		os.Exit(64)
	}
	if err := run(*root, *globals); err != nil {
		fmt.Fprintln(os.Stderr, "halegen:", err)
		os.Exit(1)
	}
}

func run(root, globals string) error {
	t, err := tokens.Load()
	if err != nil {
		return err
	}
	files := map[string][]byte{}
	schemes := scheme.Both(t)
	for _, s := range schemes {
		files["share/color-schemes/"+s.ID+".colors"] = s.File()
	}
	for name, data := range style.Files(schemes[0]) {
		files["share/plasma/desktoptheme/hale/"+name] = data
	}
	for _, i := range ink.Both(t) {
		if files["share/org.kde.syntax-highlighting/themes/hale-"+i.Mood+".theme"], err = i.Editor(); err != nil {
			return err
		}
		files["share/hale/alacritty/"+i.Mood+".toml"] = i.Terminal()
	}
	files["share/hale/gtk-4.0/gtk.css"] = gtk.CSS(t)
	js, err := qml.Tokens(tokens.Raw())
	if err != nil {
		return err
	}
	for _, dir := range []string{
		"shells/org.halelinux.desktop/contents/hale",
		"look-and-feel/org.halelinux.gece.desktop/contents/splash",
		"look-and-feel/org.halelinux.gunduz.desktop/contents/splash",
	} {
		files["share/plasma/"+dir+"/tokens.js"] = js
	}
	for name, data := range files {
		if err := write(filepath.Join(root, "usr", filepath.FromSlash(name)), data); err != nil {
			return err
		}
	}
	if globals != "" {
		if err := write(globals, schemes[0].Colors()); err != nil {
			return err
		}
	}
	// These belong to files that are partly written by hand, or to none.
	for _, p := range windows.Programs {
		path := filepath.Join(root, filepath.FromSlash(p.File))
		before, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := write(path, append(before, p.Sizes()...)); err != nil {
			return err
		}
	}
	return nil
}

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
