package javascript

import (
	"time"
)

// Options for `PnpmWorkspaceYaml`.
// See: https://pnpm.io/pnpm-workspace_yaml
//
// Experimental.
type PnpmWorkspaceYamlOptions struct {
	// Sets the default for pnpm publish --access.
	//
	// When set, it takes precedence over publishConfig.access. Configure it in pnpm-workspace.yaml or the global config.yaml, or with PNPM_CONFIG_ACCESS. Read from configuration since pnpm v12.23.0.
	// Experimental.
	Access PnpmWorkspaceYamlSchemaAccess `field:"optional" json:"access" yaml:"access"`
	// When true, every peer dependency of a dependency also makes the matching.
	// Experimental.
	AddMissingPeerTypes *bool `field:"optional" json:"addMissingPeerTypes" yaml:"addMissingPeerTypes"`
	// A map of package matchers to explicitly allow (`true`) or disallow (`false`) script execution.
	//
	// This field replaces `onlyBuiltDependencies` and `ignoredBuiltDependencies` (which are also deprecated by this new setting), providing a single source of truth.
	// Experimental.
	AllowBuilds interface{} `field:"optional" json:"allowBuilds" yaml:"allowBuilds"`
	// A list of deprecated versions that the warnings are suppressed.
	// Experimental.
	AllowedDeprecatedVersions *map[string]*string `field:"optional" json:"allowedDeprecatedVersions" yaml:"allowedDeprecatedVersions"`
	// When true, installation won't fail if some of the patches from the "patchedDependencies" field were not applied.
	// Experimental.
	AllowNonAppliedPatches *bool `field:"optional" json:"allowNonAppliedPatches" yaml:"allowNonAppliedPatches"`
	// When true, installation won't fail if some of the patches from the "patchedDependencies" field were not applied.
	//
	// (Previously named "allowNonAppliedPatches").
	// Experimental.
	AllowUnusedPatches *bool `field:"optional" json:"allowUnusedPatches" yaml:"allowUnusedPatches"`
	// Experimental.
	Audit *PnpmWorkspaceYamlSchemaAudit `field:"optional" json:"audit" yaml:"audit"`
	// Configures pnpm audit.
	//
	// Deprecated: pnpm 13 will not read this setting; use audit instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	AuditConfig *PnpmWorkspaceYamlSchemaAuditConfig `field:"optional" json:"auditConfig" yaml:"auditConfig"`
	// Controls the level of issues reported by `pnpm audit`.
	//
	// When set to 'low', all vulnerabilities are reported. When set to 'moderate', 'high', or 'critical', only vulnerabilities with that severity or higher are reported. Deprecated: pnpm 13 will not read this setting; use audit.level instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	AuditLevel PnpmWorkspaceYamlSchemaAuditLevel `field:"optional" json:"auditLevel" yaml:"auditLevel"`
	// When set to true, pnpm install and pnpm add deduplicate compatible dependency versions during installation.
	//
	// If a dependency appears at multiple versions and one version satisfies every range in the workspace, pnpm picks that version for all of them. Frozen installs (--frozen-lockfile) leave the lockfile unchanged; deduplication only runs when the lockfile is being written. Added in pnpm v12.6.0.
	// Experimental.
	AutoDedupe *bool `field:"optional" json:"autoDedupe" yaml:"autoDedupe"`
	// When true, any missing non-optional peer dependencies are automatically installed.
	// Experimental.
	AutoInstallPeers *bool `field:"optional" json:"autoInstallPeers" yaml:"autoInstallPeers"`
	// When set to true, pnpm joins conflicting peer dependency ranges with || and installs the highest version that satisfies any of them.
	//
	// For example, if one dependency requires react@^16.0.0 and another requires react@^17.0.0, pnpm installs the highest react@17. Only semver ranges can be joined; conflicting paths, aliases, or tags leave the peer dependency missing, and identical non-semver specifiers are preserved.
	// Experimental.
	AutoInstallPeersFromHighestMatch *bool `field:"optional" json:"autoInstallPeersFromHighestMatch" yaml:"autoInstallPeersFromHighestMatch"`
	// When set to true, it prevents the resolution of exotic protocols (like git+ssh: or direct https: tarballs) in transitive dependencies.
	//
	// Only direct dependencies are allowed to use exotic sources.
	// Experimental.
	BlockExoticSubdeps *bool `field:"optional" json:"blockExoticSubdeps" yaml:"blockExoticSubdeps"`
	// Sets the release-age and trust policy pnpm applies when installing config dependencies and the pnpm version pinned by the packageManager field, before the regular configuration is loaded.
	//
	// Added in pnpm v12.15.0.
	// Experimental.
	BootConfig *PnpmWorkspaceYamlSchemaBootConfig `field:"optional" json:"bootConfig" yaml:"bootConfig"`
	// The Certificate Authority signing certificate that is trusted for SSL connections to the registry.
	// Experimental.
	Ca *string `field:"optional" json:"ca" yaml:"ca"`
	// The location of the cache (package metadata and dlx).
	// Experimental.
	CacheDir *string `field:"optional" json:"cacheDir" yaml:"cacheDir"`
	// A path to a file containing one or multiple Certificate Authority signing certificates.
	// Experimental.
	Cafile *string `field:"optional" json:"cafile" yaml:"cafile"`
	// Cargo (Rust) dependencies support: when enabled, `pnpm install` resolves and installs the workspace's Cargo dependencies next to the npm packages.
	//
	// Multi-ecosystem support is experimental. Added in: v12.4.0 (pnpm v12 only).
	// Experimental.
	Cargo *PnpmWorkspaceYamlSchemaCargo `field:"optional" json:"cargo" yaml:"cargo"`
	// Define dependency version ranges as reusable constants, for later reference in package.json files. This (singular) field creates a catalog named default. The packages may also be nested under catalog.entries to configure cleanup and pnpm add behavior alongside them; without entries, a key named unused refers to a package.
	// Experimental.
	Catalog interface{} `field:"optional" json:"catalog" yaml:"catalog"`
	// Controlling if and how dependencies are added to the default catalog.
	//
	// When the catalog field uses the object form and sets catalog.mode, catalog.mode wins.
	// Experimental.
	CatalogMode PnpmWorkspaceYamlSchemaCatalogMode `field:"optional" json:"catalogMode" yaml:"catalogMode"`
	// When set to true, pnpm will remove unused catalog entries during installation.
	//
	// `cleanupUnusedCatalogs` is the deprecated spelling of this setting and continues to work; when both are set, `catalogPrune` wins. When the catalog field uses the object form and sets catalog.unused, catalog.unused wins over this setting. Deprecated: pnpm 13 will not read this setting; use catalog.unused instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	CatalogPrune *bool `field:"optional" json:"catalogPrune" yaml:"catalogPrune"`
	// Define arbitrarily named catalogs.
	// Experimental.
	Catalogs *map[string]*map[string]*string `field:"optional" json:"catalogs" yaml:"catalogs"`
	// A client certificate to pass when accessing the registry.
	// Experimental.
	Cert *string `field:"optional" json:"cert" yaml:"cert"`
	// Glob patterns of changed files to ignore when filtering for the projects changed since a commit or branch.
	// Experimental.
	ChangedFilesIgnorePattern *[]*string `field:"optional" json:"changedFilesIgnorePattern" yaml:"changedFilesIgnorePattern"`
	// The maximum number of child processes to allocate simultaneously to build node_modules.
	// Experimental.
	ChildConcurrency *float64 `field:"optional" json:"childConcurrency" yaml:"childConcurrency"`
	// Explicitly tells pnpm whether the current environment is a Continuous Integration system, overriding pnpm's automatic CI detection.
	//
	// Added in pnpm v10.12.1.
	// Experimental.
	Ci *bool `field:"optional" json:"ci" yaml:"ci"`
	// When set to `true`, pnpm will remove unused catalog entries during installation.
	//
	// Deprecated: pnpm 13 will not read this setting; use catalog.unused instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	CleanupUnusedCatalogs *bool `field:"optional" json:"cleanupUnusedCatalogs" yaml:"cleanupUnusedCatalogs"`
	// Controls colors in the output.
	// Experimental.
	Color PnpmWorkspaceYamlSchemaColor `field:"optional" json:"color" yaml:"color"`
	// Machine-wide concurrency limits for named groups of tasks (assigned via `tasks.<name>.concurrencyGroup`). At most the given number of tasks in a group run at once across pnpm processes sharing the same stateDir, including pnpm pipeline. A missing or zero group limit does not restrict execution. Added in pnpm v12.5.0.
	// Experimental.
	ConcurrencyGroups *map[string]*float64 `field:"optional" json:"concurrencyGroups" yaml:"concurrencyGroups"`
	// Config dependencies allow you to share and centralize configuration files, settings, and hooks across multiple projects.
	//
	// They are installed before all regular dependencies ('dependencies', 'devDependencies', 'optionalDependencies'), making them ideal for setting up custom hooks, patches, and catalog entries.
	// Experimental.
	ConfigDependencies interface{} `field:"optional" json:"configDependencies" yaml:"configDependencies"`
	// Controls whether pnpm asks for confirmation before removing and reinstalling a modules directory that is incompatible with the current install settings.
	//
	// Confirmation is disabled in CI. Supported by pnpm v11.
	// Experimental.
	ConfirmModulesPurge *bool `field:"optional" json:"confirmModulesPurge" yaml:"confirmModulesPurge"`
	// If set to true, all build scripts (e.g. preinstall, install, postinstall) from dependencies will run automatically, without requiring approval.
	// Experimental.
	DangerouslyAllowAllBuilds *bool `field:"optional" json:"dangerouslyAllowAllBuilds" yaml:"dangerouslyAllowAllBuilds"`
	// When set to true, dependencies that are already symlinked to the root node_modules directory of the workspace will not be symlinked to subproject node_modules directories.
	// Experimental.
	DedupeDirectDeps *bool `field:"optional" json:"dedupeDirectDeps" yaml:"dedupeDirectDeps"`
	// When this setting is enabled, dependencies that are injected will be symlinked from the workspace whenever possible.
	// Experimental.
	DedupeInjectedDeps *bool `field:"optional" json:"dedupeInjectedDeps" yaml:"dedupeInjectedDeps"`
	// When this setting is set to true, packages with peer dependencies will be deduplicated after peers resolution.
	//
	// Deprecated: pnpm 13 will not read this setting; pnpm v12.28.0 warns when it is set and names what to use instead.
	// Experimental.
	DedupePeerDependents *bool `field:"optional" json:"dedupePeerDependents" yaml:"dedupePeerDependents"`
	// When enabled, peer dependency suffixes use version-only identifiers (`name@version`) instead of full dep paths, eliminating nested suffixes like `(foo@1.0.0(bar@2.0.0))`. This dramatically reduces the number of package instances in projects with many recursive peer dependencies. Deprecated: pnpm 13 will not read this setting; pnpm v12.28.0 warns when it is set and names what to use instead.
	// Experimental.
	DedupePeers *bool `field:"optional" json:"dedupePeers" yaml:"dedupePeers"`
	// When deploying a package or installing a local package, all files of the package are copied.
	// Experimental.
	DeployAllFiles *bool `field:"optional" json:"deployAllFiles" yaml:"deployAllFiles"`
	// When set to true, installation will fail if the workspace has cycles.
	// Experimental.
	DisallowWorkspaceCycles *bool `field:"optional" json:"disallowWorkspaceCycles" yaml:"disallowWorkspaceCycles"`
	// The time in minutes after which dlx cache expires.
	// Experimental.
	DlxCacheMaxAge *float64 `field:"optional" json:"dlxCacheMaxAge" yaml:"dlxCacheMaxAge"`
	// UNDOCUMENTED.
	//
	// When `true`, `pnpm publish` writes the README file's content into the published package.json (the `readme` field), so registries such as npmjs.com render the package's README. Added in pnpm 6.28.0; pnpm does not embed the README unless this is enabled. It also won't override a `readme` field already set in the package.json
	// Experimental.
	EmbedReadme *bool `field:"optional" json:"embedReadme" yaml:"embedReadme"`
	// When enabled, node_modules contains only symlinks to a central virtual store, rather than to node_modules/.pnpm. Deprecated: pnpm 13 will not read this setting; use virtualStoreType: global instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	EnableGlobalVirtualStore *bool `field:"optional" json:"enableGlobalVirtualStore" yaml:"enableGlobalVirtualStore"`
	// When false, pnpm will not write any files to the modules directory (node_modules).
	// Experimental.
	EnableModulesDir *bool `field:"optional" json:"enableModulesDir" yaml:"enableModulesDir"`
	// When true, pnpm will run any pre/post scripts automatically.
	// Experimental.
	EnablePrePostScripts *bool `field:"optional" json:"enablePrePostScripts" yaml:"enablePrePostScripts"`
	// If this is enabled, pnpm will not install any package that claims to not be compatible with the current Node version.
	// Experimental.
	EngineStrict *bool `field:"optional" json:"engineStrict" yaml:"engineStrict"`
	// Experimental.
	ExecutionEnv *PnpmWorkspaceYamlSchemaExecutionEnv `field:"optional" json:"executionEnv" yaml:"executionEnv"`
	// When false, the NODE_PATH environment variable is not set in the command shims.
	// Experimental.
	ExtendNodePath *bool `field:"optional" json:"extendNodePath" yaml:"extendNodePath"`
	// If true, pnpm will fail if no packages match the filter.
	// Experimental.
	FailIfNoMatch *bool `field:"optional" json:"failIfNoMatch" yaml:"failIfNoMatch"`
	// A warning message is displayed if the download speed of a tarball from the registry falls below the specified threshold (in KiB/s).
	//
	// Added in pnpm v10.18.0.
	// Experimental.
	FetchMinSpeedKiBps *float64 `field:"optional" json:"fetchMinSpeedKiBps" yaml:"fetchMinSpeedKiBps"`
	// How many times to retry if pnpm fails to fetch from the registry.
	// Experimental.
	FetchRetries *float64 `field:"optional" json:"fetchRetries" yaml:"fetchRetries"`
	// The exponential factor for retry backoff.
	// Experimental.
	FetchRetryFactor *float64 `field:"optional" json:"fetchRetryFactor" yaml:"fetchRetryFactor"`
	// The maximum fallback timeout to ensure the retry factor does not make requests too long.
	// Experimental.
	FetchRetryMaxtimeout *float64 `field:"optional" json:"fetchRetryMaxtimeout" yaml:"fetchRetryMaxtimeout"`
	// The minimum (base) timeout for retrying requests.
	// Experimental.
	FetchRetryMintimeout *float64 `field:"optional" json:"fetchRetryMintimeout" yaml:"fetchRetryMintimeout"`
	// The maximum amount of time to wait for HTTP requests to complete.
	// Experimental.
	FetchTimeout *float64 `field:"optional" json:"fetchTimeout" yaml:"fetchTimeout"`
	// A warning message is displayed if a metadata request to the registry takes longer than the specified threshold (in milliseconds).
	//
	// Added in pnpm v10.18.0.
	// Experimental.
	FetchWarnTimeoutMs *float64 `field:"optional" json:"fetchWarnTimeoutMs" yaml:"fetchWarnTimeoutMs"`
	// When true, pnpm install --force also installs optional dependencies whose os, cpu, or libc do not match the host.
	//
	// When false, --force refetches every package but still skips optional dependencies built for other platforms. pnpm v11 behaved as if this setting were true; prefer supportedArchitectures to install optional dependencies for other platforms on purpose. Added in pnpm v12.7.0.
	// Experimental.
	ForceIgnoresPlatform *bool `field:"optional" json:"forceIgnoresPlatform" yaml:"forceIgnoresPlatform"`
	// By default, pnpm deploy will try creating a dedicated lockfile from a shared lockfile for deployment.
	//
	// If this setting is set to true, the legacy deploy behavior will be used.
	// Experimental.
	ForceLegacyDeploy *bool `field:"optional" json:"forceLegacyDeploy" yaml:"forceLegacyDeploy"`
	// When true, installation fails if the lockfile is missing or needs to be updated.
	// Experimental.
	FrozenLockfile *bool `field:"optional" json:"frozenLockfile" yaml:"frozenLockfile"`
	// Makes pnpm install work against a read-only package store (such as a Nix store or OCI image layer).
	//
	// When enabled, pnpm opens the store's SQLite database in immutable mode and never writes to the store. Works best together with --offline and --frozen-lockfile; incompatible with --force. Added in pnpm v11.7.0.
	// Experimental.
	FrozenStore *bool `field:"optional" json:"frozenStore" yaml:"frozenStore"`
	// Describes the releases of a repository that a gh-release: tool is installed from.
	//
	// Use it when pnpm picks the wrong asset or command, or cannot pick one. Each key is the <owner>/<repository> of the specifier. pnpm ignores this setting in the global configuration file; set it in pnpm-workspace.yaml. Added in pnpm v12.27.0.
	// Experimental.
	GhReleaseTools *map[string]*PnpmWorkspaceYamlSchemaGhReleaseTools `field:"optional" json:"ghReleaseTools" yaml:"ghReleaseTools"`
	// When set to true, the generated lockfile name after installation will be named based on the current branch name to completely avoid merge conflicts.
	// Experimental.
	GitBranchLockfile *bool `field:"optional" json:"gitBranchLockfile" yaml:"gitBranchLockfile"`
	// Check if current branch is your publish branch, clean, and up-to-date with remote.
	// Experimental.
	GitChecks *bool `field:"optional" json:"gitChecks" yaml:"gitChecks"`
	// When fetching dependencies that are Git repositories, if the host is listed in this setting, pnpm will use shallow cloning to fetch only the needed commit, not all the history.
	// Experimental.
	GitShallowHosts *[]*string `field:"optional" json:"gitShallowHosts" yaml:"gitShallowHosts"`
	// Allows to set the target directory for the bin files of globally installed packages.
	// Experimental.
	GlobalBinDir *string `field:"optional" json:"globalBinDir" yaml:"globalBinDir"`
	// Specify a custom directory to store global packages.
	// Experimental.
	GlobalDir *string `field:"optional" json:"globalDir" yaml:"globalDir"`
	// The location of a global pnpmfile.
	//
	// A global pnpmfile is used by all projects during installation.
	// Experimental.
	GlobalPnpmfile *string `field:"optional" json:"globalPnpmfile" yaml:"globalPnpmfile"`
	// Controls which globally installed packages get project-aware shims, which are global commands that run the version specified by the current project instead of the globally installed one.
	//
	// A boolean disables (false) or resets to the defaults (true), while an object maps package names to a policy: "auto" (or true) to switch automatically when publisher-authenticated, "prompt" to confirm on each use, "always" to switch unconditionally, or false to disable. Object entries merge with the built-in defaults ({"node": "auto", "deno": "auto", "bun": "auto"}). Added in pnpm v12.0.0-rc.2.
	// Experimental.
	GlobalShims interface{} `field:"optional" json:"globalShims" yaml:"globalShims"`
	// When true, all dependencies are hoisted to node_modules/.pnpm/node_modules.
	// Experimental.
	Hoist *bool `field:"optional" json:"hoist" yaml:"hoist"`
	// Added a new hoistingLimits setting for `nodeLinker: hoisted` installs, mirroring yarn's `nmHoistingLimits`.
	//
	// It accepts `none` (the default — hoist as far as possible), workspaces (hoist only as far as each workspace package), or dependencies (hoist only up to each workspace package's direct dependencies).
	// Experimental.
	HoistingLimits PnpmWorkspaceYamlSchemaHoistingLimits `field:"optional" json:"hoistingLimits" yaml:"hoistingLimits"`
	// Tells pnpm which packages should be hoisted to node_modules/.pnpm/node_modules.
	// Experimental.
	HoistPattern *[]*string `field:"optional" json:"hoistPattern" yaml:"hoistPattern"`
	// When true, packages from the workspaces are symlinked to either <workspace_root>/node_modules/.pnpm/node_modules or to <workspace_root>/node_modules depending on other hoisting settings (hoistPattern and publicHoistPattern).
	// Experimental.
	HoistWorkspacePackages *bool `field:"optional" json:"hoistWorkspacePackages" yaml:"hoistWorkspacePackages"`
	// A proxy to use for outgoing HTTP requests.
	//
	// If the HTTP_PROXY or http_proxy environment variables are set, proxy settings will be honored by the underlying request library.
	// Experimental.
	HttpProxy *string `field:"optional" json:"httpProxy" yaml:"httpProxy"`
	// A proxy to use for outgoing HTTPS requests.
	//
	// If the HTTPS_PROXY, https_proxy, HTTP_PROXY or http_proxy environment variables are set, their values will be used instead.
	// Experimental.
	HttpsProxy *string `field:"optional" json:"httpsProxy" yaml:"httpsProxy"`
	// During installation the dependencies of some packages are automatically patched.
	//
	// If you want to disable this, set this config to false.
	// Experimental.
	IgnoreCompatibilityDb *bool `field:"optional" json:"ignoreCompatibilityDb" yaml:"ignoreCompatibilityDb"`
	// A list of package names that should not be built during installation.
	// Experimental.
	IgnoredBuiltDependencies *[]*string `field:"optional" json:"ignoredBuiltDependencies" yaml:"ignoredBuiltDependencies"`
	// Do not execute any scripts of the installed packages.
	//
	// Scripts of the projects are executed.
	// Experimental.
	IgnoreDepScripts *bool `field:"optional" json:"ignoreDepScripts" yaml:"ignoreDepScripts"`
	// A list of optional dependencies that the install should be skipped.
	//
	// Deprecated: pnpm 13 will not read this setting; pnpm v12.28.0 warns when it is set and names what to use instead.
	// Experimental.
	IgnoredOptionalDependencies *[]*string `field:"optional" json:"ignoredOptionalDependencies" yaml:"ignoredOptionalDependencies"`
	// Default is undefined.
	//
	// Errors out when a patch with an exact version or version range fails. Ignores failures from name-only patches. When true, prints a warning instead of failing when any patch cannot be applied. When false, errors out for any patch failure.
	// Default: undefined. Errors out when a patch with an exact version or version range fails. Ignores failures from name-only patches. When true, prints a warning instead of failing when any patch cannot be applied. When false, errors out for any patch failure.
	//
	// Experimental.
	IgnorePatchFailures *bool `field:"optional" json:"ignorePatchFailures" yaml:"ignorePatchFailures"`
	// .pnpmfile.cjs will be ignored. Useful together with --ignore-scripts when you want to make sure that no script gets executed during install.
	// Experimental.
	IgnorePnpmfile *bool `field:"optional" json:"ignorePnpmfile" yaml:"ignorePnpmfile"`
	// Do not execute any scripts defined in the project package.json and its dependencies.
	// Experimental.
	IgnoreScripts *bool `field:"optional" json:"ignoreScripts" yaml:"ignoreScripts"`
	// When set to true, no workspace cycle warnings will be printed.
	// Experimental.
	IgnoreWorkspaceCycles *bool `field:"optional" json:"ignoreWorkspaceCycles" yaml:"ignoreWorkspaceCycles"`
	// Adding a new dependency to the root workspace package fails, unless the --ignore-workspace-root-check or -w flag is used.
	// Experimental.
	IgnoreWorkspaceRootCheck *bool `field:"optional" json:"ignoreWorkspaceRootCheck" yaml:"ignoreWorkspaceRootCheck"`
	// Delegates settings to other YAML files and to config dependencies.
	//
	// Added in pnpm v12.15.0.
	// Experimental.
	Include *map[string]*[]*string `field:"optional" json:"include" yaml:"include"`
	// When executing commands recursively in a workspace, execute them on the root workspace project as well.
	// Experimental.
	IncludeWorkspaceRoot *bool `field:"optional" json:"includeWorkspaceRoot" yaml:"includeWorkspaceRoot"`
	// Enables hard-linking of all local workspace dependencies instead of symlinking them.
	// Experimental.
	InjectWorkspacePackages *bool `field:"optional" json:"injectWorkspacePackages" yaml:"injectWorkspacePackages"`
	// A client key to pass when accessing the registry.
	// Experimental.
	Key *string `field:"optional" json:"key" yaml:"key"`
	// When true, `{<dir>}` filter selectors use the legacy behavior: the selector names a directory and matches every project in the subtree below it.
	//
	// By default `{<dir>}` is matched as a glob pattern, so `{packages/*}` selects the projects one level below packages/ and a `**` reaches deeper. Only applies to user-written selectors; the workspace-root selectors pnpm generates are always matched as globs.
	// Experimental.
	LegacyDirFiltering *bool `field:"optional" json:"legacyDirFiltering" yaml:"legacyDirFiltering"`
	// If this is enabled, locally available packages are linked to node_modules instead of being downloaded from the registry.
	// Experimental.
	LinkWorkspacePackages PnpmWorkspaceYamlSchemaLinkWorkspacePackages `field:"optional" json:"linkWorkspacePackages" yaml:"linkWorkspacePackages"`
	// The IP address of the local interface to use when making connections to the npm registry.
	// Experimental.
	LocalAddress *string `field:"optional" json:"localAddress" yaml:"localAddress"`
	// When set to false, pnpm won't read or generate a pnpm-lock.yaml file.
	// Experimental.
	Lockfile interface{} `field:"optional" json:"lockfile" yaml:"lockfile"`
	// The directory in which pnpm-lock.yaml is written, instead of the directory of pnpm-workspace.yaml. A lockfileDir that points at the default lockfile directory installs the same way as leaving it unset.
	// Experimental.
	LockfileDir *string `field:"optional" json:"lockfileDir" yaml:"lockfileDir"`
	// Add the full URL to the package's tarball to every entry in pnpm-lock.yaml.
	// Experimental.
	LockfileIncludeTarballUrl *bool `field:"optional" json:"lockfileIncludeTarballUrl" yaml:"lockfileIncludeTarballUrl"`
	// Any logs at or higher than the given level will be shown.
	// Experimental.
	Loglevel PnpmWorkspaceYamlSchemaLoglevel `field:"optional" json:"loglevel" yaml:"loglevel"`
	// On macOS, exclude newly created pnpm directories from Time Machine backups by marking them with the com.apple.metadata:com_apple_backup_excludeItem extended attribute. Read from the global configuration file or the PNPM_CONFIG_MACOS_BACKUP_* environment variables; ignored in project pnpm-workspace.yaml files. Added in pnpm v12.6.0.
	// Experimental.
	MacosBackup *PnpmWorkspaceYamlSchemaMacosBackup `field:"optional" json:"macosBackup" yaml:"macosBackup"`
	// When enabled, pnpm will automatically download and run the version of pnpm specified in the packageManager field of package.json.
	// Experimental.
	ManagePackageManagerVersions *bool `field:"optional" json:"managePackageManagerVersions" yaml:"managePackageManagerVersions"`
	// The maximum number of connections to use per origin (protocol/host/port combination).
	// Experimental.
	Maxsockets *float64 `field:"optional" json:"maxsockets" yaml:"maxsockets"`
	// Caps the total number of bytes the files of one package may unpack to.
	//
	// Added in pnpm v12.15.0.
	// Experimental.
	MaxTarballUnpackedSize *float64 `field:"optional" json:"maxTarballUnpackedSize" yaml:"maxTarballUnpackedSize"`
	// This configuration matches the current branch name to determine whether to merge all git branch lockfile files.
	// Experimental.
	MergeGitBranchLockfilesBranchPattern *[]interface{} `field:"optional" json:"mergeGitBranchLockfilesBranchPattern" yaml:"mergeGitBranchLockfilesBranchPattern"`
	// minimumReleaseAge defines the minimum number of minutes that must pass after a version is published before pnpm will install it.
	//
	// This applies to all dependencies, including transitive ones. The age is counted back from referenceTime when that setting is set.
	// Experimental.
	MinimumReleaseAge *float64 `field:"optional" json:"minimumReleaseAge" yaml:"minimumReleaseAge"`
	// If you set `minimumReleaseAge` but need certain dependencies to always install the newest version immediately, you can list them under `minimumReleaseAgeExclude`.
	//
	// A bare name or name pattern (@myorg/*) applies to all versions of the package. Versioned entries (name@1.2.3, or a disjunction name@4.47.0 || 5.102.1) exempt specific versions, and since pnpm v12.26.0 a scoped name pattern with an exact version (@myorg/tool-*@1.2.3) exempts matching packages only at that version.
	// Experimental.
	MinimumReleaseAgeExclude *[]*string `field:"optional" json:"minimumReleaseAgeExclude" yaml:"minimumReleaseAgeExclude"`
	// When set to true, pnpm add, pnpm update, and pnpm remove prune the entries of minimumReleaseAgeExclude in pnpm-workspace.yaml that the freshly written lockfile no longer resolves: a version that is gone is dropped (an entry is removed once none of its versions remain), and an entry for a package that is no longer in the lockfile is removed too. Name patterns (@myorg/*) are always kept.
	// Experimental.
	MinimumReleaseAgeExcludePrune *bool `field:"optional" json:"minimumReleaseAgeExcludePrune" yaml:"minimumReleaseAgeExcludePrune"`
	// When `true`, pnpm skips the `minimumReleaseAge` check for a package whose registry metadata does not include the time field (some private registries and mirrors omit it).
	//
	// Set to `false` to fail resolution in that case instead of installing the package.
	// Experimental.
	MinimumReleaseAgeIgnoreMissingTime *bool `field:"optional" json:"minimumReleaseAgeIgnoreMissingTime" yaml:"minimumReleaseAgeIgnoreMissingTime"`
	// Controls how pnpm behaves when no version of a dependency satisfies the minimumReleaseAge constraint within the requested range.
	//
	// https://pnpm.io/settings#minimumreleaseagestrict
	// Experimental.
	MinimumReleaseAgeStrict *bool `field:"optional" json:"minimumReleaseAgeStrict" yaml:"minimumReleaseAgeStrict"`
	// The time in minutes after which orphan packages from the modules directory should be removed.
	// Experimental.
	ModulesCacheMaxAge *float64 `field:"optional" json:"modulesCacheMaxAge" yaml:"modulesCacheMaxAge"`
	// The directory in which dependencies will be installed (instead of node_modules).
	// Experimental.
	ModulesDir *string `field:"optional" json:"modulesDir" yaml:"modulesDir"`
	// Defines named registry aliases that can be used as a prefix when installing packages, e.g. `pnpm add work:@corp/lib@^2.0.0` resolves `@corp/lib@^2.0.0` against the configured URL. Built-in aliases `gh:` (https://npm.pkg.github.com/) and `npmjs:` (https://registry.npmjs.org/) work without any configuration and can be overridden. An alias must start with a letter and contain only letters, digits, `.`, `_`, and `-`. Added in pnpm 11.1.0. Deprecated: pnpm 13 will not read this setting; declare the registry in registries with a prefix instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	NamedRegistries *map[string]*string `field:"optional" json:"namedRegistries" yaml:"namedRegistries"`
	// Controls the maximum number of HTTP(S) requests to process simultaneously.
	// Experimental.
	NetworkConcurrency *float64 `field:"optional" json:"networkConcurrency" yaml:"networkConcurrency"`
	// A list of dependencies to run builds for.
	// Experimental.
	NeverBuiltDependencies *[]*string `field:"optional" json:"neverBuiltDependencies" yaml:"neverBuiltDependencies"`
	// Configure custom Node.js download mirrors in `pnpm-workspace.yaml`. The keys are release channels (`release`, `rc`, `nightly`, `v8-canary`, etc.) and the values are base URLs.
	// Experimental.
	NodeDownloadMirrors *map[string]*string `field:"optional" json:"nodeDownloadMirrors" yaml:"nodeDownloadMirrors"`
	// When true, pnpm injects the generated node_modules/.package-map.json into pnpm-managed Node.js script environments by adding Node's --experimental-package-map option to NODE_OPTIONS. see https://pnpm.io/settings/node-modules#nodeexperimentalpackagemap. Deprecated since pnpm v12.13.0: use nodePackageMap.mode instead. true is the same as mode: load and false the same as mode: off; nodePackageMap wins when both are set in the same place. pnpm 13 will not read this setting; pnpm v12.28.0 warns when it is set.
	// Experimental.
	NodeExperimentalPackageMap *bool `field:"optional" json:"nodeExperimentalPackageMap" yaml:"nodeExperimentalPackageMap"`
	// Defines what linker should be used for installing Node packages.
	//
	// Scalar values remain supported. The object form selects a linker with type and groups linker-specific options with it: isolated accepts hoist, hoisted accepts hoistingLimits, and loaded accepts excluded. Configuration sources replace the selected linker; options from a higher-priority object override the same options from lower-priority sources. PNPM_CONFIG_NODE_LINKER and --config.node-linker accept the object as JSON.
	// Experimental.
	NodeLinker interface{} `field:"optional" json:"nodeLinker" yaml:"nodeLinker"`
	// Options to pass through to Node.js via the NODE_OPTIONS environment variable.
	// Experimental.
	NodeOptions *string `field:"optional" json:"nodeOptions" yaml:"nodeOptions"`
	// Groups the package-map settings, which control node_modules/.package-map.json during isolated and hoisted installs. Replaces nodeExperimentalPackageMap and nodePackageMapType, which still work; nodePackageMap takes precedence when both are set in the same place. Added in pnpm v12.13.0.
	// Experimental.
	NodePackageMap *PnpmWorkspaceYamlSchemaNodePackageMap `field:"optional" json:"nodePackageMap" yaml:"nodePackageMap"`
	// Controls how node_modules/.package-map.json is generated. standard - only declared dependencies are available through the package map. loose - also maps packages that are reachable through the installed node_modules layout, which can allow undeclared hoisted dependencies to resolve. Deprecated since pnpm v12.13.0: use nodePackageMap.type instead; nodePackageMap wins when both are set in the same place. pnpm 13 will not read this setting; pnpm v12.28.0 warns when it is set.
	// Experimental.
	NodePackageMapType PnpmWorkspaceYamlSchemaNodePackageMapType `field:"optional" json:"nodePackageMapType" yaml:"nodePackageMapType"`
	// The Node.js version to use when checking a package's engines setting.
	// Experimental.
	NodeVersion *string `field:"optional" json:"nodeVersion" yaml:"nodeVersion"`
	// A comma-separated string of domain extensions that a proxy should not be used for, or a boolean.
	//
	// A null value leaves the setting unset. Since pnpm v12.23.0, any other type fails validation.
	// Experimental.
	NoProxy PnpmWorkspaceYamlSchemaNoProxy `field:"optional" json:"noProxy" yaml:"noProxy"`
	// The location of the npm binary that pnpm uses for some actions, like publishing.
	// Experimental.
	NpmPath *string `field:"optional" json:"npmPath" yaml:"npmPath"`
	// The path to a file containing registry authentication tokens.
	//
	// By default, pnpm reads auth tokens from ~/.npmrc as a fallback for registry authentication. Use this setting to point to a different file instead.
	// Experimental.
	NpmrcAuthFile *string `field:"optional" json:"npmrcAuthFile" yaml:"npmrcAuthFile"`
	// A list of package names that are allowed to be executed during installation.
	// Experimental.
	OnlyBuiltDependencies *[]*string `field:"optional" json:"onlyBuiltDependencies" yaml:"onlyBuiltDependencies"`
	// Specifies a JSON file that lists the only packages permitted to run installation scripts during the pnpm install process.
	// Experimental.
	OnlyBuiltDependenciesFile *string `field:"optional" json:"onlyBuiltDependenciesFile" yaml:"onlyBuiltDependenciesFile"`
	// When enabled, a fast check will be performed before proceeding to installation.
	//
	// This way a repeat install or an install on a project with everything up-to-date becomes a lot faster.
	// Experimental.
	OptimisticRepeatInstall *bool `field:"optional" json:"optimisticRepeatInstall" yaml:"optimisticRepeatInstall"`
	// Used to override any dependency in the dependency graph.
	// Experimental.
	Overrides interface{} `field:"optional" json:"overrides" yaml:"overrides"`
	// Per-workspace-project pnpm settings that replace project-specific .npmrc files.
	// Experimental.
	PackageConfigs interface{} `field:"optional" json:"packageConfigs" yaml:"packageConfigs"`
	// Used to extend the existing package definitions with additional information.
	// Experimental.
	PackageExtensions interface{} `field:"optional" json:"packageExtensions" yaml:"packageExtensions"`
	// Controls the way packages are imported from the store (if you want to disable symlinks inside node_modules, then you need to change the nodeLinker setting, not this one).
	// Experimental.
	PackageImportMethod PnpmWorkspaceYamlSchemaPackageImportMethod `field:"optional" json:"packageImportMethod" yaml:"packageImportMethod"`
	// If this setting is disabled, pnpm will not fail if a different package manager is specified in the packageManager field of package.json. When enabled, only the package name is checked (since pnpm v9.2.0), so you can still run any version of pnpm regardless of the version specified in the packageManager field.
	// Experimental.
	PackageManagerStrict *bool `field:"optional" json:"packageManagerStrict" yaml:"packageManagerStrict"`
	// When enabled, pnpm will fail if its version doesn't exactly match the version specified in the packageManager field of package.json.
	// Experimental.
	PackageManagerStrictVersion *bool `field:"optional" json:"packageManagerStrictVersion" yaml:"packageManagerStrictVersion"`
	// Workspace package paths.
	//
	// Glob patterns are supported.
	// Experimental.
	Packages *[]*string `field:"optional" json:"packages" yaml:"packages"`
	// A map of dependencies to patch files, or an object that configures patch rules and unused-patch handling.
	// Experimental.
	PatchedDependencies interface{} `field:"optional" json:"patchedDependencies" yaml:"patchedDependencies"`
	// The generated patch file will be saved to this directory.
	// Experimental.
	PatchesDir *string `field:"optional" json:"patchesDir" yaml:"patchesDir"`
	// Rules for handling peer dependencies.
	//
	// Deprecated: pnpm 13 will not read this setting; pnpm v12.28.0 warns when it is set and names what to use instead.
	// Experimental.
	PeerDependencyRules *PnpmWorkspaceYamlSchemaPeerDependencyRules `field:"optional" json:"peerDependencyRules" yaml:"peerDependencyRules"`
	// Max length of the peer IDs suffix added to dependency keys in the lockfile.
	//
	// If the suffix is longer, it is replaced with a hash.
	// Experimental.
	PeersSuffixMaxLength *float64 `field:"optional" json:"peersSuffixMaxLength" yaml:"peersSuffixMaxLength"`
	// The git ref the affected selection of `pnpm pipeline` resolves its merge base against.
	//
	// Overridden by the `--base <ref>` option.
	// Experimental.
	PipelineBase *string `field:"optional" json:"pipelineBase" yaml:"pipelineBase"`
	// Named sets of task names, keyed by pipeline name, run by `pnpm pipeline [name]`.
	//
	// A pipeline is a set, not a sequence: the order in which its tasks run comes from `tasks.<name>.dependsOn`. The pipeline named `default` runs when no name is given. Added in pnpm v12.4.0 (experimental, pnpm v12 only).
	// Experimental.
	Pipelines *map[string]*[]*string `field:"optional" json:"pipelines" yaml:"pipelines"`
	// Overrides the `onFail` behavior of both the `packageManager` field and `devEngines.packageManager` when the running pnpm version does not match the declared one.
	// Experimental.
	PmOnFail PnpmWorkspaceYamlSchemaPmOnFail `field:"optional" json:"pmOnFail" yaml:"pmOnFail"`
	// The location of the local pnpmfile.
	// Experimental.
	Pnpmfile *string `field:"optional" json:"pnpmfile" yaml:"pnpmfile"`
	// URL of a pnpr server for install acceleration.
	//
	// When set, pnpm install offloads dependency resolution to the remote server: pnpm sends its workspace manifests and registry configuration, the server resolves the dependency graph and returns the lockfile, while tarballs are downloaded directly from their registries. If the server refuses a setting the install uses, or cannot return the lockfile format pnpm reads, pnpm prints a warning and resolves locally. May also be set with the --config.pnprServer=<url> command-line option or the PNPM_CONFIG_PNPR_SERVER environment variable.
	// Experimental.
	PnprServer *string `field:"optional" json:"pnprServer" yaml:"pnprServer"`
	// When set to true and the available pnpm-lock.yaml satisfies the package.json dependencies directive, a headless installation is performed.
	// Experimental.
	PreferFrozenLockfile *bool `field:"optional" json:"preferFrozenLockfile" yaml:"preferFrozenLockfile"`
	// Bypass staleness checks for cached data.
	//
	// Missing data will still be requested from the server.
	// Experimental.
	PreferOffline *bool `field:"optional" json:"preferOffline" yaml:"preferOffline"`
	// Create symlinks to executables in node_modules/.bin instead of command shims. This setting is ignored on Windows, where only command shims work.
	// Experimental.
	PreferSymlinkedExecutables *bool `field:"optional" json:"preferSymlinkedExecutables" yaml:"preferSymlinkedExecutables"`
	// If this is enabled, local packages from the workspace are preferred over packages from the registry, even if there is a newer version of the package in the registry.
	// Experimental.
	PreferWorkspacePackages *bool `field:"optional" json:"preferWorkspacePackages" yaml:"preferWorkspacePackages"`
	// Controls whether dependency and download progress lines are printed during installation.
	//
	// When set to false (or --no-progress is passed), progress output is suppressed. Warnings, lifecycle script output, and the dependency summary are still printed. Added in pnpm v12.6.0.
	// Experimental.
	Progress *bool `field:"optional" json:"progress" yaml:"progress"`
	// When true, a project gets a missing optional peer dependency only if the project's own dependencies already install a version of it.
	//
	// The workspace root's dependencies also count if resolvePeersFromWorkspaceRoot is true; a version that only another workspace project's dependencies install does not. dedupePeerDependents keeps deduplicating everything else, and this setting has no effect when dedupePeerDependents is false, because optional peers are already resolved only from the project's own dependencies then. Changing this setting changes the lockfile. Added in pnpm v12.19.0.
	// Experimental.
	ProjectScopedOptionalPeers *bool `field:"optional" json:"projectScopedOptionalPeers" yaml:"projectScopedOptionalPeers"`
	// When publishing from a supported cloud CI/CD system, the package will be publicly linked to where it was built and published from.
	// Experimental.
	Provenance *bool `field:"optional" json:"provenance" yaml:"provenance"`
	// npm's legacy proxy setting, used as the fallback for both httpsProxy and httpProxy.
	//
	// If the HTTP_PROXY or http_proxy environment variables are set, proxy settings will be honored by the underlying request library.
	// Experimental.
	Proxy *string `field:"optional" json:"proxy" yaml:"proxy"`
	// Unlike hoistPattern, which hoists dependencies to a hidden modules directory inside the virtual store, publicHoistPattern hoists dependencies matching the pattern to the root modules directory.
	// Experimental.
	PublicHoistPattern *[]*string `field:"optional" json:"publicHoistPattern" yaml:"publicHoistPattern"`
	// The primary branch of the repository which is used for publishing the latest changes.
	//
	// Since pnpm v12.23.0, an empty value allows both master and main.
	// Experimental.
	PublishBranch *string `field:"optional" json:"publishBranch" yaml:"publishBranch"`
	// After uploading a package, wait up to this many milliseconds for the published version and its tarball to become available from the registry.
	//
	// If they are not available in time, the command fails. 0 disables the check. When publishing recursively, pnpm confirms that a package is available before it publishes the packages that depend on it. Added in pnpm v12.7.0.
	// Experimental.
	PublishWaitTimeout *float64 `field:"optional" json:"publishWaitTimeout" yaml:"publishWaitTimeout"`
	// If this is enabled, the primary behaviour of pnpm install becomes that of pnpm install -r, meaning the install is performed on all workspace or subdirectory packages.
	// Experimental.
	RecursiveInstall *bool `field:"optional" json:"recursiveInstall" yaml:"recursiveInstall"`
	// The reference time, as an RFC 3339 timestamp, used to evaluate time-dependent settings.
	//
	// minimumReleaseAge and trustPolicyIgnoreAfter count back from this time during resolution and lockfile verification. When unset, pnpm uses the current time. Set it in pnpm-workspace.yaml or with PNPM_CONFIG_REFERENCE_TIME; the global config.yaml does not apply it. A value that is not a timestamp, or is more than 10 minutes in the future, fails the command. Added in pnpm v12.23.0.
	// Experimental.
	ReferenceTime *time.Time `field:"optional" json:"referenceTime" yaml:"referenceTime"`
	// Configures the registries packages resolve from, in one of two shapes.
	//
	// The declaration shape keys each registry by its URL and states everything about it in one place: which scopes and bare-specifier prefix are routed to it, how it lays out tarball URLs, and whether its abbreviated metadata carries the `time` field. The older shape maps the `default` registry and `@`-prefixed scopes straight to registry URLs. The two shapes cannot be mixed.
	// https://pnpm.io/settings#registries
	// Experimental.
	Registries interface{} `field:"optional" json:"registries" yaml:"registries"`
	// The base URL of the npm package registry (trailing slash included).
	// Experimental.
	Registry *string `field:"optional" json:"registry" yaml:"registry"`
	// Set this to true if the registry that you are using returns the "time" field in the abbreviated metadata.
	//
	// Deprecated: pnpm 13 will not read this setting; declare the registry in registries with supportsTimeField instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	RegistrySupportsTimeField *bool `field:"optional" json:"registrySupportsTimeField" yaml:"registrySupportsTimeField"`
	// The server that shares task results and dependency builds between machines, and the keys every shared artifact is signed and verified with.
	//
	// Read by both sideEffectsCache.remote and the task cache of pnpm pipeline. Only org may be set in pnpm-workspace.yaml; the fields naming the server and its trust material (url, team, trustedKeys, publish, privateKey, keyId, builderId, imageDigest, architectureBaseline, buildEnv) are read from the global configuration file or the PNPM_REMOTE_CACHE_* environment variables instead, and setting them here fails with ERR_PNPM_WORKSPACE_REMOTE_CACHE_TRUST. Added in pnpm v12.12.0.
	// Experimental.
	RemoteCache *PnpmWorkspaceYamlSchemaRemoteCache `field:"optional" json:"remoteCache" yaml:"remoteCache"`
	// Allows you to customize the output style of the logs.
	//
	// https://pnpm.io/cli/install#--reportername
	// Experimental.
	Reporter PnpmWorkspaceYamlSchemaReporter `field:"optional" json:"reporter" yaml:"reporter"`
	// A list of scripts that must exist in each project.
	// Experimental.
	RequiredScripts *[]*string `field:"optional" json:"requiredScripts" yaml:"requiredScripts"`
	// Determines how pnpm resolves dependencies, See https://pnpm.io/settings#resolutionmode.
	// Experimental.
	ResolutionMode PnpmWorkspaceYamlSchemaResolutionMode `field:"optional" json:"resolutionMode" yaml:"resolutionMode"`
	// When enabled, dependencies of the root workspace project are used to resolve peer dependencies of any projects in the workspace.
	// Experimental.
	ResolvePeersFromWorkspaceRoot *bool `field:"optional" json:"resolvePeersFromWorkspaceRoot" yaml:"resolvePeersFromWorkspaceRoot"`
	// Controls whether pnpm installs runtime entries declared in `devEngines.runtime`. Set to false when the runtime is provisioned separately, such as in a CI matrix.
	// Experimental.
	Runtime *bool `field:"optional" json:"runtime" yaml:"runtime"`
	// Overrides the `onFail` field of `devEngines.runtime` (and `engines.runtime`) in the root project's `package.json`. This is useful when you want a different local behavior than what is written in the manifest — for instance, forcing pnpm to download the declared runtime even when the manifest sets `onFail: "warn"`.
	// Experimental.
	RuntimeOnFail PnpmWorkspaceYamlSchemaRuntimeOnFail `field:"optional" json:"runtimeOnFail" yaml:"runtimeOnFail"`
	// Saved dependencies will be configured with an exact version rather than using pnpm's default semver range operator.
	// Experimental.
	SaveExact *bool `field:"optional" json:"saveExact" yaml:"saveExact"`
	// Configure how versions of packages installed to a package.json file get prefixed.
	// Experimental.
	SavePrefix PnpmWorkspaceYamlSchemaSavePrefix `field:"optional" json:"savePrefix" yaml:"savePrefix"`
	// When set to true, pnpm add saves available.
	// Experimental.
	SaveTypes *bool `field:"optional" json:"saveTypes" yaml:"saveTypes"`
	// This setting controls how dependencies that are linked from the workspace are added to package.json.
	// Experimental.
	SaveWorkspaceProtocol PnpmWorkspaceYamlSchemaSaveWorkspaceProtocol `field:"optional" json:"saveWorkspaceProtocol" yaml:"saveWorkspaceProtocol"`
	// The shell to use for scripts run with the pnpm run command.
	// Experimental.
	ScriptShell *string `field:"optional" json:"scriptShell" yaml:"scriptShell"`
	// By default, pnpm creates a semistrict node_modules, meaning dependencies have access to undeclared dependencies but modules outside of node_modules do not.
	// Experimental.
	ShamefullyHoist *bool `field:"optional" json:"shamefullyHoist" yaml:"shamefullyHoist"`
	// If this is enabled, pnpm creates a single pnpm-lock.yaml file in the root of the workspace.
	// Experimental.
	SharedWorkspaceLockfile *bool `field:"optional" json:"sharedWorkspaceLockfile" yaml:"sharedWorkspaceLockfile"`
	// When true, pnpm will use a JavaScript implementation of a bash-like shell to execute scripts.
	// Experimental.
	ShellEmulator *bool `field:"optional" json:"shellEmulator" yaml:"shellEmulator"`
	// Use and cache the results of (pre/post)install hooks.
	//
	// When a pre/post install script modify the contents of a package (e.g. build output), pnpm saves the modified package in the global store. On future installs on the same machine, pnpm reuses this cached, prebuilt version.
	// An object is the canonical way to declare the remote tier; `sideEffectsCache: true` is the shorthand for reading and writing.
	// Experimental.
	SideEffectsCache interface{} `field:"optional" json:"sideEffectsCache" yaml:"sideEffectsCache"`
	// Only use the side effects cache if present, do not create it for new packages.
	//
	// The older spelling of sideEffectsCache: { read: true, write: false }. Deprecated: pnpm 13 will not read this setting; use sideEffectsCache.read and sideEffectsCache.write instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	SideEffectsCacheReadonly *bool `field:"optional" json:"sideEffectsCacheReadonly" yaml:"sideEffectsCacheReadonly"`
	// Agent skills that approved dependencies ship.
	//
	// Added in pnpm v12.11.0.
	// Experimental.
	Skills *PnpmWorkspaceYamlSchemaSkills `field:"optional" json:"skills" yaml:"skills"`
	// The location where all the packages are saved on the disk.
	// Experimental.
	StateDir *string `field:"optional" json:"stateDir" yaml:"stateDir"`
	// The location where all the packages are saved on the disk.
	// Experimental.
	StoreDir *string `field:"optional" json:"storeDir" yaml:"storeDir"`
	// How the store records which files each package has.
	//
	// sqlite - one index.db database; SQLite's locking only works between processes on one machine, so this format is for a store on a local disk. files - one file per package in the store's index directory, for a store on a network filesystem that several machines use at once, such as a store shared by CI jobs; each entry is written to a temporary file and renamed into place, so concurrent jobs need no locks. The format belongs to the store: once the index directory exists, every pnpm process uses it whatever its own setting says, and the packages recorded in an existing index.db are not carried over when switching. pnpm v11 reads only index.db. Added in pnpm v12.13.0.
	// Experimental.
	StoreIndexFormat PnpmWorkspaceYamlSchemaStoreIndexFormat `field:"optional" json:"storeIndexFormat" yaml:"storeIndexFormat"`
	// When strictDepBuilds is enabled, the installation will exit with a non-zero exit code if any dependencies have unreviewed build scripts (aka postinstall scripts).
	// Experimental.
	StrictDepBuilds *bool `field:"optional" json:"strictDepBuilds" yaml:"strictDepBuilds"`
	// If this is enabled, commands will fail if there is a missing or invalid peer dependency in the tree.
	// Experimental.
	StrictPeerDependencies *bool `field:"optional" json:"strictPeerDependencies" yaml:"strictPeerDependencies"`
	// Whether or not to do SSL key validation when making requests to the registry via HTTPS.
	// Experimental.
	StrictSsl *bool `field:"optional" json:"strictSsl" yaml:"strictSsl"`
	// Some registries allow the exact same content to be published under different package names and/or versions.
	// Experimental.
	StrictStorePkgContentCheck *bool `field:"optional" json:"strictStorePkgContentCheck" yaml:"strictStorePkgContentCheck"`
	// Specifies architectures for which you'd like to install optional dependencies, even if they don't match the architecture of the system running the install.
	//
	// Either a mapping of os, cpu, and libc lists, or a list of exact platform tags to prepare. Since pnpm v12.26.0, the object form also accepts resolve, fetch, and required lists of platform tags, for a lockfile that covers more platforms than each machine downloads.
	// Experimental.
	SupportedArchitectures interface{} `field:"optional" json:"supportedArchitectures" yaml:"supportedArchitectures"`
	// When symlink is set to false, pnpm creates a virtual store directory without any symlinks.
	//
	// It is a useful setting together with nodeLinker=pnp.
	// Experimental.
	Symlink *bool `field:"optional" json:"symlink" yaml:"symlink"`
	// Injected workspace dependencies are collections of hardlinks, which don't add or remove the files when their sources change.
	// Experimental.
	SyncInjectedDepsAfterScripts *[]*string `field:"optional" json:"syncInjectedDepsAfterScripts" yaml:"syncInjectedDepsAfterScripts"`
	// If you pnpm add a package and you don't provide a specific version, then it will install the package at the version registered under the tag from this setting.
	//
	// Since pnpm v12.23.0, pnpm publish also reads it from pnpm-workspace.yaml, the global config.yaml, or PNPM_CONFIG_TAG when --tag is not passed.
	// Experimental.
	Tag *string `field:"optional" json:"tag" yaml:"tag"`
	// Configure dependency relationships and per-task concurrency limits for recursive runs (`pnpm -r run <script>`).
	//
	// A task is a script in one workspace project; it becomes ready after every task it depends on completes successfully. A task with no entry under tasks defaults to depending on the same task in its workspace dependencies, but once a task has an entry, an omitted dependsOn is the same as `dependsOn: []`.
	// Experimental.
	Tasks *map[string]*PnpmWorkspaceYamlSchemaTasks `field:"optional" json:"tasks" yaml:"tasks"`
	// Glob patterns of test files.
	//
	// When the changed files of a project all match them, the "changed since" filter leaves out the projects that depend on it.
	// Experimental.
	TestPattern *[]*string `field:"optional" json:"testPattern" yaml:"testPattern"`
	// A new trustLockfile setting controls whether pnpm install re-applies the `minimumReleaseAge` / `trustPolicy: 'no-downgrade'` checks to every entry in the loaded lockfile.
	//
	// When true, the install treats the lockfile as already-trusted and skips the verification pass — useful for closed-source projects where every commit comes from a trusted author. The default is false, so verification stays on by default.
	// Experimental.
	TrustLockfile *bool `field:"optional" json:"trustLockfile" yaml:"trustLockfile"`
	// When set to no-downgrade, pnpm will fail if a package's trust level has decreased compared to previous releases.
	//
	// For example, if a package was previously published by a trusted publisher but now only has provenance or no trust evidence, installation will fail. This helps prevent installing potentially compromised versions.
	// Experimental.
	TrustPolicy PnpmWorkspaceYamlSchemaTrustPolicy `field:"optional" json:"trustPolicy" yaml:"trustPolicy"`
	// You can now list one or more specific packages or versions that pnpm should allow to install, even if those packages don't satisfy the trust policy requirement.
	//
	// Versioned name patterns follow the same rules as minimumReleaseAgeExclude; since pnpm v12.26.0 a scoped name pattern with an exact version (@myorg/tool-*@1.2.3) exempts matching packages only at that version.
	// Experimental.
	TrustPolicyExclude *[]*string `field:"optional" json:"trustPolicyExclude" yaml:"trustPolicyExclude"`
	// When set to `true`, `pnpm add`, `pnpm update`, and `pnpm remove` prune the entries of [`trustPolicyExclude`](#trustpolicyexclude) in `pnpm-workspace.yaml` that the freshly written lockfile no longer resolves: a version that is gone is dropped (an entry is removed once none of its versions remain), and an entry for a package that is no longer in the lockfile is removed too. Name patterns (`@myorg/*`) are always kept.
	// Experimental.
	TrustPolicyExcludePrune *bool `field:"optional" json:"trustPolicyExcludePrune" yaml:"trustPolicyExcludePrune"`
	// Allows ignoring the trust policy check for packages published more than the specified number of minutes ago.
	//
	// This is useful when enabling strict trust policies, as it allows older versions of packages (which may lack a process for publishing with signatures or provenance) to be installed without manual exclusion, assuming they are safe due to their age. The age is counted back from referenceTime when that setting is set.
	// Experimental.
	TrustPolicyIgnoreAfter *float64 `field:"optional" json:"trustPolicyIgnoreAfter" yaml:"trustPolicyIgnoreAfter"`
	// Set to true to enable UID/GID switching when running package scripts.
	//
	// If set explicitly to false, then installing as a non-root user will fail.
	// Experimental.
	UnsafePerm *bool `field:"optional" json:"unsafePerm" yaml:"unsafePerm"`
	// Experimental.
	Update *PnpmWorkspaceYamlSchemaUpdate `field:"optional" json:"update" yaml:"update"`
	// Deprecated: pnpm 13 will not read this setting;
	//
	// use update.ignoreDeps instead. pnpm v12.28.0 warns when it is set.
	// Experimental.
	UpdateConfig *PnpmWorkspaceYamlSchemaUpdateConfig `field:"optional" json:"updateConfig" yaml:"updateConfig"`
	// When true, pnpm will check for updates to the installed packages and notify the user.
	// Experimental.
	UpdateNotifier *bool `field:"optional" json:"updateNotifier" yaml:"updateNotifier"`
	// Experimental option that enables beta features of the CLI.
	// Experimental.
	UseBetaCli *bool `field:"optional" json:"useBetaCli" yaml:"useBetaCli"`
	// Specifies which exact Node.js version should be used for the project's runtime.
	// Experimental.
	UseNodeVersion *string `field:"optional" json:"useNodeVersion" yaml:"useNodeVersion"`
	// Deprecated.
	//
	// Only allows installation with a store server. If no store server is running, installation will fail.
	// Experimental.
	UseRunningStoreServer *bool `field:"optional" json:"useRunningStoreServer" yaml:"useRunningStoreServer"`
	// When true, all the output is written to stderr.
	// Experimental.
	UseStderr *bool `field:"optional" json:"useStderr" yaml:"useStderr"`
	// This setting allows the checking of the state of dependencies before running scripts.
	// Experimental.
	VerifyDepsBeforeRun PnpmWorkspaceYamlSchemaVerifyDepsBeforeRun `field:"optional" json:"verifyDepsBeforeRun" yaml:"verifyDepsBeforeRun"`
	// By default, if a file in the store has been modified, the content of this file is checked before linking it to a project's node_modules.
	// Experimental.
	VerifyStoreIntegrity *bool `field:"optional" json:"verifyStoreIntegrity" yaml:"verifyStoreIntegrity"`
	// Versioning settings for pnpm's native workspace release management, used by `pnpm change` and recursive `pnpm version`.
	// Experimental.
	Versioning *PnpmWorkspaceYamlSchemaVersioning `field:"optional" json:"versioning" yaml:"versioning"`
	// The directory with links to the store.
	// Experimental.
	VirtualStoreDir *string `field:"optional" json:"virtualStoreDir" yaml:"virtualStoreDir"`
	// Sets the maximum allowed length of directory names inside the virtual store directory (node_modules/.pnpm).
	// Experimental.
	VirtualStoreDirMaxLength *float64 `field:"optional" json:"virtualStoreDirMaxLength" yaml:"virtualStoreDirMaxLength"`
	// When set to true, pnpm populates the virtual store without creating importer symlinks, hoisting, bin links, or running lifecycle scripts.
	//
	// This is useful for pre-populating a store (e.g., in Nix builds) without creating unnecessary project-level artifacts. pnpm fetch uses this mode internally.
	// Experimental.
	VirtualStoreOnly *bool `field:"optional" json:"virtualStoreOnly" yaml:"virtualStoreOnly"`
	// Determines where the virtual store is located.
	//
	// When set to project, a separate virtual store is created in each project's node_modules/.pnpm. When set to global, a single store is shared by every project on the machine, with each project's node_modules holding only symlinks into it. The value may also be an environment variable placeholder such as ${PNPM_VIRTUAL_STORE_TYPE:-global}. Added in pnpm v11.23.0.
	// Experimental.
	VirtualStoreType PnpmWorkspaceYamlSchemaVirtualStoreType `field:"optional" json:"virtualStoreType" yaml:"virtualStoreType"`
	// When true, an install that resolves the whole dependency graph warns about every entry in overrides that matched no dependency.
	//
	// Only overrides declared in pnpm-workspace.yaml are checked; entries added by a config dependency or an updateConfig hook are not. Added in pnpm v12.23.0. Deprecated: pnpm 13 will not read this setting; pnpm v12.28.0 warns when it is set and names what to use instead.
	// Experimental.
	WarnUnusedOverrides *bool `field:"optional" json:"warnUnusedOverrides" yaml:"warnUnusedOverrides"`
	// Set the maximum number of tasks to run simultaneously.
	//
	// For unlimited concurrency use Infinity. You can set the value to <= 0 and it will use amount of CPU cores of the host minus the absolute value of the provided number as: max(1, (number of cores) - abs(workspaceConcurrency)).
	// Experimental.
	WorkspaceConcurrency *float64 `field:"optional" json:"workspaceConcurrency" yaml:"workspaceConcurrency"`
}

