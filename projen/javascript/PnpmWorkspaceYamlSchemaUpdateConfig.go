package javascript


// Deprecated: pnpm 13 will not read this setting;
//
// use update.ignoreDeps instead. pnpm v12.28.0 warns when it is set.
// Experimental.
type PnpmWorkspaceYamlSchemaUpdateConfig struct {
	// A list of packages that should be ignored when running "pnpm outdated" or "pnpm update --latest".
	// Experimental.
	IgnoreDependencies *[]*string `field:"optional" json:"ignoreDependencies" yaml:"ignoreDependencies"`
}

