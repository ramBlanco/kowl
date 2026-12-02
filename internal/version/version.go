// Package version contains the application version shared by the CLI and TUI.
package version

// Value can be set at build time with -ldflags. It remains "dev" for local
// builds that do not provide release metadata.
var Value = "dev"
