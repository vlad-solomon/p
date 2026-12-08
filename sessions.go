package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	window  = 512 * 1024
	minSize = 1024
	limit   = 60
)

type Session struct{ ID, Title, Ago string }

var nonAlnum = regexp.MustCompile(`[^A-Za-z0-9]`)
var tagRe = regexp.MustCompile(`<[^>]+>`)

func clean(s string) string { return strings.Join(strings.Fields(tagRe.ReplaceAllString(s, " ")), " ") }

func readWin(path string, size int64, tail bool) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if tail && size > window {
		_, _ = f.Seek(size-window, io.SeekStart)
		buf := make([]byte, window)
		n, _ := io.ReadFull(f, buf)
		s := string(buf[:n])
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		}
		return s
	}
	buf := make([]byte, window)
	n, _ := io.ReadFull(f, buf)
	return string(buf[:n])
}

func sessionTitle(path string, size int64) string {
	var ai, last string
	for _, line := range strings.Split(readWin(path, size, true), "\n") {
		switch {
		case strings.Contains(line, `"ai-title"`):
			var o struct {
				AiTitle string `json:"aiTitle"`
			}
			if json.Unmarshal([]byte(line), &o) == nil && o.AiTitle != "" {
				ai = o.AiTitle
			}
		case strings.Contains(line, `"last-prompt"`):
			var o struct {
				LastPrompt string `json:"lastPrompt"`
			}
			if json.Unmarshal([]byte(line), &o) == nil && o.LastPrompt != "" {
				last = o.LastPrompt
			}
		}
	}
	if ai != "" {
		return clean(ai)
	}
	if last != "" {
		return clean(last)
	}
	for _, line := range strings.Split(readWin(path, size, false), "\n") {
		if !strings.Contains(line, `"type":"user"`) {
			continue
		}
		var o struct {
			Type      string `json:"type"`
			Sidechain bool   `json:"isSidechain"`
			Message   struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal([]byte(line), &o) != nil || o.Type != "user" || o.Sidechain {
			continue
		}
		var str string
		var blocks []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		txt := ""
		if json.Unmarshal(o.Message.Content, &str) == nil {
			txt = str
		} else if json.Unmarshal(o.Message.Content, &blocks) == nil {
			for _, b := range blocks {
				if b.Type == "text" {
					txt = b.Text
					break
				}
			}
		}
		if t := clean(txt); t != "" {
			return t
		}
	}
	return "(untitled)"
}

func listSessions(project string) []Session {
	h, _ := os.UserHomeDir()
	dir := filepath.Join(h, ".claude", "projects", nonAlnum.ReplaceAllString(project, "-"))
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	type f struct {
		mt   time.Time
		size int64
		id   string
		path string
	}
	var fs []f
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".jsonl") {
			continue
		}
		st, err := e.Info()
		if err != nil || st.Size() <= minSize {
			continue
		}
		fs = append(fs, f{st.ModTime(), st.Size(), strings.TrimSuffix(e.Name(), ".jsonl"), filepath.Join(dir, e.Name())})
	}
	sort.Slice(fs, func(a, b int) bool { return fs[a].mt.After(fs[b].mt) })
	if len(fs) > limit {
		fs = fs[:limit]
	}
	now := time.Now()
	out := make([]Session, len(fs))
	for i, x := range fs {
		out[i] = Session{x.id, sessionTitle(x.path, x.size), reltime(int64(now.Sub(x.mt).Seconds()))}
	}
	return out
}
