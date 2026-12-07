package data

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	negativeKwPrefix = "-"

	kwPrefixName     = "n:"
	kwPrefixDesc     = "d:"
	kwPrefixTap      = "t:"
	kwPrefixHomePage = "h:"

	scoreExactMatch      = 1000
	scoreNameBoost       = 500
	scorePrefixMatch     = 200
	scoreContiguousMatch = 100
	scoreBoundaryMatch   = 20
	scoreConsecutive     = 15
	scoreSubstringOnly   = 10
)

// MatchKeywords reports whether the package matches all keywords.
func (pkg *Package) MatchKeywords(kws []string) bool {
	_, ok := pkg.ScoreKeywords(kws)
	return ok
}

// ScoreKeywords evaluates how well the package matches all keywords.
// Keywords should be lowercased by the caller. Returns (score, true) on match.
func (pkg *Package) ScoreKeywords(kws []string) (int, bool) {
	totalScore := 0
	for _, kw := range kws {
		if kw, negative := strings.CutPrefix(kw, negativeKwPrefix); negative {
			if _, ok := pkg.matchKeyword(kw); ok {
				return 0, false
			}
		} else if score, ok := pkg.matchKeyword(kw); !ok {
			return 0, false
		} else {
			totalScore += score
		}
	}
	return totalScore, true
}

func (pkg *Package) matchKeyword(kw string) (int, bool) {
	if kw, hasPrefix := strings.CutPrefix(kw, kwPrefixName); hasPrefix {
		return pkg.matchKeywordInName(kw)
	} else if kw, hasPrefix := strings.CutPrefix(kw, kwPrefixDesc); hasPrefix {
		if containsFold(pkg.Desc, kw) {
			return scoreSubstringOnly, true
		}
		return 0, false
	} else if kw, hasPrefix := strings.CutPrefix(kw, kwPrefixTap); hasPrefix {
		return fuzzyScore(pkg.Tap, kw)
	} else if kw, hasPrefix := strings.CutPrefix(kw, kwPrefixHomePage); hasPrefix {
		if containsFold(pkg.Homepage, kw) {
			return scoreSubstringOnly, true
		}
		return 0, false
	}

	if score, ok := pkg.matchKeywordInName(kw); ok {
		return score + scoreNameBoost, true
	}
	if containsFold(pkg.Desc, kw) {
		return scoreSubstringOnly, true
	}
	return 0, false
}

func (pkg *Package) matchKeywordInName(kw string) (int, bool) {
	bestScore, matched := fuzzyScore(pkg.Name, kw)
	for _, alias := range pkg.Aliases {
		if s, ok := fuzzyScore(alias, kw); ok {
			// Slightly prefer canonical name over alias on equal score
			s--
			if !matched || s > bestScore {
				bestScore = s
				matched = true
			}
		}
	}
	return bestScore, matched
}

func lowerRune(r rune) rune {
	if r < utf8.RuneSelf {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}
	return unicode.ToLower(r)
}

func isSeparator(r rune) bool {
	return r == '-' || r == '_' || r == '/' || r == '.' || r == ' '
}

func isWordBoundary(prev, cur rune, atStart bool) bool {
	if atStart || isSeparator(prev) {
		return true
	}
	return unicode.IsLower(prev) && unicode.IsUpper(cur)
}

// containsFold reports whether s contains lowerSubstr (case-insensitive) without allocating.
func containsFold(s, lowerSubstr string) bool {
	return indexFold(s, lowerSubstr) >= 0
}

// indexFold returns the byte index of the first case-insensitive occurrence of
// lowerSubstr in s, or -1 if not found. Performs zero heap allocations.
func indexFold(s, lowerSubstr string) int {
	if lowerSubstr == "" {
		return 0
	}
	firstQueryRune, firstQuerySize := utf8.DecodeRuneInString(lowerSubstr)
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if lowerRune(r) == firstQueryRune {
			si := i + size
			qi := firstQuerySize
			matched := true
			for qi < len(lowerSubstr) {
				if si >= len(s) {
					matched = false
					break
				}
				sr, ssize := utf8.DecodeRuneInString(s[si:])
				qr, qsize := utf8.DecodeRuneInString(lowerSubstr[qi:])
				if lowerRune(sr) != qr {
					matched = false
					break
				}
				si += ssize
				qi += qsize
			}
			if matched {
				return i
			}
		}
		i += size
	}
	return -1
}

// fuzzyScore computes a case-insensitive fuzzy match score for lowerQuery
// against target with zero heap allocations.
func fuzzyScore(target, lowerQuery string) (int, bool) {
	if lowerQuery == "" {
		return 0, true
	}

	// Fast path: prefer contiguous substring matches when present
	if idx := indexFold(target, lowerQuery); idx >= 0 {
		score := scoreContiguousMatch + len(lowerQuery)*scoreConsecutive
		if idx == 0 {
			if len(target) == len(lowerQuery) {
				score += scoreExactMatch
			} else {
				score += scorePrefixMatch
			}
		} else {
			prev, _ := utf8.DecodeLastRuneInString(target[:idx])
			cur, _ := utf8.DecodeRuneInString(target[idx:])
			if isWordBoundary(prev, cur, false) {
				score += scoreBoundaryMatch
			}
		}
		score -= len(target) - len(lowerQuery)
		return score, true
	}

	// General subsequence match
	qi := 0
	score := 0
	consecutive := 0
	prevIdx := -1
	var prevRune rune

	for ti := 0; ti < len(target) && qi < len(lowerQuery); {
		tr, tsize := utf8.DecodeRuneInString(target[ti:])
		qr, qsize := utf8.DecodeRuneInString(lowerQuery[qi:])

		if lowerRune(tr) == qr {
			score++
			if prevIdx >= 0 && ti == prevIdx {
				consecutive++
				score += consecutive * scoreConsecutive
			} else {
				consecutive = 0
			}
			if isWordBoundary(prevRune, tr, ti == 0) {
				score += scoreBoundaryMatch
			}
			prevIdx = ti + tsize
			qi += qsize
		}
		prevRune = tr
		ti += tsize
	}

	if qi < len(lowerQuery) {
		return 0, false
	}

	score -= len(target) - len(lowerQuery)
	return score, true
}
