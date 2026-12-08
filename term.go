package main

import (
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

type Term struct {
	f     *os.File
	saved syscall.Termios
	in    chan []byte
	winch chan os.Signal
}

func ioctl(fd uintptr, req uintptr, p unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(p)); e != 0 {
		return e
	}
	return nil
}

func openTerm() (*Term, error) {
	f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	t := &Term{f: f, in: make(chan []byte, 16), winch: make(chan os.Signal, 1)}
	if err := ioctl(f.Fd(), ioctlGet, unsafe.Pointer(&t.saved)); err != nil {
		f.Close()
		return nil, err
	}
	raw := t.saved
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := ioctl(f.Fd(), ioctlSet, unsafe.Pointer(&raw)); err != nil {
		f.Close()
		return nil, err
	}
	signal.Notify(t.winch, syscall.SIGWINCH)
	t.write("\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1006h\x1b[2J")
	go func() {
		for {
			b := make([]byte, 4096)
			n, err := f.Read(b)
			if n > 0 {
				t.in <- b[:n]
			}
			if err != nil {
				close(t.in)
				return
			}
		}
	}()
	return t, nil
}

func (t *Term) close() {
	t.write("\x1b[?1006l\x1b[?1000l\x1b[?25h\x1b[?1049l")
	signal.Stop(t.winch)
	_ = ioctl(t.f.Fd(), ioctlSet, unsafe.Pointer(&t.saved))
	// the reader goroutine may be blocked in Read; the process exits right after
}

func (t *Term) size() (int, int) {
	var ws struct{ Row, Col, X, Y uint16 }
	if err := ioctl(t.f.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)); err != nil || ws.Col == 0 {
		return 80, 24
	}
	return int(ws.Col), int(ws.Row)
}

func (t *Term) write(s string) { _, _ = t.f.WriteString(s) }

// parseKey parses one key from b. n == 0 means incomplete input.
func parseKey(b []byte) (key string, n int) {
	if len(b) == 0 {
		return "", 0
	}
	c := b[0]
	if c == 0x1b {
		if len(b) == 1 {
			return "", 0
		}
		if b[1] == '[' || b[1] == 'O' {
			i := 2
			for i < len(b) && !(b[i] >= 0x40 && b[i] <= 0x7e) {
				i++
			}
			if i >= len(b) {
				return "", 0
			}
			return csi(string(b[:i+1])), i + 1
		}
		return "esc", 1
	}
	if c < 0x80 {
		switch c {
		case 0x03:
			return "ctrl-c", 1
		case 0x0d, 0x0a:
			return "enter", 1
		case 0x7f, 0x08:
			return "bs", 1
		case 0x09:
			return "tab", 1
		case 0x1f:
			return "ctrl-/", 1
		case 0x15:
			return "ctrl-u", 1
		case 0x17:
			return "ctrl-w", 1
		case 0x01:
			return "home", 1
		case 0x05:
			return "end", 1
		}
		if c >= 0x20 {
			return "char:" + string(rune(c)), 1
		}
		return "other", 1
	}
	if !utf8.FullRune(b) {
		return "", 0
	}
	r, sz := utf8.DecodeRune(b)
	return "char:" + string(r), sz
}

func csi(s string) string {
	fin := s[len(s)-1]
	if strings.HasPrefix(s, "\x1b[<") && (fin == 'M' || fin == 'm') {
		p := strings.Split(s[3:len(s)-1], ";")
		if len(p) != 3 {
			return "other"
		}
		b, _ := strconv.Atoi(p[0])
		x, _ := strconv.Atoi(p[1])
		y, _ := strconv.Atoi(p[2])
		pos := ":" + strconv.Itoa(x) + ":" + strconv.Itoa(y)
		switch {
		case b == 64:
			return "wheel-up" + pos
		case b == 65:
			return "wheel-down" + pos
		case b == 0 && fin == 'M':
			return "click" + pos
		}
		return "other"
	}
	switch s {
	case "\x1b[A", "\x1bOA":
		return "up"
	case "\x1b[B", "\x1bOB":
		return "down"
	case "\x1b[C", "\x1bOC":
		return "right"
	case "\x1b[D", "\x1bOD":
		return "left"
	case "\x1b[H", "\x1b[1~":
		return "home"
	case "\x1b[F", "\x1b[4~":
		return "end"
	case "\x1b[5~":
		return "pgup"
	case "\x1b[6~":
		return "pgdn"
	case "\x1b[3~":
		return "del"
	}
	return "other"
}
