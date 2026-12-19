package uvconfig


// A CA store used to verify TLS certificates.
// Experimental.
type TlsCaStore string

const (
	// The operating system's certificate store.
	//
	// (system).
	// Experimental.
	TlsCaStore_SYSTEM TlsCaStore = "SYSTEM"
	// Mozilla roots bundled with uv.
	//
	// (bundled).
	// Experimental.
	TlsCaStore_BUNDLED TlsCaStore = "BUNDLED"
)

