package github


// Options for Kodiak `[merge.message]`.
// Experimental.
type KodiakMergeMessageOptions struct {
	// Body of the merge commit.
	// Default: KodiakMessageBody.GITHUB_DEFAULT
	//
	// Experimental.
	Body KodiakMessageBody `field:"optional" json:"body" yaml:"body"`
	// Format used to render the pull request body in the merge commit.
	//
	// Only applies when `body` is `KodiakMessageBody.PULL_REQUEST_BODY`.
	// Default: KodiakMessageBodyType.MARKDOWN
	//
	// Experimental.
	BodyType KodiakMessageBodyType `field:"optional" json:"bodyType" yaml:"bodyType"`
	// Remove all content after this string in the pull request body.
	//
	// Only applies when `bodyType` is `KodiakMessageBodyType.MARKDOWN`.
	// Default: - no content is removed.
	//
	// Experimental.
	CutBodyAfter *string `field:"optional" json:"cutBodyAfter" yaml:"cutBodyAfter"`
	// Also remove the strings set in `cutBodyBefore` and `cutBodyAfter`.
	// Default: false.
	//
	// Experimental.
	CutBodyAndText *bool `field:"optional" json:"cutBodyAndText" yaml:"cutBodyAndText"`
	// Remove all content before this string in the pull request body.
	//
	// Only applies when `bodyType` is `KodiakMessageBodyType.MARKDOWN`.
	// Default: - no content is removed.
	//
	// Experimental.
	CutBodyBefore *string `field:"optional" json:"cutBodyBefore" yaml:"cutBodyBefore"`
	// Add authors of the pull request's commits as coauthors of the merge commit.
	//
	// Only applies when `body` is `KodiakMessageBody.PULL_REQUEST_BODY`.
	// Default: false.
	//
	// Experimental.
	IncludeCoauthors *bool `field:"optional" json:"includeCoauthors" yaml:"includeCoauthors"`
	// Add the pull request number to the merge commit title.
	//
	// Only applies when `title` is not `KodiakMessageTitle.GITHUB_DEFAULT`.
	// Default: true.
	//
	// Experimental.
	IncludePrNumber *bool `field:"optional" json:"includePrNumber" yaml:"includePrNumber"`
	// Add the pull request author as a coauthor of the merge commit.
	//
	// Only applies when `body` is `KodiakMessageBody.PULL_REQUEST_BODY`.
	// Default: false.
	//
	// Experimental.
	IncludePullRequestAuthor *bool `field:"optional" json:"includePullRequestAuthor" yaml:"includePullRequestAuthor"`
	// Append the pull request URL to the merge commit body.
	//
	// Only applies when `body` is `KodiakMessageBody.PULL_REQUEST_BODY`.
	// Default: false.
	//
	// Experimental.
	IncludePullRequestUrl *bool `field:"optional" json:"includePullRequestUrl" yaml:"includePullRequestUrl"`
	// Strip HTML comments from the merge commit body.
	//
	// Only applies when `bodyType` is `KodiakMessageBodyType.MARKDOWN`.
	// Default: false.
	//
	// Experimental.
	StripHtmlComments *bool `field:"optional" json:"stripHtmlComments" yaml:"stripHtmlComments"`
	// Title of the merge commit.
	// Default: KodiakMessageTitle.GITHUB_DEFAULT
	//
	// Experimental.
	Title KodiakMessageTitle `field:"optional" json:"title" yaml:"title"`
}

