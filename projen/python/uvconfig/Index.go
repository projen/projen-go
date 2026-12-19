package uvconfig


// Experimental.
type Index struct {
	// The URL of the index.
	//
	// Expects to receive a URL (e.g., `https://pypi.org/simple`) or a local path.
	// Experimental.
	Url *string `field:"required" json:"url" yaml:"url"`
	// The URL prefix from which this index serves package files.
	//
	// When this index is proxied, uv uses its `artifact-base-url` and the proxy's
	// `artifact-base-url` to download packages without changing the URLs recorded in the
	// lockfile.
	//
	// PyPI defaults to `https://files.pythonhosted.org/packages/`.
	// Experimental.
	ArtifactBaseUrl *string `field:"optional" json:"artifactBaseUrl" yaml:"artifactBaseUrl"`
	// When uv should use authentication for requests to the index.
	//
	// ```toml
	// [[tool.uv.index]]
	// name = "my-index"
	// url = "https://<omitted>/simple"
	// authenticate = "always"
	// ```.
	// Experimental.
	Authenticate AuthPolicy `field:"optional" json:"authenticate" yaml:"authenticate"`
	// Cache control configuration for this index.
	//
	// When set, these headers will override the server's cache control headers
	// for both package metadata requests and artifact downloads.
	//
	// ```toml
	// [[tool.uv.index]]
	// name = "my-index"
	// url = "https://<omitted>/simple"
	// cache-control = { api = "max-age=600", files = "max-age=3600" }
	// ```.
	// Experimental.
	CacheControl *IndexCacheControl `field:"optional" json:"cacheControl" yaml:"cacheControl"`
	// Mark the index as the default index.
	//
	// By default, uv uses PyPI as the default index, such that even if additional indexes are
	// defined via `[[tool.uv.index]]`, PyPI will still be used as a fallback for packages that
	// aren't found elsewhere. To disable the PyPI default, set `default = true` on at least one
	// other index.
	//
	// Marking an index as default will move it to the front of the list of indexes, such that it
	// is given the highest priority when resolving packages.
	// Experimental.
	Default *bool `field:"optional" json:"default" yaml:"default"`
	// An index-specific `exclude-newer` cutoff.
	//
	// Accepts the same date, timestamp, and duration values as the global `exclude-newer`
	// setting. Set this to `false` to disable `exclude-newer` for this index entirely.
	//
	// When set to a value, packages resolved from this index will use that cutoff instead of the
	// globally-specified value, unless a package-specific `exclude-newer-package` override is
	// present.
	//
	// This option is in preview and may change in any future release.
	//
	// ```toml
	// [tool.uv]
	// exclude-newer = "2025-01-01T00:00:00Z"
	//
	// [[tool.uv.index]]
	// name = "internal"
	// url = "https://internal.example.com/simple"
	// exclude-newer = "7 days"
	// ```.
	// Experimental.
	ExcludeNewer ExcludeNewerOverride `field:"optional" json:"excludeNewer" yaml:"excludeNewer"`
	// Package-specific cutoffs for distributions resolved from this index.
	//
	// For each package, accepts the same date, timestamp, and duration values as the global
	// `exclude-newer` setting. Set a package's value to `false` to disable `exclude-newer` for that
	// package on this index.
	//
	// These override the index's `exclude-newer` value and the global cutoff. Top-level
	// `exclude-newer-package` settings take precedence over these overrides.
	//
	// This option is in preview and may change in any future release.
	//
	// ```toml
	// [[tool.uv.index]]
	// name = "internal"
	// url = "https://internal.example.com/simple"
	// exclude-newer = "7 days"
	// exclude-newer-package = { example = false }
	// ```.
	// Experimental.
	ExcludeNewerPackage *map[string]ExcludeNewerOverride `field:"optional" json:"excludeNewerPackage" yaml:"excludeNewerPackage"`
	// Mark the index as explicit.
	//
	// Explicit indexes will _only_ be used when explicitly requested via a `[tool.uv.sources]`
	// definition, as in:
	//
	// ```toml
	// [[tool.uv.index]]
	// name = "pytorch"
	// url = "https://download.pytorch.org/whl/cu130"
	// explicit = true
	//
	// [tool.uv.sources]
	// torch = { index = "pytorch" }
	// ```.
	// Experimental.
	Explicit *bool `field:"optional" json:"explicit" yaml:"explicit"`
	// The format used by the index.
	//
	// Indexes can either be PEP 503-compliant (i.e., a PyPI-style registry implementing the Simple
	// API) or structured as a flat list of distributions (e.g., `--find-links`). In both cases,
	// indexes can point to either local or remote resources.
	// Experimental.
	Format IndexFormat `field:"optional" json:"format" yaml:"format"`
	// The hash algorithm that must be used for distributions resolved from this index.
	//
	// If a distribution does not advertise a hash using this algorithm, lockfile generation
	// will fail.
	//
	// This option is in preview and may change in any future release.
	//
	// ```toml
	// [[tool.uv.index]]
	// name = "my-index"
	// url = "https://<omitted>/simple"
	// hash-algorithm = "sha256"
	// ```.
	// Experimental.
	HashAlgorithm IndexHashAlgorithm `field:"optional" json:"hashAlgorithm" yaml:"hashAlgorithm"`
	// Status codes that uv should ignore when deciding whether to continue resolution after a request to this index fails.
	//
	// ```toml
	// [[tool.uv.index]]
	// name = "my-index"
	// url = "https://<omitted>/simple"
	// ignore-error-codes = [401, 403]
	// ```.
	// Experimental.
	IgnoreErrorCodes *[]*float64 `field:"optional" json:"ignoreErrorCodes" yaml:"ignoreErrorCodes"`
	// The name of the index.
	//
	// Index names can be used to reference indexes elsewhere in the configuration. For example,
	// you can pin a package to a specific index by name:
	//
	// ```toml
	// [[tool.uv.index]]
	// name = "pytorch"
	// url = "https://download.pytorch.org/whl/cu130"
	//
	// [tool.uv.sources]
	// torch = { index = "pytorch" }
	// ```.
	// Experimental.
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The URL of the upload endpoint.
	//
	// When using `uv publish --index <name>`, this URL is used for publishing.
	//
	// A configuration for the default index PyPI would look as follows:
	//
	// ```toml
	// [[tool.uv.index]]
	// name = "pypi"
	// url = "https://pypi.org/simple"
	// publish-url = "https://upload.pypi.org/legacy/"
	// ```.
	// Experimental.
	PublishUrl *string `field:"optional" json:"publishUrl" yaml:"publishUrl"`
}

