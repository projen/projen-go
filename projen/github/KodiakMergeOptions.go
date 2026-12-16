package github


// Options for Kodiak `[merge]`.
// Experimental.
type KodiakMergeOptions struct {
	// Configure automatic merging for dependency update bots such as Dependabot or Renovate.
	// Default: - dependency auto-merge is not configured.
	//
	// Experimental.
	AutomergeDependencies *KodiakAutomergeDependencies `field:"optional" json:"automergeDependencies" yaml:"automergeDependencies"`
	// Label required on a pull request to trigger auto-merge.
	// Default: "automerge".
	//
	// Experimental.
	AutomergeLabel *string `field:"optional" json:"automergeLabel" yaml:"automergeLabel"`
	// Do not merge pull requests that have any of these labels.
	// Default: - no blocking labels.
	//
	// Experimental.
	BlockingLabels *[]*string `field:"optional" json:"blockingLabels" yaml:"blockingLabels"`
	// Do not merge pull requests whose title matches this regex.
	//
	// Set to `""` to disable.
	// Default: "^WIP:.*"
	//
	// Experimental.
	BlockingTitleRegex *string `field:"optional" json:"blockingTitleRegex" yaml:"blockingTitleRegex"`
	// Do not merge pull requests when a required check run has a neutral conclusion.
	// Default: false.
	//
	// Experimental.
	BlockOnNeutralRequiredCheckRuns *bool `field:"optional" json:"blockOnNeutralRequiredCheckRuns" yaml:"blockOnNeutralRequiredCheckRuns"`
	// Automatically delete the head branch after merging.
	// Default: false.
	//
	// Experimental.
	DeleteBranchOnMerge *bool `field:"optional" json:"deleteBranchOnMerge" yaml:"deleteBranchOnMerge"`
	// Prevent Kodiak from merging pull requests while still allowing updates.
	// Default: false.
	//
	// Experimental.
	DoNotMerge *bool `field:"optional" json:"doNotMerge" yaml:"doNotMerge"`
	// Names of status checks not to wait for when merging.
	//
	// Pull requests with any of these checks still running are skipped.
	// Default: - wait for all status checks.
	//
	// Experimental.
	DontWaitOnStatusChecks *[]*string `field:"optional" json:"dontWaitOnStatusChecks" yaml:"dontWaitOnStatusChecks"`
	// Merge commit message settings (`[merge.message]`).
	// Default: - GitHub's default merge commit message.
	//
	// Experimental.
	Message *KodiakMergeMessageOptions `field:"optional" json:"message" yaml:"message"`
	// Merge strategy used when merging pull requests.
	// Default: - the first merge method enabled on the repository (merge, then squash, then rebase).
	//
	// Experimental.
	Method MergeMethod `field:"optional" json:"method" yaml:"method"`
	// Comment on the pull request and remove the automerge label when there is a merge conflict.
	//
	// Only applies when `requireAutomergeLabel` is enabled.
	// Default: true.
	//
	// Experimental.
	NotifyOnConflict *bool `field:"optional" json:"notifyOnConflict" yaml:"notifyOnConflict"`
	// Update out-of-date pull requests without waiting for running status checks to finish.
	// Default: true.
	//
	// Experimental.
	OptimisticUpdates *bool `field:"optional" json:"optimisticUpdates" yaml:"optimisticUpdates"`
	// Prioritize pull requests that are already up-to-date and passing checks.
	// Default: false.
	//
	// Experimental.
	PrioritizeReadyToMerge *bool `field:"optional" json:"prioritizeReadyToMerge" yaml:"prioritizeReadyToMerge"`
	// Label that moves a pull request to the front of the merge queue.
	// Default: - no priority label.
	//
	// Experimental.
	PriorityMergeLabel *string `field:"optional" json:"priorityMergeLabel" yaml:"priorityMergeLabel"`
	// Whether pull requests must have `automergeLabel` to be merged by Kodiak.
	// Default: true.
	//
	// Experimental.
	RequireAutomergeLabel *bool `field:"optional" json:"requireAutomergeLabel" yaml:"requireAutomergeLabel"`
	// Show a status message when the automerge label is required but missing on a pull request.
	// Default: true.
	//
	// Experimental.
	ShowMissingAutomergeLabelMessage *bool `field:"optional" json:"showMissingAutomergeLabelMessage" yaml:"showMissingAutomergeLabelMessage"`
}

