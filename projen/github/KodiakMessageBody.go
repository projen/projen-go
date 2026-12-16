package github


// Merge commit body styles for Kodiak `merge.message.body`.
// Experimental.
type KodiakMessageBody string

const (
	// Use GitHub's default body, which combines the titles of the pull request's commits.
	// Experimental.
	KodiakMessageBody_GITHUB_DEFAULT KodiakMessageBody = "GITHUB_DEFAULT"
	// Use the pull request body.
	// Experimental.
	KodiakMessageBody_PULL_REQUEST_BODY KodiakMessageBody = "PULL_REQUEST_BODY"
	// Use an empty body.
	// Experimental.
	KodiakMessageBody_EMPTY KodiakMessageBody = "EMPTY"
)

