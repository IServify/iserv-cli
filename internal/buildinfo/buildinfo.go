// Package buildinfo exposes version, commit, and build timestamp metadata
// injected via -ldflags or discovered from Go module build info.
package buildinfo

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// Build-time metadata populated via -ldflags during release builds.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info describes the compiled binary version and runtime toolchain.
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	Date      string `json:"date"`
	GoVersion string `json:"go_version"`
	Platform  string `json:"platform"`
}

// Current returns effective build metadata, falling back to [debug.ReadBuildInfo]
// when compiled with go install without explicit -ldflags.
func Current() Info {
	ver, commit, date := Version, Commit, Date
	if bi, ok := debug.ReadBuildInfo(); ok && bi != nil {
		if ver == "dev" && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			ver = bi.Main.Version
		}
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				if commit == "none" && len(s.Value) >= 7 {
					commit = s.Value[:7]
				}
			case "vcs.time":
				if date == "unknown" && s.Value != "" {
					date = s.Value
				}
			}
		}
	}
	return Info{
		Version:   ver,
		Commit:    commit,
		Date:      date,
		GoVersion: runtime.Version(),
		Platform:  runtime.GOOS + "/" + runtime.GOARCH,
	}
}

// String formats Info as a concise single-line version banner.
func (i Info) String() string {
	return fmt.Sprintf("iserv-cli %s (commit %s, built %s, %s %s)", i.Version, i.Commit, i.Date, i.GoVersion, i.Platform)
}
