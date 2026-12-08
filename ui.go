package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	GREY       = "\x1b[90m"
	BG         = "\x1b[48;2;38;38;38m"
	REV        = "\x1b[7m"
	convH      = 7
	convRows   = convH - 2
	minSplitW  = 100
	debounce   = 60 * time.Millisecond
	escTimeout = 30 * time.Millisecond
)

func box(lines []string, w, h int, title, color string) []string {
	iw := w - 2
	t := ""
	if title != "" {
		t = " " + title + " "
	}
	out := []string{color + "╭─" + RST + AMB + t + RST + color + strings.Repeat("─", max(0, iw-1-vlen(t))) + "╮" + RST}
	for i := 0; i < h-2; i++ {
		row := ""
		if i < len(lines) {
			row = lines[i]
		}
		out = append(out, color+"│"+RST+fit(row, iw)+color+"│"+RST)
	}
	return append(out, color+"╰"+strings.Repeat("─", iw)+"╯"+RST)
}

type UI struct {
	items      []*Item
	filtered   []scored
	query      []rune
	cur        int
	sel, top   int
	showRight  bool
	focusConv  bool
	csel, ctop int
	infoCache  map[string][]string
	sessCache  map[string][]Session
	infoScroll int
	pending    string
	prev       []string
	gw, gh     int
	maxBr      int
}

func newUI(items []*Item) *UI {
	u := &UI{items: items, showRight: true, infoCache: map[string][]string{}, sessCache: map[string][]Session{}, maxBr: 4}
	for _, it := range items {
		u.maxBr = max(u.maxBr, len([]rune(it.Branch)))
	}
	u.filtered = filterItems(items, "")
	u.onSelect() // load details for the first project right away
	return u
}

func (u *UI) current() *Item {
	if u.sel < len(u.filtered) {
		return u.filtered[u.sel].it
	}
	return nil
}

func (u *UI) sess() []Session {
	if it := u.current(); it != nil {
		return u.sessCache[it.Path]
	}
	return nil
}

func (u *UI) refilter() {
	u.filtered = filterItems(u.items, string(u.query))
	u.sel, u.top = 0, 0
	u.onSelect()
}

func (u *UI) onSelect() {
	u.infoScroll, u.csel, u.ctop, u.focusConv = 0, 0, 0, false
	if it := u.current(); it != nil {
		_, a := u.infoCache[it.Path]
		_, b := u.sessCache[it.Path]
		if !a || !b {
			u.pending = it.Path
		}
	}
}

func (u *UI) loadPending() {
	p := u.pending
	u.pending = ""
	if p == "" {
		return
	}
	if _, ok := u.sessCache[p]; !ok {
		u.sessCache[p] = listSessions(p)
	}
	if _, ok := u.infoCache[p]; !ok {
		u.infoCache[p] = buildInfo(p)
	}
}

func (u *UI) layout(w int) (split bool, lw, rw int) {
	split = u.showRight && w >= minSplitW
	lw = w
	if split {
		lw = w / 2
	}
	return split, lw, w - lw
}

func thumbRange(inner, total, top int) (int, int, bool) {
	if total <= inner {
		return 0, 0, false
	}
	size := max(1, inner*inner/total)
	start := (inner - size) * top / max(1, total-inner)
	return start, start + size, true
}

func (u *UI) renderList(lw, h int) []string {
	iw := lw - 2
	inner := h - 5
	n := len(u.filtered)
	if u.sel < u.top {
		u.top = u.sel
	}
	if u.sel >= u.top+inner {
		u.top = u.sel - inner + 1
	}
	u.top = max(0, min(u.top, max(0, n-inner)))
	tw := 4 + 1 + 2 + min(u.maxBr, 18)
	bar := 0
	if n > inner {
		bar = 1
	}
	namew := max(8, iw-5-tw-1-bar)
	t0, t1, hasT := thumbRange(inner, n, u.top)
	rows := make([]string, 0, inner)
	for r := 0; r < inner; r++ {
		idx := u.top + r
		if idx >= n {
			rows = append(rows, "")
			continue
		}
		s := u.filtered[idx]
		it := s.it
		selected := idx == u.sel
		pset := map[int]bool{}
		for _, p := range s.pos {
			pset[p] = true
		}
		off := len([]rune(it.Prefix))
		var nb strings.Builder
		for k, ch := range []rune(it.Rel) {
			switch {
			case k < off:
				nb.WriteString(DIM + string(ch) + RST)
			case pset[k]:
				nb.WriteString(GRN + BOLD + string(ch) + RST)
			case selected:
				nb.WriteString("\x1b[97m" + string(ch) + RST)
			default:
				nb.WriteRune(ch)
			}
		}
		br := ""
		if it.Branch != "" {
			br = CY + iBranch + " " + it.Branch + RST
		}
		tail := fit(DIM+fmt.Sprintf("%4s", it.Ago)+RST+" "+br, tw)
		ptr := " "
		if selected {
			ptr = AMB + "▌" + RST
		}
		row := fit(ptr+" "+AMB+it.Icon+RST+" "+fit(nb.String(), namew)+" "+tail, iw-bar)
		if selected {
			row = BG + strings.ReplaceAll(row, RST, RST+BG) + RST
		}
		if hasT {
			if r >= t0 && r < t1 {
				row += GREY + "▐" + RST
			} else {
				row += " "
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func (u *UI) renderSearch(lw int) []string {
	iw := lw - 2
	before := string(u.query[:u.cur])
	after := string(u.query[u.cur:])
	cursor := " "
	rest := ""
	if after != "" {
		ar := []rune(after)
		cursor, rest = string(ar[0]), string(ar[1:])
	}
	if !u.focusConv {
		cursor = REV + cursor + RST
	}
	count := fmt.Sprintf("%d/%d", len(u.filtered), len(u.items))
	row := fit(" "+AMB+""+RST+"  "+before+cursor+rest, iw-len(count)-1) + DIM + count + RST + " "
	return box([]string{row}, lw, 3, "", GREY)
}

func (u *UI) renderInfo(rw, h int) []string {
	it := u.current()
	if it == nil {
		return box([]string{DIM + " no match" + RST}, rw, h, "Info", GREY)
	}
	lines, ok := u.infoCache[it.Path]
	if !ok {
		return box([]string{DIM + " …" + RST}, rw, h, "Info", GREY)
	}
	iw, ih := rw-2, h-2
	var wr []string
	for _, l := range lines {
		wr = append(wr, wrap(l, iw-3)...)
	}
	maxs := max(0, len(wr)-ih)
	u.infoScroll = max(0, min(u.infoScroll, maxs))
	end := min(len(wr), u.infoScroll+ih)
	t0, t1, hasT := thumbRange(ih, len(wr), u.infoScroll)
	var rows []string
	for r, l := range wr[u.infoScroll:end] {
		row := fit(" "+l, iw-1)
		if hasT && r >= t0 && r < t1 {
			row += GREY + "▐" + RST
		} else {
			row += " "
		}
		rows = append(rows, row)
	}
	return box(rows, rw, h, "Info", GREY)
}

func (u *UI) renderConv(rw int) []string {
	iw := rw - 2
	color := GREY
	if u.focusConv {
		color = AMB
	}
	it := u.current()
	var ss []Session
	loaded := false
	if it != nil {
		ss, loaded = u.sessCache[it.Path]
	}
	if !loaded {
		return box([]string{DIM + " …" + RST}, rw, convH, "Claude", color)
	}
	if len(ss) == 0 {
		return box([]string{DIM + " no conversations yet" + RST}, rw, convH, "Claude", color)
	}
	n := len(ss)
	nw := len(strconv.Itoa(n))
	if u.csel < u.ctop {
		u.ctop = u.csel
	}
	if u.csel >= u.ctop+convRows {
		u.ctop = u.csel - convRows + 1
	}
	var rows []string
	for r := 0; r < convRows; r++ {
		idx := u.ctop + r
		if idx >= n {
			rows = append(rows, "")
			continue
		}
		selected := u.focusConv && idx == u.csel
		ptr := " "
		if selected {
			ptr = AMB + "▌" + RST
		}
		num := DIM + fmt.Sprintf("%*s", nw+1, strconv.Itoa(idx+1)+".") + RST
		row := fit(ptr+" "+num+" "+fit(ss[idx].Title, iw-10-nw)+DIM+fmt.Sprintf("%4s", ss[idx].Ago)+RST+" ", iw)
		if selected {
			row = BG + strings.ReplaceAll(row, RST, RST+BG) + RST
		}
		rows = append(rows, row)
	}
	return box(rows, rw, convH, "Claude", color)
}

func (u *UI) frame(w, h int) []string {
	split, lw, rw := u.layout(w)
	left := append(u.renderSearch(lw), box(u.renderList(lw, h), lw, h-3, "Projects", GREY)...)
	if !split {
		out := make([]string, len(left))
		for i, l := range left {
			out[i] = fit(l, lw)
		}
		return out
	}
	var right []string
	right = append(right, u.renderConv(rw)...)
	if ih := h - convH; ih >= 4 {
		right = append(right, u.renderInfo(rw, ih)...)
	}
	out := make([]string, h)
	for i := range out {
		l, r := "", ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out[i] = fit(l, lw) + fit(r, rw)
	}
	return out
}

func (u *UI) draw(t *Term) {
	w, h := t.size()
	if h < 8 || w < 30 {
		t.write("\x1b[2J\x1b[Htoo small")
		u.prev = nil
		return
	}
	if w != u.gw || h != u.gh {
		u.gw, u.gh = w, h
		u.prev = nil
		t.write("\x1b[2J")
	}
	lines := u.frame(w, h)
	var b strings.Builder
	for i, l := range lines {
		if i >= len(u.prev) || u.prev[i] != l {
			fmt.Fprintf(&b, "\x1b[%d;1H%s", i+1, l)
		}
	}
	u.prev = lines
	if b.Len() > 0 {
		t.write(b.String() + RST)
	}
}

func (u *UI) move(d int) {
	if n := len(u.filtered); n > 0 {
		u.sel = ((u.sel+d)%n + n) % n
		u.onSelect()
	}
}

// run returns the chosen project path, or "" if aborted.
func (u *UI) run(t *Term) string {
	var buf []byte
	var escT <-chan time.Time
	for {
		u.draw(t)
		var dt <-chan time.Time
		if u.pending != "" {
			dt = time.After(debounce)
		}
		select {
		case b, ok := <-t.in:
			if !ok {
				return ""
			}
			buf = append(buf, b...)
		case <-dt:
			u.loadPending()
			continue
		case <-t.winch:
			continue
		case <-escT:
			escT = nil
			if len(buf) > 0 && buf[0] == 0x1b {
				buf = buf[1:]
				if done, res := u.handle("esc"); done {
					return res
				}
			}
			continue
		}
		escT = nil
		for len(buf) > 0 {
			k, n := parseKey(buf)
			if n == 0 {
				if len(buf) == 1 && buf[0] == 0x1b {
					escT = time.After(escTimeout)
				}
				break
			}
			buf = buf[n:]
			if done, res := u.handle(k); done {
				return res
			}
		}
	}
}

func (u *UI) handle(k string) (bool, string) {
	ss := u.sess()
	switch {
	case k == "ctrl-c":
		return true, ""
	case k == "ctrl-/":
		u.showRight = !u.showRight
		u.focusConv = false
		u.prev = nil
		return false, ""
	case strings.HasPrefix(k, "wheel-"):
		u.wheel(k)
		return false, ""
	case strings.HasPrefix(k, "click:"):
		u.click(k)
		return false, ""
	}
	if u.focusConv {
		switch {
		case k == "up" && len(ss) > 0:
			u.csel = (u.csel - 1 + len(ss)) % len(ss)
		case k == "down" && len(ss) > 0:
			u.csel = (u.csel + 1) % len(ss)
		case k == "enter":
			if it := u.current(); it != nil {
				if u.csel < len(ss) {
					// second line: session id for the shell wrapper to resume
					return true, it.Path + "\n" + ss[u.csel].ID
				}
				return true, it.Path
			}
		case k == "left" || k == "esc":
			u.focusConv = false
		case strings.HasPrefix(k, "char:") || k == "bs":
			u.focusConv = false
			return u.handle(k)
		}
		return false, ""
	}
	switch {
	case k == "enter":
		if it := u.current(); it != nil {
			return true, it.Path
		}
	case k == "up":
		u.move(-1)
	case k == "down":
		u.move(1)
	case k == "pgup":
		if len(u.filtered) > 0 {
			u.sel = max(0, u.sel-10)
			u.onSelect()
		}
	case k == "pgdn":
		if n := len(u.filtered); n > 0 {
			u.sel = min(n-1, u.sel+10)
			u.onSelect()
		}
	case k == "left":
		u.cur = max(0, u.cur-1)
	case k == "right":
		if u.cur < len(u.query) {
			u.cur++
		} else if len(ss) > 0 && u.showRight && u.gw >= minSplitW {
			u.focusConv = true
		}
	case k == "home":
		u.cur = 0
	case k == "end":
		u.cur = len(u.query)
	case k == "esc":
		if len(u.query) > 0 {
			u.query, u.cur = nil, 0
			u.refilter()
		}
	case k == "ctrl-u":
		u.query, u.cur = append([]rune(nil), u.query[u.cur:]...), 0
		u.refilter()
	case k == "ctrl-w":
		head := []rune(strings.TrimRightFunc(string(u.query[:u.cur]), unicode.IsSpace))
		for len(head) > 0 && head[len(head)-1] != ' ' {
			head = head[:len(head)-1]
		}
		u.query = append(append([]rune(nil), head...), u.query[u.cur:]...)
		u.cur = len(head)
		u.refilter()
	case k == "bs":
		if u.cur > 0 {
			u.query = append(u.query[:u.cur-1:u.cur-1], u.query[u.cur:]...)
			u.cur--
			u.refilter()
		}
	case k == "del":
		if u.cur < len(u.query) {
			u.query = append(u.query[:u.cur:u.cur], u.query[u.cur+1:]...)
			u.refilter()
		}
	case strings.HasPrefix(k, "char:"):
		ch := []rune(k[5:])
		u.query = append(append(append([]rune(nil), u.query[:u.cur]...), ch...), u.query[u.cur:]...)
		u.cur += len(ch)
		u.refilter()
	}
	return false, ""
}

// wheel scrolls whichever box the pointer is over.
func (u *UI) wheel(k string) {
	p := strings.Split(k, ":")
	if len(p) != 3 {
		return
	}
	d := 1
	if p[0] == "wheel-up" {
		d = -1
	}
	x, _ := strconv.Atoi(p[1])
	y, _ := strconv.Atoi(p[2])
	split, lw, _ := u.layout(u.gw)
	switch {
	case !split || x <= lw:
		if n := len(u.filtered); n > 0 {
			if s := max(0, min(n-1, u.sel+d)); s != u.sel {
				u.sel = s
				u.onSelect()
			}
		}
	case y <= convH:
		if ss := u.sess(); len(ss) > 0 {
			if !u.focusConv {
				u.focusConv = true // first tick just focuses, keeping the current row
				return
			}
			u.csel = max(0, min(len(ss)-1, u.csel+d))
		}
	default:
		u.infoScroll = max(0, u.infoScroll+3*d)
	}
}

func (u *UI) click(k string) {
	p := strings.Split(k, ":")
	x, _ := strconv.Atoi(p[1])
	y, _ := strconv.Atoi(p[2])
	split, lw, _ := u.layout(u.gw)
	switch {
	case x <= lw:
		r := y - 1 - 4
		idx := u.top + r
		if r >= 0 && r < u.gh-5 && idx < len(u.filtered) && idx != u.sel {
			u.sel = idx
			u.onSelect()
		}
	case split && y >= 2 && y <= 1+convRows:
		idx := u.ctop + (y - 2)
		if idx < len(u.sess()) {
			u.focusConv, u.csel = true, idx
		}
	}
}
