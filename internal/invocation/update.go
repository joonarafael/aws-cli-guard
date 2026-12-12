package invocation

const commandUpdate = "update"

// UpdateDisposition is how an aws update invocation is treated.
type UpdateDisposition int

const (
	// UpdateOrdinary follows the guarded path, including a failed parse.
	UpdateOrdinary UpdateDisposition = iota
	// UpdateRecognized is aws update plus known globals only.
	// The caller loads policy and applies [cli_update].
	UpdateRecognized
	// UpdateAmbiguous is an aws update form this build does not recognize.
	// The caller cancels before loading policy files.
	UpdateAmbiguous
)

// ClassifyUpdate reports whether args is a recognized aws update, an unrecognized
// aws update shape, or an ordinary command.
// A failed parse is UpdateOrdinary so the existing cancellation path stays in place.
// aws update is recognized when every other argument is a known global.
// Any other aws update shape is UpdateAmbiguous.
func ClassifyUpdate(args []string) UpdateDisposition {
	inv := Parse(args)
	if !inv.OK {
		return UpdateOrdinary
	}

	if cliUpdateRecognized(args) {
		return UpdateRecognized
	}

	if inv.Command == commandUpdate {
		return UpdateAmbiguous
	}

	return UpdateOrdinary
}
