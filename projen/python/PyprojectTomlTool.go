package python


// Every tool that is used by the project can have users specify configuration data as long as they use a sub-table within `[tool]`.
//
// Generally a project can use the subtable `tool.$NAME` if, and only if, they own the entry for `$NAME` in the Cheeseshop/PyPI.
// Experimental.
type PyprojectTomlTool struct {
	// The uncompromising Python code formatter.
	// Experimental.
	Black interface{} `field:"optional" json:"black" yaml:"black"`
	// Build Python wheels for all platforms.
	// Experimental.
	Cibuildwheel interface{} `field:"optional" json:"cibuildwheel" yaml:"cibuildwheel"`
	// Measures how hard Python code is for humans to understand.
	// Experimental.
	Complexipy interface{} `field:"optional" json:"complexipy" yaml:"complexipy"`
	// Experimental.
	Coverage interface{} `field:"optional" json:"coverage" yaml:"coverage"`
	// A CLI tool to check and validate Python docstring formatting and completeness.
	// Experimental.
	Dfc interface{} `field:"optional" json:"dfc" yaml:"dfc"`
	// A CLI tool to check and validate Python docstring formatting and completeness.
	// Experimental.
	DocstringFormatChecker interface{} `field:"optional" json:"docstringFormatChecker" yaml:"docstringFormatChecker"`
	// FastAPI web framework configuration.
	// Experimental.
	Fastapi interface{} `field:"optional" json:"fastapi" yaml:"fastapi"`
	// Experimental.
	Flake8 interface{} `field:"optional" json:"flake8" yaml:"flake8"`
	// Simple packaging tool for pure Python modules and packages.
	// Experimental.
	Flit interface{} `field:"optional" json:"flit" yaml:"flit"`
	// Modern, extensible Python project management.
	// Experimental.
	Hatch interface{} `field:"optional" json:"hatch" yaml:"hatch"`
	// Architecture linter for Python: layers, bounded contexts and package shapes.
	//
	// https://sircypkowskyy.github.io/inwards/guides/configuration/
	// Experimental.
	Inwards interface{} `field:"optional" json:"inwards" yaml:"inwards"`
	// A Python utility to sort imports.
	// Experimental.
	Isort interface{} `field:"optional" json:"isort" yaml:"isort"`
	// Build and publish crates with pyo3, cffi and uniffi bindings as well as rust binaries as python packages.
	// Experimental.
	Maturin interface{} `field:"optional" json:"maturin" yaml:"maturin"`
	// Optional static typing for Python.
	// Experimental.
	Mypy interface{} `field:"optional" json:"mypy" yaml:"mypy"`
	// A modern Python package manager with PEP 621 support.
	// Experimental.
	Pdm interface{} `field:"optional" json:"pdm" yaml:"pdm"`
	// A package manager and task runner.
	// Experimental.
	Pixi interface{} `field:"optional" json:"pixi" yaml:"pixi"`
	// A task runner that works well with `pyproject.toml` files.
	// Experimental.
	Poe interface{} `field:"optional" json:"poe" yaml:"poe"`
	// Python dependency management and packaging made easy.
	// Experimental.
	Poetry interface{} `field:"optional" json:"poetry" yaml:"poetry"`
	// Dynamic versioning plugin for Poetry, based on VCS tags.
	// Experimental.
	PoetryDynamicVersioning interface{} `field:"optional" json:"poetryDynamicVersioning" yaml:"poetryDynamicVersioning"`
	// Experimental.
	Pylint interface{} `field:"optional" json:"pylint" yaml:"pylint"`
	// Static type checker for Python.
	// Experimental.
	Pyright interface{} `field:"optional" json:"pyright" yaml:"pyright"`
	// Standardized automated testing of Python packages.
	// Experimental.
	Pytest interface{} `field:"optional" json:"pytest" yaml:"pytest"`
	// A CLI tool to run code files instantly without typing complex commands in terminal.
	// Experimental.
	Quikrun interface{} `field:"optional" json:"quikrun" yaml:"quikrun"`
	// Review a repository for best practices.
	// Experimental.
	RepoReview interface{} `field:"optional" json:"repoReview" yaml:"repoReview"`
	// An extremely fast Python linter and formatter, written in Rust.
	// Experimental.
	Ruff interface{} `field:"optional" json:"ruff" yaml:"ruff"`
	// Scheduled jobs in Python's `pyproject.toml`.
	//
	// This is a specification for declaring recurring scheduled jobs in Python projects, in `pyproject.toml`.
	//
	// It defines how jobs are declared and how providers would run them.
	//
	// It does not provide a specific implementation for running scheduled jobs, because that is provider specific.
	//
	// For example, a file at `app/jobs.py` could define:
	//
	// ```python
	// def clean_files():
	// print("Running cleanup...")
	// ```
	//
	// You could define a scheduled job to run that function once per day with:
	//
	// ```toml
	// [tool.scheduled.clean-files]
	// every = "day"
	// entrypoint = "app.jobs:clean_files"
	// ```.
	// Experimental.
	Scheduled interface{} `field:"optional" json:"scheduled" yaml:"scheduled"`
	// Improved build system generator for Python C/C++/Fortran extensions.
	// Experimental.
	ScikitBuild interface{} `field:"optional" json:"scikitBuild" yaml:"scikitBuild"`
	// Automatic semantic versioning, changelog generation and publishing for Python projects.
	// Experimental.
	SemanticRelease interface{} `field:"optional" json:"semanticRelease" yaml:"semanticRelease"`
	// Easily download, build, install, upgrade, and uninstall Python packages.
	// Experimental.
	Setuptools interface{} `field:"optional" json:"setuptools" yaml:"setuptools"`
	// Manage Python package versions using SCM (e.g. Git).
	// Experimental.
	SetuptoolsScm interface{} `field:"optional" json:"setuptoolsScm" yaml:"setuptoolsScm"`
	// Ruff companion linter with extra checks that make Python easier to read and review.
	// Experimental.
	Simplint interface{} `field:"optional" json:"simplint" yaml:"simplint"`
	// The complementary task runner for python.
	// Experimental.
	Taskipy interface{} `field:"optional" json:"taskipy" yaml:"taskipy"`
	// Tombi is a toolkit for TOML;
	//
	// providing a formatter/linter and language server.
	// Experimental.
	Tombi interface{} `field:"optional" json:"tombi" yaml:"tombi"`
	// Standardized automated testing of Python packages.
	// Experimental.
	Tox interface{} `field:"optional" json:"tox" yaml:"tox"`
	// An extremely fast Python type checker, written in Rust.
	// Experimental.
	Ty interface{} `field:"optional" json:"ty" yaml:"ty"`
	// An extremely fast Python package installer and resolver, written in Rust.
	// Experimental.
	Uv interface{} `field:"optional" json:"uv" yaml:"uv"`
	// **Workers** lets you define your project's background programs in one place: the `pyproject.toml` file.
	//
	// These programs are called **workers**. They keep running to do work, like sending emails or processing files.
	//
	// A **provider** is a service or tool that runs your application. Providers can support this format to read your configuration and start your workers.
	//
	// Each worker needs a name and a **command** to run.
	//
	// ```toml
	// [tool.workers.my-background-worker]
	// command = "python -m app.worker"
	//
	// [tool.workers.my-tasks-worker]
	// command = "celery -A app.celery worker"
	//
	// [tool.workers.some-important-reports]
	// command = "sheppy work"
	// ```
	//
	// You choose the worker names: `my-background-worker`, `my-tasks-worker`, and `some-important-reports` in this example.
	//
	// The provider runs each worker's command in a separate process.
	// Experimental.
	Workers interface{} `field:"optional" json:"workers" yaml:"workers"`
}

