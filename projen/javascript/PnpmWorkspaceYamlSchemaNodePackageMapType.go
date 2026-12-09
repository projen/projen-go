package javascript


// Controls how node_modules/.package-map.json is generated. standard - only declared dependencies are available through the package map. loose - also maps packages that are reachable through the installed node_modules layout, which can allow undeclared hoisted dependencies to resolve. Deprecated since pnpm v12.13.0: use nodePackageMap.type instead; nodePackageMap wins when both are set in the same place. pnpm 13 will not read this setting; pnpm v12.28.0 warns when it is set.
// Experimental.
type PnpmWorkspaceYamlSchemaNodePackageMapType string

const (
	// standard.
	// Experimental.
	PnpmWorkspaceYamlSchemaNodePackageMapType_STANDARD PnpmWorkspaceYamlSchemaNodePackageMapType = "STANDARD"
	// loose.
	// Experimental.
	PnpmWorkspaceYamlSchemaNodePackageMapType_LOOSE PnpmWorkspaceYamlSchemaNodePackageMapType = "LOOSE"
)

