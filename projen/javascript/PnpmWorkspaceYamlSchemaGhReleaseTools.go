package javascript


// Experimental.
type PnpmWorkspaceYamlSchemaGhReleaseTools struct {
	// false keeps asset as written.
	//
	// Otherwise, when format is set, pnpm appends it to an asset name that has no archive extension.
	// Experimental.
	AppendExt *bool `field:"optional" json:"appendExt" yaml:"appendExt"`
	// The template of the asset's file name.
	//
	// Without it, pnpm picks the asset by its name.
	// Experimental.
	Asset *string `field:"optional" json:"asset" yaml:"asset"`
	// false keeps the names of a Windows asset and its programs as written.
	//
	// Otherwise pnpm appends .exe to one that has no extension.
	// Experimental.
	CompleteWindowsExt *bool `field:"optional" json:"completeWindowsExt" yaml:"completeWindowsExt"`
	// The tool's commands.
	//
	// Each has a name, and a src template when its program is not at the top of the archive under that name. Without files, the command is the dependency's alias, and pnpm downloads each archive to find its program.
	// Experimental.
	Files *[]*PnpmWorkspaceYamlSchemaGhReleaseToolsFiles `field:"optional" json:"files" yaml:"files"`
	// The archive format.
	//
	// Without it, the asset's extension gives the format. When several assets fit a platform, pnpm takes the one in this format.
	// Experimental.
	Format PnpmWorkspaceYamlSchemaGhReleaseToolsFormat `field:"optional" json:"format" yaml:"format"`
	// The other fields for single platforms.
	//
	// An item applies to the platforms its goos and goarch name. The first item that applies is used.
	// Experimental.
	Overrides *[]*PnpmWorkspaceYamlSchemaGhReleaseToolsOverrides `field:"optional" json:"overrides" yaml:"overrides"`
	// What {{.OS}} and {{.Arch}} render in place of linux, darwin, windows, amd64, and arm64.
	// Experimental.
	Replacements *map[string]*string `field:"optional" json:"replacements" yaml:"replacements"`
	// The platforms the tool is installed on: operating systems, architectures, <system>/<architecture> pairs, or all.
	// Experimental.
	SupportedEnvs *[]*string `field:"optional" json:"supportedEnvs" yaml:"supportedEnvs"`
	// What a release tag has before its version, such as widget- for widget-1.2.3. pnpm skips the tags without it.
	// Experimental.
	VersionPrefix *string `field:"optional" json:"versionPrefix" yaml:"versionPrefix"`
}

