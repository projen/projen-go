package projen

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/projen/projen-go/projen/jsii"
)

// A Testing static class with helpers for testing the files a project generates.
//
// Example:
//   `expect(Testing.snapshot(someProject).text).toMatchSnapshot()`
//
// Experimental.
type Testing interface {
}

// The jsii proxy struct for Testing
type jsiiProxy_Testing struct {
	_ byte // padding
}

// Synthesizes the project and returns the generated files, both as text and parsed.
//
// Binary `.png` and `.ico` files are not included. A project can only be snapshotted once.
// Experimental.
func Testing_Snapshot(project Project, options *TestingSnapshotOptions) *TestingSnapshot {
	_init_.Initialize()

	if err := validateTesting_SnapshotParameters(project, options); err != nil {
		panic(err)
	}
	var returns *TestingSnapshot

	_jsii_.StaticInvoke(
		"projen.Testing",
		"snapshot",
		[]interface{}{project, options},
		&returns,
	)

	return returns
}

// Produces a simple JS object that represents the contents of the projects with field names being file paths.
//
// Returns: : any }.
// Deprecated: use `Testing.snapshot()`
func Testing_Synth(project Project, options *SnapshotOptions) *map[string]interface{} {
	_init_.Initialize()

	if err := validateTesting_SynthParameters(project, options); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.StaticInvoke(
		"projen.Testing",
		"synth",
		[]interface{}{project, options},
		&returns,
	)

	return returns
}

