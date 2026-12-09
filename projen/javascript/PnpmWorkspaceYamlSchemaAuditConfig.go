package javascript


// Configures pnpm audit.
//
// Deprecated: pnpm 13 will not read this setting; use audit instead. pnpm v12.28.0 warns when it is set.
// Experimental.
type PnpmWorkspaceYamlSchemaAuditConfig struct {
	// A list of CVE IDs that will be ignored by "pnpm audit".
	// Experimental.
	IgnoreCves *[]*string `field:"optional" json:"ignoreCves" yaml:"ignoreCves"`
	// A list of GHSA Codes that will be ignored by "pnpm audit".
	// Experimental.
	IgnoreGhsas *[]*string `field:"optional" json:"ignoreGhsas" yaml:"ignoreGhsas"`
}

