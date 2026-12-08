package data

import (
	"fmt"
	"time"
)

type InstallStatus string

const (
	InstalledDep        InstallStatus = "installed_dep"
	ExplicitlyInstalled InstallStatus = "explicitly_installed"
	Uninstalled         InstallStatus = "uninstalled"
)

type UpdateStatus string

const (
	NotApplicable UpdateStatus = "not_applicable"
	UpToDate      UpdateStatus = "up_to_date"
	Outdated      UpdateStatus = "outdated"
	Pinned        UpdateStatus = "pinned"
)

type DeprecationStatus string

const (
	Deprecated DeprecationStatus = "deprecated"
	Deleted    DeprecationStatus = "deleted"
	Active     DeprecationStatus = "active"
)

// Package holds all combined information for a formula or cask.
type Package struct {
	Name              string // Used as a unique key
	Aliases           []string
	Tap               string
	Version           string
	Revision          int
	InstalledVersion  string
	InstalledRevision int
	Desc              string
	Homepage          string
	License           string
	Dependencies      []string
	BuildDependencies []string
	Dependents        []string
	Conflicts         []string
	Installs90d       int
	AutoUpdate        bool
	IsCask            bool
	InstallStatus     InstallStatus
	UpdateStatus      UpdateStatus
	DeprecationStatus DeprecationStatus
	DeprecationDate   string
	DeprecationReason string
	Replacement       string
	Caveats           string
	ServiceStatus     string // Empty if package has no brew service
	Size              int64  // Size in kbs
	FormattedSize     string // Formated size like 24.5MB, 230KB
	InstallSupported  bool   // Whether installing the package is supported in taproom
	InstalledDate     string
}

const (
	formulaSymbol = ""
	caskSymbol    = ""
)

const (
	statusDisabled       = "Disabled"
	statusDeprecated     = "Deprecated"
	statusPinned         = "Pinned"
	statusOutdated       = "Outdated"
	statusInstalledAsDep = "Installed (Dep)"
	statusInstalled      = "Installed"
	statusUninstalled    = "Uninstalled"
)

func (pkg *Package) Symbol() string {
	if pkg.IsCask {
		return caskSymbol
	} else {
		return formulaSymbol
	}
}

// / A simplified status string for display
func (pkg *Package) DisplayStatus() string {
	if pkg.DeprecationStatus == Deleted {
		return statusDisabled
	} else if pkg.DeprecationStatus == Deprecated {
		return statusDeprecated
	} else if pkg.UpdateStatus == Pinned {
		return statusPinned
	} else if pkg.UpdateStatus == Outdated {
		return statusOutdated
	} else if pkg.InstallStatus == InstalledDep {
		return statusInstalledAsDep
	} else if pkg.InstallStatus == ExplicitlyInstalled {
		return statusInstalled
	} else {
		return statusUninstalled
	}
}

func (pkg *Package) BrewUrl() string {
	if pkg.IsCask {
		return fmt.Sprintf("https://formulae.brew.sh/cask/%s", pkg.Name)
	} else {
		return fmt.Sprintf("https://formulae.brew.sh/formula/%s", pkg.Name)
	}
}

func (pkg *Package) versionWithRev() string {
	if pkg.Revision > 0 {
		return fmt.Sprintf("%s_%d", pkg.Version, pkg.Revision)
	} else {
		return pkg.Version
	}
}

func (pkg *Package) installedVersionWithRev() string {
	if pkg.InstalledRevision > 0 {
		return fmt.Sprintf("%s_%d", pkg.InstalledVersion, pkg.InstalledRevision)
	} else {
		return pkg.InstalledVersion
	}
}

func (pkg *Package) ShortVersion() string {
	switch pkg.UpdateStatus {
	case Outdated:
		return fmt.Sprintf("%s (New)", pkg.versionWithRev())
	case Pinned:
		return fmt.Sprintf("%s (Pin)", pkg.installedVersionWithRev())
	default:
		return pkg.versionWithRev()
	}
}

func (pkg *Package) LongVersion() string {
	switch pkg.UpdateStatus {
	case Outdated:
		return fmt.Sprintf("%s -> %s", pkg.installedVersionWithRev(), pkg.versionWithRev())
	case Pinned:
		return fmt.Sprintf("%s (Pinned)", pkg.installedVersionWithRev())
	default:
		return pkg.versionWithRev()
	}
}

func (pkg *Package) MarkInstalled() {
	pkg.InstallStatus = ExplicitlyInstalled
	pkg.UpdateStatus = UpToDate
	pkg.InstalledVersion = pkg.Version
	pkg.InstalledRevision = pkg.Revision
	pkg.InstalledDate = time.Now().Format(time.DateOnly)
}

func (pkg *Package) MarkInstalledAsDep() {
	pkg.MarkInstalled()
	pkg.InstallStatus = InstalledDep
}

func (pkg *Package) MarkUpgraded() {
	pkg.UpdateStatus = UpToDate
	pkg.InstalledVersion = pkg.Version
	pkg.InstalledRevision = pkg.Revision
	pkg.InstalledDate = time.Now().Format(time.DateOnly)
}

func (pkg *Package) HasService() bool {
	return pkg.ServiceStatus != ""
}

func (pkg *Package) IsServiceStarted() bool {
	return pkg.ServiceStatus == "started"
}

func (pkg *Package) MarkUninstalled() {
	pkg.InstallStatus = Uninstalled
	pkg.InstalledVersion = ""
	pkg.InstalledRevision = 0
	pkg.InstalledDate = ""
	pkg.ServiceStatus = ""
	pkg.UpdateStatus = NotApplicable
}

func (pkg *Package) MarkPinned() {
	pkg.UpdateStatus = Pinned
}

func (pkg *Package) MarkUnpinned() {
	if pkg.InstalledVersion != pkg.Version || pkg.InstalledRevision < pkg.Revision {
		pkg.UpdateStatus = Outdated
	} else {
		pkg.UpdateStatus = UpToDate
	}
}
