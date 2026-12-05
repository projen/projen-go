package javascript


// Experimental.
type PnpmWorkspaceYamlSchemaGhReleaseToolsOverrides struct {
	// Experimental.
	AppendExt *bool `field:"optional" json:"appendExt" yaml:"appendExt"`
	// Experimental.
	Asset *string `field:"optional" json:"asset" yaml:"asset"`
	// Experimental.
	CompleteWindowsExt *bool `field:"optional" json:"completeWindowsExt" yaml:"completeWindowsExt"`
	// Experimental.
	Files *[]*PnpmWorkspaceYamlSchemaGhReleaseToolsOverridesFiles `field:"optional" json:"files" yaml:"files"`
	// Experimental.
	Format PnpmWorkspaceYamlSchemaGhReleaseToolsOverridesFormat `field:"optional" json:"format" yaml:"format"`
	// The architecture the override applies to.
	// Experimental.
	Goarch PnpmWorkspaceYamlSchemaGhReleaseToolsOverridesGoarch `field:"optional" json:"goarch" yaml:"goarch"`
	// The operating system the override applies to.
	// Experimental.
	Goos PnpmWorkspaceYamlSchemaGhReleaseToolsOverridesGoos `field:"optional" json:"goos" yaml:"goos"`
	// Experimental.
	Replacements *map[string]*string `field:"optional" json:"replacements" yaml:"replacements"`
	// Experimental.
	SupportedEnvs *[]*string `field:"optional" json:"supportedEnvs" yaml:"supportedEnvs"`
	// Experimental.
	VersionPrefix *string `field:"optional" json:"versionPrefix" yaml:"versionPrefix"`
}

