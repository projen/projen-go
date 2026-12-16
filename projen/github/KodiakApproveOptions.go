package github


// Options for Kodiak `[approve]`.
// Experimental.
type KodiakApproveOptions struct {
	// Automatically approve pull requests that have any of these labels.
	// Default: - no labels auto-approved.
	//
	// Experimental.
	AutoApproveLabels *[]*string `field:"optional" json:"autoApproveLabels" yaml:"autoApproveLabels"`
	// Automatically approve pull requests opened by these usernames.
	// Default: - no usernames auto-approved.
	//
	// Experimental.
	AutoApproveUsernames *[]*string `field:"optional" json:"autoApproveUsernames" yaml:"autoApproveUsernames"`
}

