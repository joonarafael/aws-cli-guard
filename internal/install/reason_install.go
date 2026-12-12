package install

import "errors"

func reasonInstall(err error) string {
	switch {
	case errors.Is(err, ErrHomeUnset):
		return reasonHomeUnset
	case errors.Is(err, ErrPrefixInvalid):
		return reasonPrefixInvalid
	case errors.Is(err, ErrPathOccupied):
		return reasonPathOccupied
	case errors.Is(err, ErrPrefixNotDirectory):
		return reasonPrefixNotDirectory
	case errors.Is(err, ErrSiblingMissing):
		return reasonSiblingMissing
	case errors.Is(err, ErrRealAWSNotFound):
		return reasonRealAWSNotFound
	case errors.Is(err, ErrRealAWSInPrefix):
		return reasonRealAWSInPrefix
	case errors.Is(err, ErrResolveExecutable):
		return reasonResolveExecutable
	case errors.Is(err, ErrPlatformUnsupported):
		return reasonPlatformUnsupported
	case errors.Is(err, ErrNotInstalled):
		return reasonNotInstalled
	case errors.Is(err, ErrNotOurInstallation):
		return reasonNotOurInstallation
	case errors.Is(err, ErrDisableLayout):
		return reasonDisableLayout
	case errors.Is(err, ErrManifestInvalid):
		return reasonManifestInvalid
	case errors.Is(err, ErrUpgradePartial):
		return reasonUpgradePartial
	case errors.Is(err, ErrUninstallAbsent):
		return reasonUninstallAbsent
	case errors.Is(err, ErrUninstallPartial):
		return reasonUninstallPartial
	case errors.Is(err, ErrShellBlockUnrecognized):
		return reasonShellBlockUnrecognized
	default:
		if purge, ok := errors.AsType[*PurgeLayoutError](err); ok {
			return purgeStoreReason(purge.Store)
		}

		return reasonInstallFailed
	}
}
