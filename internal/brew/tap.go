package brew

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"taproom/internal/data"
)

const (
	coreTap = "homebrew/core"
	caskTap = "homebrew/cask"
)

var (
	versionRegex       = regexp.MustCompile(`v?(\d+(?:\.\d+)*[a-zA-Z0-9\-\.]*)`)
	sourceExts         = []string{".tar.gz", ".tar.xz", ".tar.bz2", ".tgz", ".zip"}
	tapVersionRe       = regexp.MustCompile(`version\s+["']([^"']+)["']`)
	tapVersionLatestRe = regexp.MustCompile(`version\s+:latest`)
	tapTagRe           = regexp.MustCompile(`tag:\s+["']([^"']+)["']`)
	tapRevisionRe      = regexp.MustCompile(`revision\s+([0-9]+)`)
	tapDescRe          = regexp.MustCompile(`desc\s+["']([^"']+)["']`)
	tapHomepageRe      = regexp.MustCompile(`homepage\s+["']([^"']+)["']`)
	tapUrlRe           = regexp.MustCompile(`url\s+["']([^"']+)["']`)
	tapLicenseRe       = regexp.MustCompile(`license\s+["']([^"']+)["']`)
	tapDepRe           = regexp.MustCompile(`depends_on\s+["']([^"']+)["'](?:\s*=>\s*(.*))?`)
	tapConflictRe      = regexp.MustCompile(`conflicts_with\s+["']([^"']+)["']`)
)

// Get a package from locally cloned custom tap data (*.rb files)
// Ideally this should be called after `brew update`
func getCustomTapPackage(info *installInfo) (*data.Package, error) {
	pkg := data.Package{
		Name:              info.name,
		Tap:               info.tap,
		InstallStatus:     data.Uninstalled,
		UpdateStatus:      data.NotApplicable,
		DeprecationStatus: data.Active,
	}

	// This reads the .rb file located in /opt/homebrew/Library/Taps/
	bytes, err := os.ReadFile(info.path)
	if err != nil {
		return nil, fmt.Errorf("can't read %s: %w", info.path, err)
	}
	content := string(bytes)

	// Version
	if m := tapVersionRe.FindStringSubmatch(content); m != nil {
		pkg.Version = m[1]
	}
	if m := tapVersionLatestRe.FindStringSubmatch(content); m != nil {
		// Special case for "version :latest"
		pkg.Version = "latest"
	}
	if m := tapTagRe.FindStringSubmatch(content); m != nil {
		pkg.Version = normalizeVersion(m[1])
	}

	// Revision
	if m := tapRevisionRe.FindStringSubmatch(content); m != nil {
		pkg.Revision, _ = strconv.Atoi(m[1])
	}

	// Desc
	if m := tapDescRe.FindStringSubmatch(content); m != nil {
		pkg.Desc = m[1]
	}

	// Homepage
	if m := tapHomepageRe.FindStringSubmatch(content); m != nil {
		pkg.Homepage = m[1]
	}

	// Urls
	for _, m := range tapUrlRe.FindAllStringSubmatch(content, -1) {
		url := m[1]
		pkg.Urls = append(pkg.Urls, url)

		// Try infer version from url
		if pkg.Version == "" {
			if v := parseVersionFromUrl(url); v != "" {
				pkg.Version = v
			}
		}
	}

	// License
	if m := tapLicenseRe.FindStringSubmatch(content); m != nil {
		pkg.License = m[1]
	}

	// Dependencies
	// TODO: support parsing cask dependencies
	for _, m := range tapDepRe.FindAllStringSubmatch(content, -1) {
		name := m[1]
		attrs := m[2]

		if strings.Contains(attrs, ":build") {
			pkg.BuildDependencies = append(pkg.BuildDependencies, name)
		} else {
			pkg.Dependencies = append(pkg.Dependencies, name)
		}
	}

	// Conflicts
	// TODO: support parsing cask conflicts
	for _, m := range tapConflictRe.FindAllStringSubmatch(content, -1) {
		pkg.Conflicts = append(pkg.Conflicts, m[1])
	}

	// Flags
	if strings.Contains(content, "disable!") {
		pkg.DeprecationStatus = data.Deleted
	} else if strings.Contains(content, "deprecate!") {
		pkg.DeprecationStatus = data.Deprecated
	}

	// Final validation on required fields
	if pkg.Version == "" {
		return nil, fmt.Errorf("no version found in %s", info.path)
	} else if pkg.Desc == "" {
		return nil, fmt.Errorf("no desc found in %s", info.path)
	} else if pkg.Homepage == "" {
		return nil, fmt.Errorf("no homepage found in %s", info.path)
	} else {
		return &pkg, nil
	}
}

func parseVersionFromUrl(url string) string {
	base := path.Base(url)
	for _, ext := range sourceExts {
		if trimmed, ok := strings.CutSuffix(base, ext); ok {
			base = trimmed
			break
		}
	}
	if m := versionRegex.FindStringSubmatch(base); m != nil {
		return normalizeVersion(m[1])
	} else {
		return ""
	}
}

func normalizeVersion(v string) string {
	return strings.TrimPrefix(v, "v")
}
