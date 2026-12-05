package javascript


// The archive format.
//
// Without it, the asset's extension gives the format. When several assets fit a platform, pnpm takes the one in this format.
// Experimental.
type PnpmWorkspaceYamlSchemaGhReleaseToolsFormat string

const (
	// tar.gz.
	// Experimental.
	PnpmWorkspaceYamlSchemaGhReleaseToolsFormat_TAR_PERIOD_GZ PnpmWorkspaceYamlSchemaGhReleaseToolsFormat = "TAR_PERIOD_GZ"
	// tar.xz.
	// Experimental.
	PnpmWorkspaceYamlSchemaGhReleaseToolsFormat_TAR_PERIOD_XZ PnpmWorkspaceYamlSchemaGhReleaseToolsFormat = "TAR_PERIOD_XZ"
	// zip.
	// Experimental.
	PnpmWorkspaceYamlSchemaGhReleaseToolsFormat_ZIP PnpmWorkspaceYamlSchemaGhReleaseToolsFormat = "ZIP"
	// gz.
	// Experimental.
	PnpmWorkspaceYamlSchemaGhReleaseToolsFormat_GZ PnpmWorkspaceYamlSchemaGhReleaseToolsFormat = "GZ"
	// raw.
	// Experimental.
	PnpmWorkspaceYamlSchemaGhReleaseToolsFormat_RAW PnpmWorkspaceYamlSchemaGhReleaseToolsFormat = "RAW"
)

