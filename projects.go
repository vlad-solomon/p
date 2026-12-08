package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	iFolder = ""
	iGit    = ""
	iBranch = ""
	iNode   = "\U000f0399"
	iPy     = ""
	iRust   = ""
	iGo     = ""
)

type Item struct {
	Path, Rel, Prefix, Short, Branch, Icon, Ago, Sha string
	Git                                              bool
	Ct, TS                                           int64
	HasCt                                            bool
}

func firstLine(p string) (string, bool) {
	f, err := os.Open(p)
	if err != nil {
		return "", false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	if sc.Scan() {
		return strings.TrimRight(sc.Text(), "\r\n"), true
	}
	return "", true
}

func isSha(s string) bool {
	if len(s) < 40 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func gitDir(d string) string {
	g := filepath.Join(d, ".git")
	if st, err := os.Stat(g); err == nil && st.IsDir() {
		return g
	}
	if l, ok := firstLine(g); ok && strings.HasPrefix(l, "gitdir:") {
		p := strings.TrimSpace(l[7:])
		if filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(d, p)
	}
	return ""
}

func commonDir(gd string) string {
	if c, ok := firstLine(filepath.Join(gd, "commondir")); ok && c != "" {
		if filepath.IsAbs(c) {
			return c
		}
		return filepath.Join(gd, c)
	}
	return gd
}

// headInfo returns the branch (or short sha) and full sha of HEAD, read straight from .git files.
func headInfo(gd string) (string, string) {
	h, ok := firstLine(filepath.Join(gd, "HEAD"))
	if !ok {
		return "", ""
	}
	if strings.HasPrefix(h, "ref: ") {
		ref := h[5:]
		br := strings.TrimPrefix(ref, "refs/heads/")
		common := commonDir(gd)
		sha, _ := firstLine(filepath.Join(common, ref))
		if !isSha(sha) {
			sha = ""
			if f, err := os.Open(filepath.Join(common, "packed-refs")); err == nil {
				sc := bufio.NewScanner(f)
				for sc.Scan() {
					parts := strings.SplitN(sc.Text(), " ", 2)
					if len(parts) == 2 && parts[1] == ref && isSha(parts[0]) {
						sha = parts[0]
						break
					}
				}
				f.Close()
			}
		}
		return br, sha
	}
	short := h
	if len(short) > 7 {
		short = short[:7]
	}
	if isSha(h) {
		return short, h
	}
	return short, ""
}

func reltime(d int64) string {
	if d < 0 {
		d = 0
	}
	if d < 90 {
		return fmt.Sprintf("%ds", d)
	}
	m := (d + 30) / 60
	if m < 90 {
		return fmt.Sprintf("%dm", m)
	}
	h := (m + 30) / 60
	if h < 36 {
		return fmt.Sprintf("%dh", h)
	}
	dd := (h + 12) / 24
	if dd < 14 {
		return fmt.Sprintf("%dd", dd)
	}
	if dd < 70 {
		return fmt.Sprintf("%dw", (dd+3)/7)
	}
	if dd < 365 {
		return fmt.Sprintf("%dmo", (dd+15)/30)
	}
	return fmt.Sprintf("%dy", dd/365)
}

func cachePath() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".cache", "p", "commits")
}

func loadCache() map[string]struct {
	sha string
	ct  int64
} {
	c := map[string]struct {
		sha string
		ct  int64
	}{}
	f, err := os.Open(cachePath())
	if err != nil {
		return c
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) == 3 {
			if ct, err := strconv.ParseInt(p[2], 10, 64); err == nil {
				c[p[0]] = struct {
					sha string
					ct  int64
				}{p[1], ct}
			}
		}
	}
	return c
}

func isDir(p string) bool  { st, err := os.Stat(p); return err == nil && st.IsDir() }
func exists(p string) bool { _, err := os.Stat(p); return err == nil }
func isFile(p string) bool { st, err := os.Stat(p); return err == nil && st.Mode().IsRegular() }

func targets(base string) [][2]string {
	ents, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") || !isDir(filepath.Join(base, e.Name())) {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	var out [][2]string
	for _, n := range names {
		d := filepath.Join(base, n)
		if exists(filepath.Join(d, ".git")) {
			out = append(out, [2]string{d, n})
			continue
		}
		kids, _ := os.ReadDir(d)
		var ks []string
		for _, k := range kids {
			if !strings.HasPrefix(k.Name(), ".") && exists(filepath.Join(d, k.Name(), ".git")) {
				ks = append(ks, k.Name())
			}
		}
		sort.Strings(ks)
		if len(ks) > 0 {
			for _, k := range ks {
				out = append(out, [2]string{filepath.Join(d, k), n + "/" + k})
			}
		} else {
			out = append(out, [2]string{d, n})
		}
	}
	return out
}

func loadProjects(base string) []*Item {
	now := time.Now().Unix()
	cache := loadCache()
	var items, misses []*Item
	for _, t := range targets(base) {
		it := &Item{Path: t[0], Rel: t[1]}
		if gd := gitDir(it.Path); gd != "" {
			it.Git = true
			it.Branch, it.Sha = headInfo(gd)
			if c, ok := cache[it.Path]; ok && it.Sha != "" && c.sha == it.Sha {
				it.Ct, it.HasCt = c.ct, true
			} else {
				misses = append(misses, it)
			}
		}
		items = append(items, it)
	}
	dirty := false
	if len(misses) > 0 {
		var wg sync.WaitGroup
		sem := make(chan struct{}, 16)
		for _, it := range misses {
			wg.Add(1)
			go func(it *Item) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				out, err := exec.CommandContext(ctx, "git", "-C", it.Path, "--no-optional-locks", "log", "-1", "--format=%ct").Output()
				if err != nil {
					return
				}
				if ct, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); err == nil {
					it.Ct, it.HasCt = ct, true
				}
			}(it)
		}
		wg.Wait()
		for _, it := range misses {
			if it.HasCt && it.Sha != "" {
				dirty = true
			}
		}
	}
	if dirty {
		_ = os.MkdirAll(filepath.Dir(cachePath()), 0o755)
		tmp := fmt.Sprintf("%s.%d", cachePath(), os.Getpid())
		var b strings.Builder
		for _, it := range items {
			if it.Git && it.Sha != "" && it.HasCt {
				fmt.Fprintf(&b, "%s\t%s\t%d\n", it.Path, it.Sha, it.Ct)
			}
		}
		if os.WriteFile(tmp, []byte(b.String()), 0o644) == nil {
			_ = os.Rename(tmp, cachePath())
		}
	}
	for _, it := range items {
		d := it.Path
		it.Icon = iFolder
		if it.Git {
			it.Icon = iGit
		}
		if isFile(filepath.Join(d, "package.json")) {
			it.Icon = iNode
		}
		if isFile(filepath.Join(d, "pyproject.toml")) || isFile(filepath.Join(d, "requirements.txt")) {
			it.Icon = iPy
		}
		if isFile(filepath.Join(d, "Cargo.toml")) {
			it.Icon = iRust
		}
		if isFile(filepath.Join(d, "go.mod")) {
			it.Icon = iGo
		}
		if it.HasCt {
			it.TS = it.Ct
			it.Ago = reltime(now - it.Ct)
		} else if st, err := os.Stat(d); err == nil {
			it.TS = st.ModTime().Unix()
		}
		if i := strings.LastIndex(it.Rel, "/"); i >= 0 {
			it.Prefix, it.Short = it.Rel[:i+1], it.Rel[i+1:]
		} else {
			it.Short = it.Rel
		}
	}
	sort.SliceStable(items, func(a, b int) bool { return items[a].TS > items[b].TS })
	return items
}
