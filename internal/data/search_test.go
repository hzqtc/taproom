package data

import "testing"

func TestFuzzyScoreRanking(t *testing.T) {
	exact, ok := fuzzyScore("jq", "jq")
	if !ok {
		t.Fatal("expected exact match")
	}
	prefix, ok := fuzzyScore("jq-lsp", "jq")
	if !ok {
		t.Fatal("expected prefix match")
	}
	boundary, ok := fuzzyScore("my-jq-tool", "jq")
	if !ok {
		t.Fatal("expected boundary match")
	}
	subseq, ok := fuzzyScore("json-query", "jq")
	if !ok {
		t.Fatal("expected subsequence match")
	}

	if !(exact > prefix && prefix > boundary && boundary > subseq) {
		t.Errorf("unexpected ranking: exact=%d prefix=%d boundary=%d subseq=%d", exact, prefix, boundary, subseq)
	}
}

func TestScoreKeywords(t *testing.T) {
	ripgrep := &Package{
		Name:     "ripgrep",
		Aliases:  []string{"rg"},
		Tap:      "homebrew/core",
		Desc:     "Search tool like grep and The Silver Searcher",
		Homepage: "https://github.com/BurntSushi/ripgrep",
	}
	other := &Package{
		Name:     "silver",
		Tap:      "homebrew/core",
		Desc:     "Fast rg alternative",
		Homepage: "https://example.com",
	}

	rgScore, ok := ripgrep.ScoreKeywords([]string{"rg"})
	if !ok {
		t.Fatal("expected ripgrep to match 'rg'")
	}
	otherScore, ok := other.ScoreKeywords([]string{"rg"})
	if !ok {
		t.Fatal("expected other to match 'rg' via description")
	}
	if rgScore <= otherScore {
		t.Errorf("expected name/alias match (%d) to rank above description match (%d)", rgScore, otherScore)
	}

	// Negation
	if _, ok := ripgrep.ScoreKeywords([]string{"rg", "-grep"}); ok {
		t.Errorf("expected negation -grep to exclude ripgrep")
	}

	// Field prefixes
	if _, ok := ripgrep.ScoreKeywords([]string{"t:hbcore"}); !ok {
		t.Errorf("expected fuzzy tap match for t:hbcore")
	}
	if _, ok := ripgrep.ScoreKeywords([]string{"d:silver"}); !ok {
		t.Errorf("expected case-insensitive desc match for d:silver")
	}
	if _, ok := ripgrep.ScoreKeywords([]string{"h:burntsushi"}); !ok {
		t.Errorf("expected case-insensitive homepage match for h:burntsushi")
	}
}

func TestScoreKeywordsZeroAllocs(t *testing.T) {
	pkg := &Package{
		Name:     "Charmbracelet/Tap/Gum",
		Aliases:  []string{"GumCLI"},
		Tap:      "Charmbracelet/Tap",
		Desc:     "A Tool For Glamorous Shell Scripts",
		Homepage: "https://Charm.Land/",
	}
	kws := []string{"gum", "d:glamorous", "t:charm", "h:charm.land"}

	allocs := testing.AllocsPerRun(100, func() {
		_, ok := pkg.ScoreKeywords(kws)
		if !ok {
			t.Fatal("expected match")
		}
	})
	if allocs != 0 {
		t.Errorf("ScoreKeywords allocated %.0f times per call, want 0", allocs)
	}
}
