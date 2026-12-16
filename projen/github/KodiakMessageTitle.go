package github


// Merge commit title styles for Kodiak `merge.message.title`.
// Experimental.
type KodiakMessageTitle string

const (
	// Use GitHub's default title for the merge method.
	// Experimental.
	KodiakMessageTitle_GITHUB_DEFAULT KodiakMessageTitle = "GITHUB_DEFAULT"
	// Use the pull request title.
	// Experimental.
	KodiakMessageTitle_PULL_REQUEST_TITLE KodiakMessageTitle = "PULL_REQUEST_TITLE"
)

