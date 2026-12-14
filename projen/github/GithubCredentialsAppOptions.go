package github

import (
	"github.com/projen/projen-go/projen/github/workflows"
)

// Options for `GithubCredentials.fromApp`.
// Experimental.
type GithubCredentialsAppOptions struct {
	// The secret containing the GitHub App ID.
	//
	// When `clientIdSecret` is also set, this is used only as a fallback while
	// that secret is empty. When only this is set, it is passed as `client-id`
	// and the workflow logs a warning to set `clientIdSecret`.
	// Default: - "PROJEN_APP_ID", unless `clientIdSecret` is set.
	//
	// Deprecated: `actions/create-github-app-token` has deprecated the App ID in
	// favor of the Client ID. Add the App's Client ID as a secret and use
	// `clientIdSecret` instead.
	AppIdSecret *string `field:"optional" json:"appIdSecret" yaml:"appIdSecret"`
	// The secret containing the GitHub App's Client ID.
	//
	// The token step passes it as `client-id`. The Client ID is shown on the
	// App's settings page (e.g. `Iv23li...`) and is a different value from the
	// App ID.
	//
	// When neither this nor `appIdSecret` is set, the default secret names are
	// used, and the App ID is passed in its place while the Client ID secret is
	// empty, with a warning, so a repo switches to the Client ID as soon as the
	// secret is added. When both are set, the same fallback applies to the
	// names given. When only this is set, there is no fallback.
	// Default: - "PROJEN_APP_CLIENT_ID", unless `appIdSecret` is set.
	//
	// Experimental.
	ClientIdSecret *string `field:"optional" json:"clientIdSecret" yaml:"clientIdSecret"`
	// The GitHub Actions environment the secrets are added to.
	//
	// This can be used to add explicit approval steps to access the secrets.
	// Default: - no environment used.
	//
	// Experimental.
	Environment *string `field:"optional" json:"environment" yaml:"environment"`
	// The owner of the GitHub App installation.
	// Default: - if empty, defaults to the current repository owner.
	//
	// Experimental.
	Owner *string `field:"optional" json:"owner" yaml:"owner"`
	// The permissions granted to the token.
	// Default: - all permissions granted to the app.
	//
	// Experimental.
	Permissions *workflows.AppPermissions `field:"optional" json:"permissions" yaml:"permissions"`
	// The secret containing the GitHub App private key.
	//
	// Escaped newlines (\\n) will be automatically replaced with actual newlines.
	// Default: "PROJEN_APP_PRIVATE_KEY".
	//
	// Experimental.
	PrivateKeySecret *string `field:"optional" json:"privateKeySecret" yaml:"privateKeySecret"`
	// List of repositories to grant access to.
	// Default: - if owner is set and repositories is empty, access will be scoped to all repositories in the provided repository owner's installation.
	// If owner and repositories are empty, access will be scoped to only the current repository.
	//
	// Experimental.
	Repositories *[]*string `field:"optional" json:"repositories" yaml:"repositories"`
}

