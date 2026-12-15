package complete

// TopLevelCommandNames lists aws-guard commands available for tab completion.
// Keep in sync with cli.DispatchCommandNames (see cli/complete_sync_test.go).
func TopLevelCommandNames() []string {
	return []string{
		"init",
		"allow",
		"revoke",
		"policy",
		"config",
		"grants",
		"recover",
		"migrate",
		"install",
		"update",
		"upgrade",
		"uninstall",
		"off",
		"on",
		"disable",
		"enable",
		"shell",
		"help",
		"version",
	}
}
