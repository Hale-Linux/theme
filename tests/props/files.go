package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// files fills the documents that prepare.sh has made with something that can be shown.
func files(folder, pictures string) error {
	papers, err := filepath.Glob(filepath.Join(folder, "*.pdf"))
	if err != nil {
		return err
	}
	for _, name := range papers {
		if err := fill(name, func(size int) ([]byte, error) { return paper(size), nil }); err != nil {
			return err
		}
	}
	if err := fill(filepath.Join(folder, "Yeni daire planı.png"), func(int) ([]byte, error) { return plan() }); err != nil {
		return err
	}
	if err := archive(filepath.Join(folder, "arşiv.zip"), folder, "Kira sözleşmesi.pdf", "Eşya listesi.ods", "taşınma notları.txt"); err != nil {
		return err
	}
	for name, c := range map[string][2]color.RGBA{
		"Akşam.png": {{200, 120, 60, 255}, {30, 30, 60, 255}},
		"Bahçe.png": {{220, 230, 190, 255}, {40, 90, 50, 255}},
		"Deniz.png": {{180, 210, 230, 255}, {20, 80, 120, 255}},
		"Işık.png":  {{250, 240, 220, 255}, {160, 120, 70, 255}},
	} {
		if err := picture(filepath.Join(pictures, name), c[0], c[1]); err != nil {
			return err
		}
	}
	return nil
}

// fill gives a file a content; its size and its date stay as they are.
func fill(path string, content func(size int) ([]byte, error)) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	data, err := content(int(info.Size()))
	if err != nil {
		return err
	}
	if rest := int(info.Size()) - len(data); rest > 0 {
		data = append(data, make([]byte, rest)...)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	return os.Chtimes(path, info.ModTime(), info.ModTime())
}

// paper is a PDF of one page with a heading and grey lines, about as large as asked for.
func paper(size int) []byte {
	var page bytes.Buffer
	page.WriteString("0.25 g 72 744 230 15 re f 0.6 g\n")
	for line := range 28 {
		if line%7 != 6 { // between two paragraphs
			fmt.Fprintf(&page, "72 %d %d 7 re f\n", 700-line*22, 451-line*line*37%170)
		}
	}
	var pdf bytes.Buffer
	var starts []int
	object := func(format string, a ...any) {
		starts = append(starts, pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n"+format+"\nendobj\n", append([]any{len(starts)}, a...)...)
	}
	pdf.WriteString("%PDF-1.4\n")
	object("<</Type/Catalog/Pages 2 0 R>>")
	object("<</Type/Pages/Kids[3 0 R]/Count 1>>")
	object("<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]/Contents 4 0 R>>")
	object("<</Length %d>>stream\n%s\nendstream", page.Len(), page.String())
	if rest := size - pdf.Len() - 400; rest > 0 {
		object("<</Length %d>>stream\n%s\nendstream", rest, strings.Repeat(" ", rest))
	}
	table := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(starts)+1)
	for _, at := range starts {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", at)
	}
	fmt.Fprintf(&pdf, "trailer\n<</Size %d/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(starts)+1, table)
	return pdf.Bytes()
}

// plan is the plan of a flat: walls with gaps for the doors.
func plan() ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, 640, 460))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	walls := []image.Rectangle{
		image.Rect(40, 40, 600, 52), image.Rect(40, 408, 600, 420), image.Rect(40, 40, 52, 420), image.Rect(588, 40, 600, 420),
		image.Rect(260, 40, 268, 150), image.Rect(260, 210, 268, 420), image.Rect(268, 220, 380, 228), image.Rect(440, 220, 600, 228),
		image.Rect(40, 260, 150, 268), image.Rect(210, 260, 260, 268),
	}
	for _, w := range walls {
		draw.Draw(img, w, image.NewUniform(color.Gray{70}), image.Point{}, draw.Src)
	}
	var out bytes.Buffer
	err := png.Encode(&out, img)
	return out.Bytes(), err
}

func archive(path, folder string, names ...string) error {
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	z := zip.NewWriter(out)
	for _, name := range names {
		file := filepath.Join(folder, name)
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		info, err := os.Stat(file)
		if err != nil {
			return err
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: info.ModTime()})
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return z.Close()
}

// picture paints a sky: one colour at the top, the other at the bottom.
func picture(path string, top, bottom color.RGBA) error {
	const w, h = 320, 214
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	mix := func(a, b uint8, y int) uint8 { return uint8(int(a) + (int(b)-int(a))*y/h) }
	for y := range h {
		c := color.RGBA{mix(top.R, bottom.R, y), mix(top.G, bottom.G, y), mix(top.B, bottom.B, y), 255}
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	return png.Encode(out, img)
}
