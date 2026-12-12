package install

// UninstallOptions configures aws-guard uninstall.
type UninstallOptions struct {
	Env        []string
	Prefix     string
	Home       string
	Executable string
	Purge      bool
}

// UninstallPreview describes what uninstall would change before confirmation.
type UninstallPreview struct {
	Prefix         string
	StartupChanges []string
	Purge          bool
}
