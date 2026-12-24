// Command hands moves the pointer and types in a test session of KWin, for pictures of states that
// need a person: hovering, typing a wrong password, an open menu.
//
//	hands move 400 300 click wait 500 type 'merhaba' key Return
//
// It speaks the protocol "org_kde_kwin_fake_input" directly. The pointer leaves the screen when hands
// ends, so finish with "wait" and run it in the background to keep something hovered.
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Object numbers of this client. They have to be given out without gaps; 1 is always the display.
const (
	display  = 1
	registry = 2
)

// Requests of org_kde_kwin_fake_input, by their place in the protocol.
const (
	authenticate   = 0
	button         = 2
	axis           = 3
	motionAbsolute = 9
	keyboardKey    = 10
	keysym         = 12
)

var keys = map[string]uint32{
	"Return": 0xff0d, "Escape": 0xff1b, "Tab": 0xff09, "BackSpace": 0xff08, "Up": 0xff52, "Down": 0xff54,
	"Left": 0xff51, "Right": 0xff53, "Super": 0xffeb, "Shift": 0xffe1, "Control": 0xffe3, "Alt": 0xffe9,
	"F10": 0xffc7, "Menu": 0xff67, "Print": 0xff61,
}

type client struct {
	conn   net.Conn
	last   uint32 // the last object number in use
	device uint32
}

func (c *client) object() uint32 {
	c.last++
	return c.last
}

func (c *client) send(object uint32, opcode uint16, args []byte) error {
	b := binary.NativeEndian.AppendUint32(nil, object)
	b = binary.NativeEndian.AppendUint32(b, uint32(8+len(args))<<16|uint32(opcode))
	_, err := c.conn.Write(append(b, args...))
	return err
}

func words(v ...uint32) (b []byte) {
	for _, n := range v {
		b = binary.NativeEndian.AppendUint32(b, n)
	}
	return b
}

func text(s string) []byte {
	b := binary.NativeEndian.AppendUint32(nil, uint32(len(s)+1))
	b = append(append(b, s...), 0)
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

// round waits until the compositor has handled everything sent so far. It returns the number of the
// global with the given name, if it was announced meanwhile.
func (c *client) round(want string) (found uint32, err error) {
	done := c.object()
	if err := c.send(display, 0, words(done)); err != nil {
		return 0, err
	}
	for {
		head := make([]byte, 8)
		if _, err := io.ReadFull(c.conn, head); err != nil {
			return 0, err
		}
		object := binary.NativeEndian.Uint32(head)
		size := binary.NativeEndian.Uint32(head[4:]) >> 16
		opcode := binary.NativeEndian.Uint32(head[4:]) & 0xffff
		if size < 8 {
			return 0, errors.New("broken message from the compositor")
		}
		body := make([]byte, size-8)
		if _, err := io.ReadFull(c.conn, body); err != nil {
			return 0, err
		}
		switch {
		case object == display && opcode == 0:
			return 0, fmt.Errorf("the compositor refused a request: %q", body)
		case object == registry && opcode == 0 && len(body) > 8:
			n := binary.NativeEndian.Uint32(body[4:])
			if int(n) <= len(body)-8 && n > 0 && string(body[8:8+n-1]) == want {
				found = binary.NativeEndian.Uint32(body)
			}
		case object == done:
			return found, nil
		}
	}
}

func run(args []string) error {
	path := os.Getenv("WAYLAND_DISPLAY")
	if !filepath.IsAbs(path) {
		path = filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), path)
	}
	conn, err := net.Dial("unix", path)
	if err != nil {
		return err
	}
	defer conn.Close()
	c := &client{conn: conn, last: registry}
	const wanted = "org_kde_kwin_fake_input"
	if err := c.send(display, 1, words(registry)); err != nil {
		return err
	}
	name, err := c.round(wanted)
	if err != nil {
		return err
	}
	if name == 0 {
		return errors.New("this compositor does not offer " + wanted)
	}
	c.device = c.object()
	bind := append(words(name), text(wanted)...)
	if err := c.send(registry, 0, append(bind, words(6, c.device)...)); err != nil {
		return err
	}
	if err := c.send(c.device, authenticate, append(text("hands"), text("test pictures")...)); err != nil {
		return err
	}
	for len(args) > 0 {
		used, err := c.act(args)
		if err != nil {
			return err
		}
		args = args[used:]
	}
	_, err = c.round("")
	return err
}

// act does the first command and tells how many arguments it took.
func (c *client) act(args []string) (int, error) {
	number := func(i int) (int, error) {
		if i >= len(args) {
			return 0, fmt.Errorf("%s needs %d numbers", args[0], i)
		}
		return strconv.Atoi(args[i])
	}
	press := func(opcode uint16, code uint32) error {
		if err := c.send(c.device, opcode, words(code, 1)); err != nil {
			return err
		}
		time.Sleep(30 * time.Millisecond)
		return c.send(c.device, opcode, words(code, 0))
	}
	switch args[0] {
	case "move":
		x, err := number(1)
		if err != nil {
			return 0, err
		}
		y, err := number(2)
		if err != nil {
			return 0, err
		}
		return 3, c.send(c.device, motionAbsolute, words(uint32(x*256), uint32(y*256)))
	case "click":
		return 1, press(button, 0x110)
	case "rightclick":
		return 1, press(button, 0x111)
	case "down":
		return 1, c.send(c.device, button, words(0x110, 1))
	case "up":
		return 1, c.send(c.device, button, words(0x110, 0))
	case "scroll":
		n, err := number(1)
		if err != nil {
			return 0, err
		}
		return 2, c.send(c.device, axis, words(0, uint32(int32(n*256))))
	case "wait":
		n, err := number(1)
		if err != nil {
			return 0, err
		}
		time.Sleep(time.Duration(n) * time.Millisecond)
		return 2, nil
	case "key", "hold", "release":
		if len(args) < 2 || keys[args[1]] == 0 {
			return 0, errors.New(args[0] + " needs one of the known names")
		}
		switch args[0] {
		case "hold":
			return 2, c.send(c.device, keysym, words(keys[args[1]], 1))
		case "release":
			return 2, c.send(c.device, keysym, words(keys[args[1]], 0))
		}
		return 2, press(keysym, keys[args[1]])
	case "code":
		// By its number in the kernel. KWin puts the locks back after a key that came by its name, so
		// this is the way to caps lock (58).
		n, err := number(1)
		if err != nil {
			return 0, err
		}
		return 2, press(keyboardKey, uint32(n))
	case "type":
		if len(args) < 2 {
			return 0, errors.New("type needs a text")
		}
		for _, r := range args[1] {
			if r > 0xff {
				return 0, fmt.Errorf("cannot type %q", r)
			}
			if err := press(keysym, uint32(r)); err != nil {
				return 0, err
			}
			time.Sleep(20 * time.Millisecond)
		}
		return 2, nil
	}
	return 0, fmt.Errorf("unknown command %q", args[0])
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: hands {move X Y | click | rightclick | down | up | scroll N | wait MS | {key | hold | release} NAME | code N | type TEXT}...")
		os.Exit(64)
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "hands:", err)
		os.Exit(1)
	}
}
