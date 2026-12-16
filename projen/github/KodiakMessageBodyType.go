package github


// Text formats for Kodiak `merge.message.body_type`.
// Experimental.
type KodiakMessageBodyType string

const (
	// Markdown.
	// Experimental.
	KodiakMessageBodyType_MARKDOWN KodiakMessageBodyType = "MARKDOWN"
	// Plain text.
	// Experimental.
	KodiakMessageBodyType_PLAIN_TEXT KodiakMessageBodyType = "PLAIN_TEXT"
	// HTML.
	// Experimental.
	KodiakMessageBodyType_HTML KodiakMessageBodyType = "HTML"
)

