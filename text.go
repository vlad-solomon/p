package main

import (
	"strings"
	"unicode"
)

const RST = "\x1b[0m"

type cell struct {
	st string
	ch rune
	w  int
}

func cw(r rune) int {
	if r < 0x20 || r == 0x200b || r == 0x200d || r == 0xfe0f {
		return 0
	}
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return 0
	}
	switch {
	case r >= 0x1100 && r <= 0x115f,
		r >= 0x2e80 && r <= 0xa4cf,
		r >= 0xac00 && r <= 0xd7a3,
		r >= 0xf900 && r <= 0xfaff,
		r >= 0xfe30 && r <= 0xfe6f,
		r >= 0xff00 && r <= 0xff60,
		r >= 0xffe0 && r <= 0xffe6,
		r >= 0x1f300 && r <= 0x1f64f,
		r >= 0x1f900 && r <= 0x1f9ff,
		r >= 0x20000 && r <= 0x3fffd:
		return 2
	}
	return 1
}

func cells(s string) []cell {
	rs := []rune(s)
	out := make([]cell, 0, len(rs))
	st := ""
	for i := 0; i < len(rs); {
		if rs[i] == 0x1b && i+1 < len(rs) && rs[i+1] == '[' {
			j := i + 2
			for j < len(rs) && (rs[j] >= '0' && rs[j] <= '9' || rs[j] == ';') {
				j++
			}
			if j < len(rs) && rs[j] == 'm' {
				p := string(rs[i+2 : j])
				if p == "" || p == "0" {
					st = ""
				} else {
					st += string(rs[i : j+1])
				}
				i = j + 1
				continue
			}
		}
		out = append(out, cell{st, rs[i], cw(rs[i])})
		i++
	}
	return out
}

func vlen(s string) int {
	n := 0
	for _, c := range cells(s) {
		n += c.w
	}
	return n
}

func emit(cs []cell) string {
	var b strings.Builder
	cur := ""
	for _, c := range cs {
		if c.st != cur {
			b.WriteString(RST + c.st)
			cur = c.st
		}
		b.WriteRune(c.ch)
	}
	if cur != "" {
		b.WriteString(RST)
	}
	return b.String()
}

func spaces(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}

// fit truncates (with an ellipsis) or right-pads to exactly width cells.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	cs := cells(s)
	total := 0
	for _, c := range cs {
		total += c.w
	}
	if total <= width {
		return emit(cs) + spaces(width-total)
	}
	keep := width - 1
	var out []cell
	used := 0
	for _, c := range cs {
		if used+c.w > keep {
			break
		}
		out = append(out, c)
		used += c.w
	}
	return emit(out) + "…" + spaces(width-used-1)
}

// wrap word-wraps an ANSI string; every line keeps its own colors.
func wrap(s string, width int) []string {
	if width < 1 {
		return []string{""}
	}
	cs := cells(s)
	if len(cs) == 0 {
		return []string{""}
	}
	var lines []string
	var cur []cell
	curw := 0
	for i := 0; i < len(cs); {
		c := cs[i]
		if curw+c.w > width {
			if len(cur) == 0 {
				cur = append(cur, c)
				curw = c.w
				i++
				continue
			}
			brk := -1
			for k := len(cur) - 1; k > 0; k-- {
				if cur[k].ch == ' ' {
					brk = k
					break
				}
			}
			if brk > 0 {
				lines = append(lines, emit(cur[:brk]))
				cur = append([]cell(nil), cur[brk+1:]...)
				curw = 0
				for _, x := range cur {
					curw += x.w
				}
				continue
			}
			lines = append(lines, emit(cur))
			cur = nil
			curw = 0
			if c.ch == ' ' {
				i++
			}
			continue
		}
		cur = append(cur, c)
		curw += c.w
		i++
	}
	return append(lines, emit(cur))
}
