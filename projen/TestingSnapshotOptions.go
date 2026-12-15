package projen


// Options for `Testing.snapshot()`.
// Experimental.
type TestingSnapshotOptions struct {
	// Parse files created by object file components into JS objects in `files`.
	//
	// Applies to `JsonFile`, `YamlFile`, `TomlFile`, `IniFile`, `XmlFile`, `PropertiesFile` and their subclasses.
	// The parser is selected by the type of the file component, not by the file extension.
	// All other files are returned as strings.
	//
	// Some formats do not keep all value types: INI numbers and all XML and properties values are parsed as strings,
	// and properties keys stay flattened (e.g. `{ "a.b": "1" }`).
	// Default: true.
	//
	// Experimental.
	ParseFiles *bool `field:"optional" json:"parseFiles" yaml:"parseFiles"`
	// Parsers for specific files in `files`, keyed by file path relative to the project's outdir.
	//
	// Use this for files that are not created by an object file component, or to override the parser for a file.
	// Takes precedence over `parseFiles`.
	// Default: - the parser is selected by the type of the file component.
	//
	// Experimental.
	Parsers *map[string]TestingFileParser `field:"optional" json:"parsers" yaml:"parsers"`
	// Run post-synthesis steps, such as installing dependencies and `postSynthesize()` of components.
	// Default: false.
	//
	// Experimental.
	Post *bool `field:"optional" json:"post" yaml:"post"`
}

