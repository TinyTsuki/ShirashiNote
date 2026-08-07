// region 构建与发布元信息
package meta

import "strings"

const (
	GroupID      = "vanilla.xin"
	ArtifactID   = "Shirashi"
	Developer    = "Tsuki Maaii"
	Organization = "Vanilla Xin"
	AppName      = "白芷笺"
)

var (
	Version   = "0.1.1"
	BuildDate = "dev"
)

type BuildInfo struct {
	Version        string
	BuildDate      string
	DisplayVersion string
	WindowTitle    string
}

func CurrentBuild() BuildInfo {
	version := strings.TrimSpace(Version)
	if version == "" {
		version = "0.0.0"
	}
	date := strings.TrimSpace(BuildDate)
	if date == "" {
		date = "dev"
	}
	display := version + "-" + date
	return BuildInfo{
		Version:        version,
		BuildDate:      date,
		DisplayVersion: display,
		WindowTitle:    "白芷笺·ShirashiNote " + display,
	}
}

// endregion 构建与发布元信息
