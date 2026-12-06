package brew

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

const (
	coreTap = "homebrew/core"
	caskTap = "homebrew/cask"
)

// hasThirdPartyTaps does a quick directory check to avoid invoking `brew`
// when no third-party taps are present under <brewPrefix>/Library/Taps.
func hasThirdPartyTaps(tapsDir string) bool {
	entries, err := os.ReadDir(tapsDir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || name == "" || name[0] == '.' || name == "homebrew" {
			continue
		}
		return true
	}
	return false
}

func collectTrustedTapPackages(taps []brewTapInfo) (formulaNames, caskTokens []string) {
	for _, tap := range taps {
		if tap.Official || !tap.Trusted {
			continue
		}
		formulaNames = append(formulaNames, tap.FormulaNames...)
		caskTokens = append(caskTokens, tap.CaskTokens...)
	}
	return formulaNames, caskTokens
}

func runBrewNoAutoUpdate(args ...string) ([]byte, error) {
	cmd := exec.Command("brew", args...)
	cmd.Env = append(os.Environ(), "HOMEBREW_NO_AUTO_UPDATE=1")
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("brew %v failed: %w: %s", args, err, string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("brew %v failed: %w", args, err)
	}
	return out, nil
}

// fetchCustomTapPackages discovers all trusted third-party taps via
// `brew tap-info --json --installed` and fetches their formulae and casks
// via `brew info --json=v2`. Untrusted taps are skipped.
func fetchCustomTapPackages(resultCh chan brewInfoV2) {
	var result brewInfoV2
	defer func() {
		resultCh <- result
	}()

	tapsDir := filepath.Join(brewPrefix, "Library", "Taps")
	if !hasThirdPartyTaps(tapsDir) {
		return
	}

	tapInfoBytes, err := runBrewNoAutoUpdate("tap-info", "--json", "--installed")
	if err != nil {
		log.Printf("failed to list installed taps: %v", err)
		return
	}

	var taps []brewTapInfo
	if err := parseJson(tapInfoBytes, &taps); err != nil {
		log.Printf("failed to parse tap-info json: %v", err)
		return
	}

	formulaNames, caskTokens := collectTrustedTapPackages(taps)
	if len(formulaNames) == 0 && len(caskTokens) == 0 {
		return
	}

	var wg sync.WaitGroup
	if len(formulaNames) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result.Formulae = fetchBrewInfoBatch(
				formulaNames,
				func(names []string) ([]*brewInfoFormula, error) {
					args := append([]string{"info", "--json=v2", "--formula"}, names...)
					out, err := runBrewNoAutoUpdate(args...)
					if err != nil {
						return nil, err
					}
					var info brewInfoV2
					if err := parseJson(out, &info); err != nil {
						return nil, err
					}
					return info.Formulae, nil
				},
			)
		}()
	}

	if len(caskTokens) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result.Casks = fetchBrewInfoBatch(
				caskTokens,
				func(names []string) ([]*brewInfoCask, error) {
					args := append([]string{"info", "--json=v2", "--cask"}, names...)
					out, err := runBrewNoAutoUpdate(args...)
					if err != nil {
						return nil, err
					}
					var info brewInfoV2
					if err := parseJson(out, &info); err != nil {
						return nil, err
					}
					return info.Casks, nil
				},
			)
		}()
	}

	wg.Wait()
}

// fetchBrewInfoBatch fetches info for all names in a single batch call.
// If the batch fails (e.g. a third-party tap contains a broken .rb file),
// it bisects the batch in parallel to isolate and skip broken entries.
func fetchBrewInfoBatch[T any](names []string, fetch func([]string) ([]T, error)) []T {
	if len(names) == 0 {
		return nil
	}

	items, err := fetch(names)
	if err == nil {
		return items
	}

	if len(names) == 1 {
		log.Printf("skipping custom tap package %s: %v", names[0], err)
		return nil
	}

	mid := len(names) / 2
	var left, right []T
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		left = fetchBrewInfoBatch(names[:mid], fetch)
	}()
	go func() {
		defer wg.Done()
		right = fetchBrewInfoBatch(names[mid:], fetch)
	}()
	wg.Wait()

	return append(left, right...)
}
