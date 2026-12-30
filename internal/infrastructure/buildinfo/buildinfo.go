package buildinfo

// These values are overridden by the release build through -ldflags.
var (
	Version   = "0.1.0-dev"
	Commit    = "unknown"
	BuildTime = ""
)
