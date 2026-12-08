package main

import (
	"sort"
	"strings"
	"unicode"
)

const (
	scMatch   = 16
	gapStart  = -3
	gapExt    = -1
	bBoundary = 8
	bCamel    = 7
	bConsec   = 4
)

func bonus(prev, ch rune, hasPrev bool) int {
	if !hasPrev || !(unicode.IsLetter(prev) || unicode.IsDigit(prev)) {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			return bBoundary
		}
		return 0
	}
	if unicode.IsLower(prev) && unicode.IsUpper(ch) {
		return bCamel
	}
	return 0
}

func matchTerm(text, hay, term []rune) (int, []int, bool) {
	n, m := len(hay), len(term)
	i, j, start := 0, 0, -1
	for i < n && j < m {
		if hay[i] == term[j] {
			if j == 0 {
				start = i
			}
			j++
		}
		i++
	}
	if j < m {
		return 0, nil, false
	}
	end := i
	j = m - 1
	k := end - 1
	for k >= start && j >= 0 {
		if hay[k] == term[j] {
			j--
		}
		k--
	}
	start = k + 1
	var pos []int
	j, score, prevMatch, consec := 0, 0, -2, 0
	for k = start; k < end; k++ {
		if j < m && hay[k] == term[j] {
			var p rune
			if k > 0 {
				p = text[k-1]
			}
			b := bonus(p, text[k], k > 0)
			if prevMatch == k-1 {
				if b > consec {
					consec = b
				}
				if bConsec > consec {
					consec = bConsec
				}
				if b < consec {
					b = consec
				}
			} else {
				consec = b
			}
			if j == 0 {
				b *= 2
			}
			score += scMatch + b
			pos = append(pos, k)
			prevMatch = k
			j++
		} else if j > 0 {
			if k-1 != prevMatch {
				score += gapExt
			} else {
				score += gapStart
			}
		}
	}
	return score, pos, true
}

type scored struct {
	it  *Item
	pos []int
}

// filterItems returns items matching every space-separated term of q, ranked best first.
func filterItems(items []*Item, q string) []scored {
	terms := strings.Fields(q)
	if len(terms) == 0 {
		out := make([]scored, len(items))
		for i, it := range items {
			out[i] = scored{it, nil}
		}
		return out
	}
	type r struct {
		score, ln, idx int
		s              scored
	}
	var res []r
	for idx, it := range items {
		text := []rune(it.Rel)
		lower := []rune(strings.ToLower(it.Rel))
		if len(lower) != len(text) {
			lower = text
		}
		total := 0
		set := map[int]bool{}
		ok := true
		for _, t := range terms {
			tr := []rune(t)
			hay := text
			if t == strings.ToLower(t) {
				hay = lower
			}
			sc, pos, m := matchTerm(text, hay, tr)
			if !m {
				ok = false
				break
			}
			total += sc
			for _, p := range pos {
				set[p] = true
			}
		}
		if !ok {
			continue
		}
		var pos []int
		for p := range set {
			pos = append(pos, p)
		}
		sort.Ints(pos)
		res = append(res, r{-total, len(text), idx, scored{it, pos}})
	}
	sort.Slice(res, func(a, b int) bool {
		x, y := res[a], res[b]
		if x.score != y.score {
			return x.score < y.score
		}
		if x.ln != y.ln {
			return x.ln < y.ln
		}
		return x.idx < y.idx
	})
	out := make([]scored, len(res))
	for i, x := range res {
		out[i] = x.s
	}
	return out
}
