package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// settings are the values of KDE's colours that count.
type settings struct {
	scheme     string // the name of the colour scheme
	background *[3]int
}

// read goes through KConfig files, the strongest first. What one file lacks, the next can tell; a file
// that cannot be read or understood is reported and passed over.
func read(files []string) settings {
	var s settings
	for _, file := range files {
		if s.scheme != "" && s.background != nil {
			break
		}
		if err := s.add(file); err != nil && !os.IsNotExist(err) {
			fmt.Fprintln(os.Stderr, "hale-mood:", err)
		}
	}
	return s
}

func (s *settings) add(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	var group string
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if strings.HasPrefix(line, "[") {
			group = strings.TrimSuffix(line, "[$i]")
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, _, _ = strings.Cut(key, "[") // options such as [$i]
		value = strings.TrimSpace(value)
		switch group + strings.TrimSpace(key) {
		case "[General]ColorScheme":
			if s.scheme == "" {
				s.scheme = value
			}
		case "[Colors:Window]BackgroundNormal":
			if s.background == nil {
				c, err := colour(value)
				if err != nil {
					return fmt.Errorf("%s: %w", file, err)
				}
				s.background = &c
			}
		}
	}
	return lines.Err()
}

// light tells whether it is day. The limit is the one with which KDE's portal answers "dark or light"
// to GTK programs and browsers, so everything changes together. Without any colours it is night.
func (s settings) light() bool {
	b := s.background
	return b != nil && (b[0]*11+b[1]*16+b[2]*5)/32 >= 192
}

// hale tells whether the colours are those of Hale.
func (s settings) hale() bool { return s.scheme == "HaleGece" || s.scheme == "HaleGunduz" }

// colour reads r,g,b or #rrggbb, the two ways KConfig writes a colour.
func colour(s string) ([3]int, error) {
	bad := fmt.Errorf("%q is not a colour", s)
	if hex, ok := strings.CutPrefix(s, "#"); ok && len(hex) == 6 {
		v, err := strconv.ParseUint(hex, 16, 32)
		if err != nil {
			return [3]int{}, bad
		}
		return [3]int{int(v >> 16), int(v >> 8 & 255), int(v & 255)}, nil
	}
	fields := strings.Split(s, ",")
	if len(fields) < 3 {
		return [3]int{}, bad
	}
	var c [3]int
	for i := range c {
		v, err := strconv.Atoi(strings.TrimSpace(fields[i]))
		if err != nil || v < 0 || v > 255 {
			return [3]int{}, bad
		}
		c[i] = v
	}
	return c, nil
}
