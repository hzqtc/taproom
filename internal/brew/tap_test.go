package brew

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"taproom/internal/data"
	"testing"
)

func TestHasThirdPartyTaps(t *testing.T) {
	t.Run("empty dir", func(t *testing.T) {
		dir := t.TempDir()
		if hasThirdPartyTaps(dir) {
			t.Errorf("expected false for empty taps dir")
		}
	})

	t.Run("only official homebrew dir", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "homebrew"), 0755); err != nil {
			t.Fatal(err)
		}
		if hasThirdPartyTaps(dir) {
			t.Errorf("expected false when only homebrew dir exists")
		}
	})

	t.Run("with third-party tap dir", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "homebrew"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(dir, "charmbracelet"), 0755); err != nil {
			t.Fatal(err)
		}
		if !hasThirdPartyTaps(dir) {
			t.Errorf("expected true when third-party tap dir exists")
		}
	})
}

func TestCollectTrustedTapPackages(t *testing.T) {
	raw := `[
		{
			"name": "homebrew/core",
			"official": true,
			"trusted": true,
			"formula_names": ["jq"],
			"cask_tokens": []
		},
		{
			"name": "untrusted/tap",
			"official": false,
			"trusted": false,
			"formula_names": ["untrusted/tap/foo"],
			"cask_tokens": ["untrusted/tap/bar"]
		},
		{
			"name": "charmbracelet/tap",
			"official": false,
			"trusted": true,
			"formula_names": ["charmbracelet/tap/gum", "charmbracelet/tap/freeze"],
			"cask_tokens": ["charmbracelet/tap/sample-cask"]
		}
	]`

	var taps []brewTapInfo
	if err := parseJson([]byte(raw), &taps); err != nil {
		t.Fatalf("failed to parse tap-info json: %v", err)
	}

	formulae, casks := collectTrustedTapPackages(taps)
	wantFormulae := []string{"charmbracelet/tap/gum", "charmbracelet/tap/freeze"}
	wantCasks := []string{"charmbracelet/tap/sample-cask"}

	if !slices.Equal(formulae, wantFormulae) {
		t.Errorf("formulae = %v, want %v", formulae, wantFormulae)
	}
	if !slices.Equal(casks, wantCasks) {
		t.Errorf("casks = %v, want %v", casks, wantCasks)
	}
}

func TestProcessAllDataWithCustomTapNameCollision(t *testing.T) {
	tapFormulaJson := `{
		"formulae": [
			{
				"name": "gum",
				"full_name": "charmbracelet/tap/gum",
				"tap": "charmbracelet/tap",
				"aliases": [],
				"desc": "A tool for glamorous shell scripts",
				"license": "MIT",
				"homepage": "https://charm.land/",
				"versions": {"stable": "2.0.2"},
				"revision": 0,
				"urls": {
					"stable": {"url": "https://github.com/charmbracelet/gum/releases/download/v2.0.2/gum_2.0.2_Darwin_arm64.tar.gz"}
				},
				"dependencies": ["jq"],
				"build_dependencies": ["go"],
				"conflicts_with": [],
				"deprecated": false,
				"disabled": false
			},
			{
				"name": "freeze",
				"full_name": "charmbracelet/tap/freeze",
				"tap": "charmbracelet/tap",
				"desc": "Generate images of code and terminal output",
				"license": "MIT",
				"homepage": "https://charm.land/",
				"versions": {"stable": "0.2.2"},
				"urls": {
					"stable": {"url": "https://github.com/charmbracelet/freeze/releases/download/v0.2.2/freeze_0.2.2_Darwin_arm64.tar.gz"}
				},
				"deprecated": false,
				"disabled": false
			}
		],
		"casks": [
			{
				"token": "sample",
				"full_token": "custom/tap/sample",
				"tap": "custom/tap",
				"desc": "Sample custom cask",
				"homepage": "https://example.com",
				"url": "https://example.com/sample.dmg",
				"version": "1.2.3",
				"auto_updates": true,
				"depends_on": {"formula": ["jq"], "cask": []},
				"conflicts_with": {"formula": [], "cask": ["other"]},
				"deprecated": true,
				"disabled": false
			}
		]
	}`

	var customPkgs brewInfoV2
	if err := parseJson([]byte(tapFormulaJson), &customPkgs); err != nil {
		t.Fatalf("failed to parse brew info v2 json: %v", err)
	}

	corePkgs := internalPackages{
		Formulae: map[string]*apiFormula{
			"gum": {
				Desc:          "Core gum",
				StableVersion: "0.17.0",
			},
			"jq": {
				Desc:          "JSON processor",
				StableVersion: "1.8.2",
			},
		},
	}

	// Only charmbracelet/tap/gum is installed, NOT homebrew/core/gum
	installedFormulae := []*installInfo{
		{
			name:      "gum",
			tap:       "charmbracelet/tap",
			version:   "2.0.2",
			onRequest: true,
		},
	}

	result := processAllData(corePkgs, customPkgs, apiFormulaAnalytics{}, apiCaskAnalytics{}, installedFormulae, nil, nil)

	byName := make(map[string]*data.Package, len(result))
	for _, p := range result {
		byName[p.Name] = p
	}

	tapGum := byName["charmbracelet/tap/gum"]
	if tapGum == nil {
		t.Fatalf("expected charmbracelet/tap/gum in packages")
	}
	if tapGum.InstallStatus != data.ExplicitlyInstalled || tapGum.UpdateStatus != data.UpToDate {
		t.Errorf("charmbracelet/tap/gum status = (%v, %v), want (ExplicitlyInstalled, UpToDate)", tapGum.InstallStatus, tapGum.UpdateStatus)
	}

	coreGum := byName["gum"]
	if coreGum == nil {
		t.Fatalf("expected homebrew/core gum in packages")
	}
	if coreGum.InstallStatus != data.Uninstalled {
		t.Errorf("homebrew/core gum InstallStatus = %v, want Uninstalled", coreGum.InstallStatus)
	}

	tapFreeze := byName["charmbracelet/tap/freeze"]
	if tapFreeze == nil {
		t.Fatalf("expected uninstalled charmbracelet/tap/freeze in packages")
	}
	if tapFreeze.InstallStatus != data.Uninstalled {
		t.Errorf("charmbracelet/tap/freeze InstallStatus = %v, want Uninstalled", tapFreeze.InstallStatus)
	}

	tapCask := byName["custom/tap/sample"]
	if tapCask == nil {
		t.Fatalf("expected custom/tap/sample cask in packages")
	}
	if !tapCask.IsCask || !tapCask.AutoUpdate || !tapCask.InstallSupported || tapCask.DeprecationStatus != data.Deprecated {
		t.Errorf("unexpected custom cask fields: %+v", tapCask)
	}

	jqPkg := byName["jq"]
	if jqPkg == nil {
		t.Fatalf("expected jq in packages")
	}
	wantDependents := []string{"charmbracelet/tap/gum", "custom/tap/sample"}
	if !slices.Equal(jqPkg.Dependents, wantDependents) {
		t.Errorf("jq dependents = %v, want %v", jqPkg.Dependents, wantDependents)
	}
}

func TestFetchBrewInfoBatchSkipsBrokenEntries(t *testing.T) {
	names := []string{"a", "b", "broken1", "c", "d", "broken2", "e"}
	got := fetchBrewInfoBatch(names, func(batch []string) ([]string, error) {
		for _, n := range batch {
			if n == "broken1" || n == "broken2" {
				return nil, fmt.Errorf("broken formula %s", n)
			}
		}
		return batch, nil
	})

	want := []string{"a", "b", "c", "d", "e"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestGetPackageFormulaCaskCollision(t *testing.T) {
	pkgs := internalPackages{
		Formulae: map[string]*apiFormula{
			"docker": {Desc: "Docker formula", StableVersion: "27.0.0"},
		},
		Casks: map[string]*apiCask{
			"docker": {Desc: "Docker cask", Version: "4.0.0"},
		},
	}

	processAllData(pkgs, brewInfoV2{}, apiFormulaAnalytics{}, apiCaskAnalytics{}, nil, nil, nil)

	formula := GetPackage("docker", false)
	if formula == nil || formula.IsCask || formula.Desc != "Docker formula" {
		t.Errorf("GetPackage(\"docker\", false) = %+v, want Docker formula", formula)
	}

	cask := GetPackage("docker", true)
	if cask == nil || !cask.IsCask || cask.Desc != "Docker cask" {
		t.Errorf("GetPackage(\"docker\", true) = %+v, want Docker cask", cask)
	}
}

func TestIsOrphanedDep(t *testing.T) {
	pkgs := internalPackages{
		Formulae: map[string]*apiFormula{
			"app":        {StableVersion: "1.0", StableDependencies: []dependency{{name: "used-dep", isRuntime: true}}},
			"used-dep":   {StableVersion: "1.0"},
			"orphan-dep": {StableVersion: "1.0"},
		},
	}
	installed := []*installInfo{
		{name: "app", tap: coreTap, version: "1.0", onRequest: true},
		{name: "used-dep", tap: coreTap, version: "1.0", onRequest: false},
		{name: "orphan-dep", tap: coreTap, version: "1.0", onRequest: false},
	}

	processAllData(pkgs, brewInfoV2{}, apiFormulaAnalytics{}, apiCaskAnalytics{}, installed, nil, nil)

	if IsOrphanedDep(GetPackage("app", false)) {
		t.Errorf("explicitly installed app should not be orphaned")
	}
	if IsOrphanedDep(GetPackage("used-dep", false)) {
		t.Errorf("used-dep required by app should not be orphaned")
	}
	if !IsOrphanedDep(GetPackage("orphan-dep", false)) {
		t.Errorf("orphan-dep should be detected as orphaned")
	}
}
