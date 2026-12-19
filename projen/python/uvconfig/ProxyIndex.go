package uvconfig


// A proxy for a package index.
// Experimental.
type ProxyIndex struct {
	// The URL prefix under which the proxy serves package files.
	// Experimental.
	ArtifactBaseUrl *string `field:"required" json:"artifactBaseUrl" yaml:"artifactBaseUrl"`
	// The upstream index's name or Simple API URL.
	// Experimental.
	ProxyFor *string `field:"required" json:"proxyFor" yaml:"proxyFor"`
	// The proxy's Simple API endpoint.
	// Experimental.
	Url *string `field:"required" json:"url" yaml:"url"`
	// When to authenticate requests to the proxy's Simple API.
	// Experimental.
	Authenticate AuthPolicy `field:"optional" json:"authenticate" yaml:"authenticate"`
	// Cache control headers for the proxy's Simple API and package files.
	// Experimental.
	CacheControl *IndexCacheControl `field:"optional" json:"cacheControl" yaml:"cacheControl"`
	// HTTP status codes to ignore when querying the proxy.
	// Experimental.
	IgnoreErrorCodes *[]*float64 `field:"optional" json:"ignoreErrorCodes" yaml:"ignoreErrorCodes"`
	// The proxy's name, used for credential lookup.
	// Experimental.
	Name *string `field:"optional" json:"name" yaml:"name"`
}

