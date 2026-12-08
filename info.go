package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	AMB  = "\x1b[38;2;245;195;68m"
	CY   = "\x1b[36m"
	WB   = "\x1b[1;97m"
	BOLD = "\x1b[1m"
	DIM  = "\x1b[2m"
	GRN  = "\x1b[32m"
	YEL  = "\x1b[33m"
	RED  = "\x1b[31m"
	MAG  = "\x1b[35m"

	iGH, iLink, iHeart, iBook, iTerm = "", "", "", "", ""
)

var statIcon = map[string][2]string{
	"M": {"", YEL}, "A": {"", GRN}, "D": {"", RED},
	"R": {"", MAG}, "?": {"", DIM}, "U": {"", RED},
}

var skipDirs = map[string]bool{"node_modules": true, ".git": true, ".next": true, ".nuxt": true, ".turbo": true,
	".cache": true, "dist": true, "build": true, "target": true, "out": true, "coverage": true, "venv": true,
	".venv": true, "__pycache__": true, ".pytest_cache": true, ".mypy_cache": true, ".DS_Store": true,
	".idea": true, ".gradle": true, "Pods": true, ".terraform": true, ".svelte-kit": true, ".output": true}

func git(path string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	a := append([]string{"-C", path, "--no-optional-locks"}, args...)
	out, err := exec.CommandContext(ctx, "git", a...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func section(icon, title string) []string {
	return []string{"", AMB + icon + " " + BOLD + title + RST}
}

var remoteRe = regexp.MustCompile(`(?s)\[remote "origin"\][^\[]*?url\s*=\s*(\S+)`)
var sshRe = regexp.MustCompile(`^git@([^:]+):`)

func remoteURL(path string) string {
	gd := gitDir(path)
	if gd == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(commonDir(gd), "config"))
	if err != nil {
		return ""
	}
	m := remoteRe.FindStringSubmatch(string(b))
	if m == nil {
		return ""
	}
	u := sshRe.ReplaceAllString(m[1], "https://$1/")
	u = strings.Replace(u, "ssh://git@", "https://", 1)
	return strings.TrimSuffix(u, ".git")
}

func statusLines(path string) []string {
	out := git(path, "status", "--porcelain=v2", "--branch")
	if out == "" {
		return nil
	}
	var branch, up string
	var ahead, behind int
	counts := map[string]int{}
	type fl struct{ k, name string }
	var files []fl
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "# branch.head "):
			branch = line[14:]
		case strings.HasPrefix(line, "# branch.upstream "):
			up = line[18:]
		case strings.HasPrefix(line, "# branch.ab "):
			fmt.Sscanf(line[12:], "+%d -%d", &ahead, &behind)
		case strings.HasPrefix(line, "1 "), strings.HasPrefix(line, "2 "):
			n := 9
			if line[0] == '2' {
				n = 10
			}
			f := strings.SplitN(line, " ", n)
			xy := f[1]
			name := strings.SplitN(f[len(f)-1], "\t", 2)[0]
			k := "M"
			switch {
			case line[0] == '2':
				k = "R"
			case strings.Contains(xy, "A"):
				k = "A"
			case strings.Contains(xy, "D"):
				k = "D"
			}
			counts[k]++
			files = append(files, fl{k, name})
		case strings.HasPrefix(line, "u "):
			f := strings.SplitN(line, " ", 11)
			counts["U"]++
			files = append(files, fl{"U", f[len(f)-1]})
		case strings.HasPrefix(line, "? "):
			counts["?"]++
			files = append(files, fl{"?", line[2:]})
		}
	}
	lines := section(iHeart, "Status")
	head := BOLD + CY + iBranch + " " + branch + RST
	if up != "" {
		head += " " + DIM + "→ " + up + RST
		if ahead > 0 || behind > 0 {
			s := ""
			if ahead > 0 {
				s += fmt.Sprintf("↑%d ", ahead)
			}
			if behind > 0 {
				s += fmt.Sprintf("↓%d", behind)
			}
			head += "  " + AMB + s + RST
		} else {
			head += "  " + GRN + "✓ up to date" + RST
		}
	}
	lines = append(lines, head)
	if len(files) == 0 {
		return append(lines, GRN+"✓ working tree clean"+RST)
	}
	var summ []string
	for _, k := range strings.Split("MADRU?", "") {
		if c, ok := counts[k]; ok {
			summ = append(summ, fmt.Sprintf("%s%s %d%s", statIcon[k][1], statIcon[k][0], c, RST))
		}
	}
	lines = append(lines, strings.Join(summ, "  "))
	for i, f := range files {
		if i >= 8 {
			lines = append(lines, fmt.Sprintf("%s  … +%d more%s", DIM, len(files)-8, RST))
			break
		}
		lines = append(lines, "  "+statIcon[f.k][1]+statIcon[f.k][0]+RST+" "+f.name)
	}
	return lines
}

func readmeLines(path string) []string {
	var p string
	for _, n := range []string{"README.md", "README.MD", "Readme.md", "readme.md", "README", "README.txt", "README.rst"} {
		if isFile(filepath.Join(path, n)) {
			p = filepath.Join(path, n)
			break
		}
	}
	if p == "" {
		return nil
	}
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	var txt []string
	total := 0
	for sc.Scan() {
		total++
		if total <= 40 {
			txt = append(txt, sc.Text())
		}
	}
	for len(txt) > 0 && strings.TrimSpace(txt[0]) == "" {
		txt = txt[1:]
	}
	if len(txt) == 0 {
		return nil
	}
	lines := section(iBook, "README")
	fence := false
	for _, l := range txt {
		switch {
		case strings.HasPrefix(strings.TrimLeft(l, " \t"), "```"):
			fence = !fence
			lines = append(lines, DIM+l+RST)
		case fence:
			lines = append(lines, DIM+l+RST)
		case strings.HasPrefix(l, "#"):
			lines = append(lines, WB+l+RST)
		default:
			lines = append(lines, l)
		}
	}
	if total > 40 {
		lines = append(lines, fmt.Sprintf("%s… +%d more lines%s", DIM, total-40, RST))
	}
	return lines
}

func branchLines(path string) []string {
	out := git(path, "for-each-ref", "--sort=-committerdate", "--count=6",
		"--format=%(refname:short)\t%(committerdate:relative)", "refs/heads")
	var rows [][2]string
	for _, l := range strings.Split(out, "\n") {
		if p := strings.SplitN(l, "\t", 2); len(p) == 2 {
			rows = append(rows, [2]string{p[0], p[1]})
		}
	}
	if len(rows) < 2 {
		return nil
	}
	lines := section(iBranch, "Branches")
	for _, r := range rows {
		lines = append(lines, CY+r[0]+RST+"  "+DIM+r[1]+RST)
	}
	return lines
}

// scriptLines keeps package.json's script order by streaming the tokens.
func scriptLines(path string) []string {
	f, err := os.Open(filepath.Join(path, "package.json"))
	if err != nil {
		return nil
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	type kv struct{ k, v string }
	var sc []kv
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil
		}
		if kt != "scripts" {
			var skip json.RawMessage
			if dec.Decode(&skip) != nil {
				return nil
			}
			continue
		}
		if t, err := dec.Token(); err != nil || t != json.Delim('{') {
			return nil
		}
		for dec.More() {
			k, _ := dec.Token()
			var v string
			if dec.Decode(&v) != nil {
				var skip json.RawMessage
				_ = dec.Decode(&skip)
			}
			sc = append(sc, kv{fmt.Sprint(k), v})
		}
		dec.Token()
	}
	if len(sc) == 0 {
		return nil
	}
	lines := section(iTerm, "Scripts")
	for i, s := range sc {
		if i >= 20 {
			break
		}
		lines = append(lines, "\x1b[97m"+s.k+RST+"  "+DIM+s.v+RST)
	}
	return lines
}

func treeLines(path string) []string {
	lines := section(iFolder, "Files")
	count := 0
	var walk func(d, prefix string, depth int)
	walk = func(d, prefix string, depth int) {
		if depth > 3 || count >= 150 {
			return
		}
		all, err := os.ReadDir(d)
		if err != nil {
			return
		}
		var ents []os.DirEntry
		for _, e := range all {
			if !skipDirs[e.Name()] {
				ents = append(ents, e)
			}
		}
		sort.SliceStable(ents, func(a, b int) bool {
			da, db := ents[a].IsDir(), ents[b].IsDir()
			if da != db {
				return da
			}
			return strings.ToLower(ents[a].Name()) < strings.ToLower(ents[b].Name())
		})
		shown := ents
		if len(shown) > 10 {
			shown = shown[:10]
		}
		for i, e := range shown {
			if count >= 150 {
				return
			}
			last := i == len(shown)-1 && len(ents) <= 10
			conn, next := "├─ ", "│  "
			if last {
				conn, next = "└─ ", "   "
			}
			name := e.Name()
			if e.IsDir() {
				name = CY + name + "/"
			}
			lines = append(lines, DIM+prefix+conn+RST+name+RST)
			count++
			if e.IsDir() {
				walk(filepath.Join(d, e.Name()), prefix+next, depth+1)
			}
		}
		if len(ents) > 10 {
			lines = append(lines, fmt.Sprintf("%s%s└─ … +%d more%s", DIM, prefix, len(ents)-10, RST))
		}
	}
	walk(path, "", 1)
	if len(lines) <= 2 {
		return nil
	}
	return lines
}

func buildInfo(path string) []string {
	home, _ := os.UserHomeDir()
	lines := []string{AMB + iFolder + " " + BOLD + filepath.Base(path) + RST, DIM + strings.Replace(path, home, "~", 1) + RST}
	if r := remoteURL(path); r != "" {
		ic := iLink
		if strings.Contains(r, "github.com") {
			ic = iGH
		}
		lines = append(lines, CY+ic+" "+r+RST)
	}
	isGit := gitDir(path) != ""
	if isGit {
		lines = append(lines, statusLines(path)...)
	}
	lines = append(lines, readmeLines(path)...)
	if isGit {
		lines = append(lines, branchLines(path)...)
	}
	lines = append(lines, scriptLines(path)...)
	lines = append(lines, treeLines(path)...)
	return lines
}
