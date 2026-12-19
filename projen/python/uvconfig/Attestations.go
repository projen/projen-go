package uvconfig


// When to generate a PEP 740 publish attestation for each distribution.
// Experimental.
type Attestations string

const (
	// Sign when using trusted publishing on PyPI or TestPyPI.
	//
	// (automatic).
	// Experimental.
	Attestations_AUTOMATIC Attestations = "AUTOMATIC"
	// Require signing, including on other indexes.
	//
	// Fails without trusted publishing. (always)
	// Experimental.
	Attestations_ALWAYS Attestations = "ALWAYS"
	// Do not generate attestations.
	//
	// Matching attestation files are still uploaded. (never)
	// Experimental.
	Attestations_NEVER Attestations = "NEVER"
)

