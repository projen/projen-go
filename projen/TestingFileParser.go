package projen


// A parser used by `Testing.snapshot()` to turn the content of a file into a JS value.
// Experimental.
type TestingFileParser string

const (
	// Parse as JSON.
	//
	// Comments are allowed and removed.
	// Experimental.
	TestingFileParser_JSON TestingFileParser = "JSON"
	// Parse as YAML.
	// Experimental.
	TestingFileParser_YAML TestingFileParser = "YAML"
	// Parse as TOML.
	// Experimental.
	TestingFileParser_TOML TestingFileParser = "TOML"
	// Parse as INI.
	//
	// Numbers are returned as strings.
	// Experimental.
	TestingFileParser_INI TestingFileParser = "INI"
	// Parse as XML using the xmlbuilder2 object format.
	//
	// All values are strings.
	// Experimental.
	TestingFileParser_XML TestingFileParser = "XML"
	// Parse as a Java properties file.
	//
	// Keys stay flattened and all values are strings.
	// Experimental.
	TestingFileParser_PROPERTIES TestingFileParser = "PROPERTIES"
	// Do not parse, return the content as a string.
	// Experimental.
	TestingFileParser_TEXT TestingFileParser = "TEXT"
)

