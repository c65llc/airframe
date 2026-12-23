// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package cli is the airframe command line. Commands describes every
// command and flag; Main parses a command line against it and runs it. The
// exit status is 0 when the command succeeds cleanly, 1 for findings (lint
// errors, warnings under --strict, files fmt --check or build --check would
// change, a project that did not load, files fmt cannot format, an import
// that failed), and 2 for
// a usage error or a command that could not run.
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/c65llc/airframe/docs"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/extends"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/gate"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
	"github.com/c65llc/airframe/internal/scaffold"
	"github.com/c65llc/airframe/internal/schema"
	"github.com/c65llc/airframe/internal/selftest"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/c65llc/airframe/internal/version"
)

// The exit statuses Main returns.
const (
	ExitOK       = 0
	ExitFindings = 1
	ExitUsage    = 2
)

// Flag is one command-line flag. A flag with an Arg takes a value; one
// without is a boolean. A value flag without Repeat may be given once.
type Flag struct {
	Name    string // without the leading dashes
	Arg     string // the value's placeholder; empty for a boolean flag
	Repeat  bool   // whether it may be given more than once
	Summary string
}

// spelling is the flag and its placeholder, such as "--root D".
func (f Flag) spelling() string {
	s := "--" + f.Name
	if f.Arg != "" {
		s += " " + f.Arg
	}
	return s
}

// synopsis is the flag as a usage line shows it, such as "[--root D]".
func (f Flag) synopsis() string {
	s := "[" + f.spelling() + "]"
	if f.Repeat {
		s += "..."
	}
	return s
}

// Command is one airframe command. A command with Subcommands is a group,
// such as skills: it runs only as one of them ("skills install"), and has
// no flags or arguments of its own. Groups do not nest. A Hidden command
// runs but is left out of the usage: it is for a program, such as an
// agent's hook, not a person.
type Command struct {
	Name string
	Args string // the positional arguments as the usage shows them; empty for none
	// Short, when set, stands for the flags and arguments in the usage's
	// command table, for a command whose full synopsis would widen it;
	// the command's own usage still lists every flag.
	Short       string
	Summary     string
	Flags       []Flag
	Subcommands []Command
	Hidden      bool
}

// Synopsis is the command as its usage line shows it after
// "airframe [--root D] ", such as "lint [--json] [--format F] [--strict]".
func (c Command) Synopsis() string {
	parts := []string{c.Name}
	for _, f := range c.Flags {
		parts = append(parts, f.synopsis())
	}
	if c.Args != "" {
		parts = append(parts, c.Args)
	}
	return strings.Join(parts, " ")
}

// GlobalFlags come before the command.
var GlobalFlags = []Flag{
	{Name: "root", Arg: "D", Summary: "the project root (default: the nearest directory up from here holding airframe.yaml)"},
}

// lintFormats are the values lint --format takes.
var lintFormats = []string{"text", "json", "github", "gate"}

// Commands is every command, in the order the usage lists them.
var Commands = []Command{
	{
		Name:    "init",
		Summary: "Write a starter project here (or in --root) and build it; never overwrites airframe.yaml.",
		Flags:   []Flag{{Name: "profile", Arg: "P", Summary: "start from profile P: minimal (the default), or base, a project for apps to extend"}},
	},
	{
		Name:    "fmt",
		Summary: "Rewrite the config, token, invariants and component files in canonical form, listing each one; hint at build when the outputs are then out of date.",
		Flags:   []Flag{{Name: "check", Summary: "list the files fmt would change, change nothing, and exit 1 if any"}},
	},
	{
		Name:    "lint",
		Summary: "Check the project, report its findings, and tally what each rule scanned.",
		Flags: []Flag{
			{Name: "json", Summary: "print the findings as a versioned JSON report"},
			{Name: "format", Arg: "F", Summary: "print as F: text, json, github (workflow commands) or gate (self-test first)"},
			{Name: "strict", Summary: "treat warnings as errors"},
		},
	},
	{
		Name:    "build",
		Summary: "Write the generated outputs every platform emits, listing each file written, and remove the colorsets no token makes any more.",
		Flags: []Flag{
			{Name: "json", Summary: "print a versioned JSON report of changed paths, diagnostics and failures"},
			{Name: "check", Summary: "list the outputs build would write or remove, change nothing, and exit 1 if any"},
			{Name: "platform", Arg: "P", Repeat: true, Summary: "build only platform or format P"},
		},
	},
	{
		Name: "export",
		Subcommands: []Command{{Name: "figma", Summary: "Write native Figma variable files offline, preserving platform filters and options.", Flags: []Flag{
			{Name: "out", Arg: "DIR", Summary: "export folder, relative to the project root or absolute"},
			{Name: "platform", Arg: "NAME", Summary: "configured platform emitting figma; required when more than one exists"},
			{Name: "json", Summary: "print a versioned report of written paths, diagnostics and failures"},
		}}},
	},
	{
		Name: "figma",
		Subcommands: []Command{{Name: "diff", Summary: "Compare exported Airframe variables with an offline Figma snapshot; exit 1 on drift.", Flags: []Flag{
			{Name: "snapshot", Arg: "FILE", Summary: "native mode file or collection folder under the project root; defaults to figma.snapshot"},
			{Name: "platform", Arg: "NAME", Summary: "configured platform emitting figma; defaults to figma.platform or the unique emitter"},
			{Name: "format", Arg: "F", Summary: "print as F: text, md or json"},
		}}, {Name: "connect", Summary: "Generate Code Connect templates from mapped components offline.", Flags: []Flag{
			{Name: "check", Summary: "list changes without writing and exit 1 when stale"},
			{Name: "json", Summary: "print a versioned report of changed paths and diagnostics"},
		}}},
	},
	{
		Name:    "import",
		Args:    "css <file>... | tokens-studio <folder|file> | resolver <file> | figma <folder|file>",
		Short:   "css|tokens-studio|resolver|figma [--dry-run] [--force] …",
		Summary: "Import CSS, Tokens Studio, DTCG resolver or native Figma variables into token files, proving equivalent resolution.",
		Flags: []Flag{
			{Name: "dry-run", Summary: "check the import, print what it would write, and write nothing"},
			{Name: "force", Summary: "overwrite existing token files, removing one the import no longer produces"},
			{Name: "base", Arg: "M", Summary: "Tokens Studio: choose base options with comma-separated axis:value pairs"},
			{Name: "tier-map", Arg: "F", Summary: "Tokens Studio: JSON token-path globs to tiers; Figma: JSON object containing explicit tiers array"},
			{Name: "json", Summary: "Figma: print mapping, proof and file report as JSON"},
			{Name: "plan-version", Arg: "V", Summary: "Figma: apply the exact version from a reviewed dry run"},
			{Name: "file-key", Arg: "K", Summary: "Figma: selected file key for file-scoped identity tracking"},
			{Name: "platform", Arg: "P", Summary: "Figma: configured platform for projection policy"},
			{Name: "mapping", Arg: "FILE", Summary: "Figma: explicit collection/name, mode, tier and type choices in JSON"},
		},
	},
	{
		Name:    "show",
		Args:    "<token|component>",
		Summary: "Print a token's tier, component, type, description, value per mode key and alias chain; or a component's ruling, tokens, owners, implementations and consumers.",
		Flags: []Flag{
			{Name: "component", Summary: "show the component of that name, even when a token has it too"},
			{Name: "json", Summary: "print the same as a JSON object"},
		},
	},
	{
		Name:    "find",
		Args:    "<query>...",
		Summary: "Rank the tokens that match a free-text query by their names, descriptions and components; exit 1 when none do.",
		Flags: []Flag{
			{Name: "limit", Arg: "N", Summary: "print at most N hits (default: 10)"},
			{Name: "type", Arg: "T", Summary: "keep only tokens of DTCG type T"},
			{Name: "file", Arg: "F", Summary: "keep only tokens the consumer file F (a path from here, inside the project) may read, saying why"},
			{Name: "retired", Summary: "include retired tokens"},
			{Name: "json", Summary: "print the hits as a JSON array"},
		},
	},
	{
		Name:    "usages",
		Args:    "<token>",
		Summary: "List every consumer read of a token, direct or through a wrapper, and the tokens that alias it.",
		Flags: []Flag{
			{Name: "json", Summary: "print the same as a JSON object"},
			{Name: "platform", Arg: "P", Summary: "list only the reads in platform P"},
			{Name: "transitive", Summary: "include downstream tokens and their consumer reads in each effective mode context"},
			{Name: "context", Arg: "M", Summary: "with --transitive, restrict axes with an axis:value mode key"},
		},
	},
	diffCommand,
	renameCommand,
	retireCommand,
	widgetCommand,
	extendsCommand,
	specimenCommand,
	contrastCommand,
	{
		Name:    "extract",
		Args:    "<board>",
		Summary: "List the patterns an HTML design comp repeats, with the properties and tokens each reads and whether a component models it.",
		Flags:   []Flag{{Name: "json", Summary: "print the same as a JSON object"}},
	},
	{
		Name:    "explain",
		Args:    "<rule-id|token>",
		Summary: "Print a rule's documentation, or show a token and which tiers may read it.",
	},
	{
		Name:    "rules",
		Summary: "List every rule ID: its default severity and summary.",
		Flags:   []Flag{{Name: "json", Summary: "print the rules as a versioned JSON report, each with its documentation page"}},
	},
	{
		Name:    "schema",
		Args:    "<kind>",
		Summary: "Print a JSON Schema: config (airframe.yaml), tokens, invariants, component, retired, lock (airframe.lock.json), or the output of find --json, usages --json, diff --format json (diff) or extends diff --format json (extends-diff).",
	},
	mcpCommand,
	skillsCommand,
	{
		Name:    "version",
		Summary: "Print airframe's version.",
	},
	hookCommand,
}

// handlers run each command by name.
var handlers = map[string]func(*invocation) int{
	"export figma":  runExportFigma,
	"figma diff":    runFigmaDiff,
	"figma connect": runFigmaConnect,
	"init":          runInit,
	"fmt":           runFmt,
	"lint":          runLint,
	"build":         runBuild,
	"import":        runImport,
	"show":          runShow,
	"usages":        runUsages,
	"contrast":      runContrast,
	"find":          runFind,
	"extract":       runExtract,
	"diff":          runDiff,
	"retire":        runRetire,
	"explain":       runExplain,
	"rules":         runRules,
	"schema":        runSchema,
	"version":       runVersion,
}

// selftestRun is the self-test lint --format gate runs; tests replace it.
var selftestRun = selftest.Run

// invocation is one parsed command line.
type invocation struct {
	cmd            Command
	root           string // --root, or "" to search from the working directory
	args           []string
	bools          map[string]*bool
	lists          map[string]*[]string
	stdin          io.Reader // read only by mcp and hook
	stdout, stderr io.Writer
	// offline loads the base from the cache only, never fetching it: the
	// editor hook's loads.
	offline bool
	// figmaSnapshot is an optional one-off native input excluded from authored token loading.
	figmaSnapshot string
	// warned is set once load has printed the load warnings, so a command
	// that loads twice prints them once.
	warned bool
}

// listValue is a flag that collects every value it is given.
type listValue struct{ values *[]string }

func (l listValue) String() string {
	if l.values == nil { // the zero value, which flag may make to print a default
		return ""
	}
	return strings.Join(*l.values, ",")
}

func (l listValue) Set(s string) error {
	*l.values = append(*l.values, s)
	return nil
}

// stickyWriter remembers the first error a write returns, and fails every
// write after it.
type stickyWriter struct {
	w   io.Writer
	err error
}

func (s *stickyWriter) Write(p []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	n, err := s.w.Write(p)
	s.err = err
	return n, err
}

// Main runs the command line args, which exclude the program name, and
// returns the exit status. Only mcp and hook read stdin. If writing to stdout
// fails, the command's output is incomplete, so Main reports the error and
// returns 2.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	out := &stickyWriter{w: stdout}
	code := dispatch(args, stdin, out, stderr)
	if out.err != nil {
		_, _ = fmt.Fprintf(stderr, "airframe: writing output: %v\n", out.err)
		return ExitUsage
	}
	return code
}

func dispatch(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	global := flag.NewFlagSet("airframe", flag.ContinueOnError)
	global.SetOutput(io.Discard)
	root := global.String("root", "", "")
	if err := global.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return ExitOK
		}
		_, _ = fmt.Fprintf(stderr, "airframe: %v\n", err)
		usage(stderr)
		return ExitUsage
	}
	rest := global.Args()
	if len(rest) == 0 {
		usage(stderr)
		return ExitUsage
	}
	if rest[0] == "help" {
		usage(stdout)
		return ExitOK
	}
	i := slices.IndexFunc(Commands, func(c Command) bool { return c.Name == rest[0] })
	if i < 0 {
		_, _ = fmt.Fprintf(stderr, "airframe: unknown command %s\n", rest[0])
		usage(stderr)
		return ExitUsage
	}
	cmd := Commands[i]
	if len(cmd.Subcommands) > 0 {
		var code int
		if cmd, code = subcommand(cmd, rest[1:], stdout, stderr); cmd.Name == "" {
			return code
		}
		rest = rest[1:]
	}
	inv := &invocation{
		cmd: cmd, root: *root, stdin: stdin, stdout: stdout, stderr: stderr,
		bools: map[string]*bool{}, lists: map[string]*[]string{},
	}
	flags := flag.NewFlagSet(inv.cmd.Name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	for _, f := range inv.cmd.Flags {
		if f.Arg == "" {
			inv.bools[f.Name] = flags.Bool(f.Name, false, f.Summary)
			continue
		}
		values := new([]string)
		inv.lists[f.Name] = values
		flags.Var(listValue{values}, f.Name, f.Summary)
	}
	// Flags may come after the arguments: parse, take one argument, and
	// parse what follows it, until the arguments run out or a "--" ends
	// the flags.
	for args := rest[1:]; ; {
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				commandUsage(stdout, inv.cmd)
				return ExitOK
			}
			return inv.usageError("%v", err)
		}
		left := flags.Args()
		if n := len(args) - len(left); n > 0 && args[n-1] == "--" {
			inv.args = append(inv.args, left...)
			break
		}
		if len(left) == 0 {
			break
		}
		inv.args = append(inv.args, left[0])
		args = left[1:]
	}
	for _, f := range inv.cmd.Flags {
		if f.Arg != "" && !f.Repeat && len(*inv.lists[f.Name]) > 1 {
			return inv.usageError("--%s given more than once", f.Name)
		}
	}
	return handlers[inv.cmd.Name](inv)
}

// subcommand resolves the group cmd's subcommand from args, the words after
// the group's name, and returns it named in full ("skills install"). When
// there is none to run it prints the group's usage, and returns a Command
// with no name and the exit status: 0 for help, 2 for a missing or unknown
// subcommand.
func subcommand(cmd Command, args []string, stdout, stderr io.Writer) (Command, int) {
	names := make([]string, len(cmd.Subcommands))
	for i, s := range cmd.Subcommands {
		names[i] = s.Name
	}
	if len(args) > 0 && slices.Contains([]string{"help", "-h", "-help", "--help"}, args[0]) {
		groupUsage(stdout, cmd)
		return Command{}, ExitOK
	}
	problem := "missing subcommand"
	if len(args) > 0 {
		if i := slices.Index(names, args[0]); i >= 0 {
			sub := cmd.Subcommands[i]
			sub.Name = cmd.Name + " " + sub.Name
			return sub, ExitOK
		}
		problem = "unknown subcommand " + args[0]
	}
	list := strings.Join(names, "")
	if len(names) > 1 {
		list = strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
	}
	_, _ = fmt.Fprintf(stderr, "airframe %s: %s; use %s\n", cmd.Name, problem, list)
	groupUsage(stderr, cmd)
	return Command{}, ExitUsage
}

// groupUsage writes a group's usage line and its subcommands.
func groupUsage(w io.Writer, cmd Command) {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "usage: airframe [--root D] %s <subcommand>\n\nSubcommands:\n", cmd.Name)
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	for _, s := range cmd.Subcommands {
		_, _ = fmt.Fprintf(tw, "  %s\t%s\n", s.Synopsis(), s.Summary)
	}
	_ = tw.Flush()
	_, _ = io.WriteString(w, b.String())
}

// usage writes the full usage. A group is listed as one line per
// subcommand.
func usage(w io.Writer) {
	var b strings.Builder
	b.WriteString("Usage: airframe [--root D] <command> [flags]\n\nCommands:\n")
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	for _, c := range Commands {
		if c.Hidden {
			continue
		}
		for _, s := range c.Subcommands {
			_, _ = fmt.Fprintf(tw, "  %s %s\t%s\n", c.Name, s.Synopsis(), s.Summary)
		}
		if len(c.Subcommands) > 0 {
			continue
		}
		syn := c.Synopsis()
		if c.Short != "" {
			syn = c.Name + " " + c.Short
		}
		_, _ = fmt.Fprintf(tw, "  %s\t%s\n", syn, c.Summary)
	}
	_ = tw.Flush()
	b.WriteString("\nFlags:\n")
	writeFlags(&b, GlobalFlags)
	b.WriteString("\nExit status: 0 clean, 1 findings or drift, 2 usage or I/O error.\n")
	_, _ = io.WriteString(w, b.String())
}

// commandUsage writes one command's usage line and its flags.
func commandUsage(w io.Writer, c Command) {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "usage: airframe [--root D] %s\n", c.Synopsis())
	if len(c.Flags) > 0 {
		b.WriteString("\n")
		writeFlags(&b, c.Flags)
	}
	_, _ = io.WriteString(w, b.String())
}

// writeFlags writes one aligned line per flag.
func writeFlags(w io.Writer, flags []Flag) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, f := range flags {
		_, _ = fmt.Fprintf(tw, "  %s\t%s\n", f.spelling(), f.Summary)
	}
	_ = tw.Flush()
}

// usageError reports a usage error and the command's usage line.
func (inv *invocation) usageError(format string, args ...any) int {
	_, _ = fmt.Fprintf(inv.stderr, "airframe %s: %s\n", inv.cmd.Name, fmt.Sprintf(format, args...))
	_, _ = fmt.Fprintf(inv.stderr, "usage: airframe [--root D] %s\n", inv.cmd.Synopsis())
	return ExitUsage
}

// fail reports an error that stopped the command.
func (inv *invocation) fail(err error) int {
	_, _ = fmt.Fprintf(inv.stderr, "airframe %s: %v\n", inv.cmd.Name, err)
	return ExitUsage
}

// noArgs reports a usage error, and returns false, if the command was
// given arguments.
func (inv *invocation) noArgs() bool {
	if len(inv.args) == 0 {
		return true
	}
	inv.usageError("%s takes no arguments", inv.cmd.Name)
	return false
}

// value is the value of the flag name, or "" when it was not given.
func (inv *invocation) value(name string) string {
	if v := *inv.lists[name]; len(v) > 0 {
		return v[len(v)-1]
	}
	return ""
}

// rootDir is the project root: --root when given (it must be a directory),
// else the nearest directory from the working directory up that holds
// airframe.yaml, else the working directory itself, where loading then
// reports config-missing.
func (inv *invocation) rootDir() (string, error) {
	if inv.root != "" {
		fi, err := os.Stat(inv.root)
		if err != nil {
			return "", err
		}
		if !fi.IsDir() {
			return "", fmt.Errorf("--root %s is not a directory", inv.root)
		}
		return inv.root, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for d := wd; ; {
		if _, err := os.Stat(filepath.Join(d, config.File)); err == nil {
			return d, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			return wd, nil
		}
		d = parent
	}
}

// load finds the project root and loads the project there. For every
// command but lint and JSON build, which report them in their output, the load warnings
// (loadWarnings) are written to stderr, once per run, and left out of
// the diagnostics returned, so a command that prints those on failure
// does not print them twice.
func (inv *invocation) load() (string, *project.Project, []diag.Diagnostic, error) {
	dir, err := inv.rootDir()
	if err != nil {
		return "", nil, nil, err
	}
	p, ds, err := loadDirWithFigmaSnapshot(dir, inv.offline, inv.figmaSnapshot)
	if err != nil {
		return "", nil, nil, err
	}
	if inv.cmd.Name != "lint" && !inv.isJSONBuild() {
		var warns []diag.Diagnostic
		ds = slices.DeleteFunc(ds, func(d diag.Diagnostic) bool {
			if slices.Contains(loadWarnings, d.Rule) && d.Severity == diag.Warn {
				warns = append(warns, d)
				return true
			}
			return false
		})
		if len(warns) > 0 && !inv.warned {
			inv.warned = true
			diag.WriteText(inv.stderr, warns, nil)
		}
	}
	return dir, p, ds, nil
}

// loadWarnings are the warnings loading reports that hold for every
// command, not only lint: a base read from AIRFRAME_EXTENDS_DIR in place
// of its pin, and a declared override the app never uses.
var loadWarnings = []string{"extends-local", "override-unused"}

// loadDir loads the project rooted at dir through project.DefaultBase,
// telling the base source dir's absolute path, so a base that is the
// project itself is refused and a repo given as a relative path is
// found. offline, when DefaultBase is the git-backed extends.Source,
// serves the base from the cache only.
func loadDir(dir string, offline bool) (*project.Project, []diag.Diagnostic, error) {
	return loadDirWithFigmaSnapshot(dir, offline, "")
}

func loadDirWithFigmaSnapshot(dir string, offline bool, snapshot string) (*project.Project, []diag.Diagnostic, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, err
	}
	src := project.DefaultBase
	if s, ok := src.(extends.Source); ok && offline {
		s.Offline = true
		src = s
	}
	return project.LoadWithFigmaSnapshot(os.DirFS(dir), src, abs, snapshot)
}

// writeFile is project.WriteFile: an atomic write through root.
var writeFile = project.WriteFile

// refuseLinks reports, and exits 1 for, a project-relative file in files
// that is a symbolic link: writing it would replace the link with a
// regular file. It is ExitOK when none is.
func (inv *invocation) refuseLinks(dir string, files map[string][]byte) int {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer func() { _ = root.Close() }()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		fi, err := root.Lstat(filepath.FromSlash(name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return inv.fail(err)
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			_, _ = fmt.Fprintf(inv.stderr, "airframe %s: %s is a symbolic link; edit the file it points to, or replace the link with the file, first. Nothing was written.\n", inv.cmd.Name, name)
			return ExitFindings
		}
	}
	return ExitOK
}

// lf is b with CRLF line endings made LF, as the formatter and emitters
// write them.
func lf(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }

// hasErrors reports whether any of ds is an error.
func hasErrors(ds []diag.Diagnostic) bool {
	return slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Severity == diag.Error })
}

func runInit(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	profile := inv.value("profile")
	if profile == "" {
		profile = scaffold.Default
	}
	files, ok := scaffold.Files(profile)
	if !ok {
		return inv.usageError("unknown profile %s; use %s", profile, strings.Join(scaffold.Profiles(), ", "))
	}
	dir := inv.root
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return inv.fail(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer func() { _ = root.Close() }()
	names := slices.Sorted(maps.Keys(files))
	// Check every path first, so init writes all of the profile or nothing.
	var existing []string
	for _, name := range names {
		_, err := root.Lstat(filepath.FromSlash(name))
		switch {
		case err == nil:
			existing = append(existing, name)
		case !errors.Is(err, fs.ErrNotExist):
			return inv.fail(err)
		}
	}
	if len(existing) > 0 {
		_, _ = fmt.Fprintf(inv.stderr, "airframe init: already exist, and init never overwrites: %s\n",
			strings.Join(existing, ", "))
		return ExitUsage
	}
	for _, name := range names {
		if err := writeFile(root, name, files[name]); err != nil {
			return inv.fail(err)
		}
		_, _ = fmt.Fprintln(inv.stdout, name)
	}
	// Build once, so the new project starts clean.
	p, ds, err := loadDir(dir, false)
	if err != nil {
		return inv.fail(err)
	}
	return inv.build(dir, p, ds, nil, false)
}

func runFmt(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	dir, p, ds, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	if p == nil { // the config could not be read, so nothing can be formatted
		diag.WriteText(inv.stderr, ds, nil)
		return ExitFindings
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer func() { _ = root.Close() }()
	check := *inv.bools["check"]
	code := ExitOK
	wrote := false
	for _, name := range format.Paths(p) {
		src := p.Sources[name]
		got, err := format.File(name, src)
		if err != nil {
			_, _ = fmt.Fprintf(inv.stderr, "%s: %v\n", name, err)
			code = ExitFindings
			continue
		}
		if bytes.Equal(got, lf(src)) { // CRLF-only differences stay as they are
			continue
		}
		if check {
			code = ExitFindings
		} else if err := writeFile(root, name, got); err != nil {
			return inv.fail(err)
		} else {
			wrote = true
		}
		_, _ = fmt.Fprintln(inv.stdout, name)
	}
	if wrote {
		inv.hintBuild(dir)
	}
	return code
}

// hintBuild tells the user, on stderr, to run airframe build when the
// project in dir loads cleanly and an output build would write differs
// from the file on disk: fmt leaves the outputs alone, and lint would
// report them as emitted-stale. It is only a hint: it changes no exit
// status, and says nothing when the project does not load or build.
func (inv *invocation) hintBuild(dir string) {
	p, ds, err := loadDir(dir, inv.offline)
	if err != nil || p == nil || hasErrors(ds) {
		return
	}
	gen, bds := emit.Build(p, nil)
	if hasErrors(bds) {
		return
	}
	n := 0
	for name, want := range gen {
		if disk, err := fs.ReadFile(p.FS, name); err != nil || !bytes.Equal(lf(disk), want) {
			n++
		}
	}
	if n > 0 {
		_, _ = fmt.Fprintf(inv.stderr, "hint: %d generated %s out of date; run airframe build\n", n, plural(n, "output is", "outputs are"))
	}
}

func runLint(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	strict := *inv.bools["strict"]
	form := inv.value("format")
	if *inv.bools["json"] {
		if form != "" && form != "json" {
			return inv.usageError("--json and --format %s disagree", form)
		}
		form = "json"
	}
	if form == "" {
		form = "text"
	}
	if !slices.Contains(lintFormats, form) {
		return inv.usageError("unknown format %s; use %s", form, strings.Join(lintFormats, ", "))
	}
	var st selftest.Result
	if form == "gate" {
		st = selftestRun()
	}
	dir, p, ds, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	res := report.Lint(p, ds, lint.Options{Strict: strict})
	if res.Err != nil { // an I/O failure: the findings are incomplete
		return inv.fail(res.Err)
	}
	files := 0
	if p == nil {
		if _, err := os.Stat(filepath.Join(dir, config.File)); err == nil {
			files = 1
		}
	} else {
		// The consumer files are read by the consumer rules, not loaded
		// with the project, so they are counted apart: a file both hold
		// counts once.
		read := map[string]bool{}
		for f := range p.Sources {
			read[f] = true
		}
		for _, f := range res.ConsumerFiles {
			read[f] = true
		}
		files = len(read)
	}
	switch form {
	case "json":
		_ = diag.WriteJSON(inv.stdout, res.Diagnostics) // a write error is Main's to report
	case "github":
		diag.WriteGitHub(inv.stdout, res.Diagnostics)
	case "gate":
		_ = gate.Write(inv.stdout, res, st, files)
	default:
		diag.WriteText(inv.stdout, res.Diagnostics, res.Tallies)
	}
	if res.Errors > 0 || (strict && res.Warnings > 0) || (form == "gate" && !st.OK) {
		return ExitFindings
	}
	return ExitOK
}

func runBuild(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	dir, p, ds, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	filter := *inv.lists["platform"]
	if p != nil {
		known := []string{emit.FigmaConnectFormat}
		for _, pl := range p.Config.Platforms {
			known = append(known, pl.Name)
			known = append(known, pl.Emit...)
		}
		slices.Sort(known)
		known = slices.Compact(known)
		for _, f := range filter {
			if !slices.Contains(known, f) {
				return inv.usageError("unknown platform %s; use %s", f, strings.Join(known, ", "))
			}
		}
	}
	return inv.build(dir, p, ds, filter, *inv.bools["check"])
}

// build writes, or with check lists, every output the filter selects that
// differs from the file on disk (CRLF line endings do not count); a missing
// output is stale, any other read error stops the build (exit 2). It
// refuses a project that did not load cleanly: building from what was read
// would drop the rest. A failing emitter is reported on stderr and fails
// the run; the other outputs are still written.
func (inv *invocation) build(dir string, p *project.Project, ds []diag.Diagnostic, filter []string, check bool) (code int) {
	output := newBuildOutput(inv, check)
	defer func() { code = output.finish(code) }()
	if p == nil || hasErrors(ds) {
		output.findings(ds)
		return ExitFindings
	}
	if output.isJSON {
		output.findings(ds)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return output.fail(err)
	}
	defer func() { _ = root.Close() }()
	gen, bds := emit.Build(p, filter)
	code = ExitOK
	if len(bds) > 0 {
		output.findings(bds)
	}
	// A warning (an emit-axis-fixed axis) is reported but does not fail
	// the build.
	if slices.ContainsFunc(bds, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		code = ExitFindings
	}
	names := slices.Sorted(maps.Keys(gen))
	if !check && emit.HasStudioOutputs(p) && slices.Contains(names, emit.LockFile) {
		// The last accepted Studio baseline must describe outputs that have
		// actually been written, even when a preceding file write fails.
		names = slices.DeleteFunc(names, func(name string) bool { return name == emit.LockFile })
		names = append(names, emit.LockFile)
	}
	for _, name := range names {
		// A missing output is stale; any other read error stops the build.
		disk, err := fs.ReadFile(p.FS, name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return output.fail(err)
		}
		if err == nil && bytes.Equal(lf(disk), gen[name]) {
			continue
		}
		if check {
			output.stale(name)
			code = ExitFindings
			continue
		}
		if err := writeFile(root, name, gen[name]); err != nil {
			return output.fail(err)
		}
		output.written(name)
	}
	if !hasErrors(bds) && (len(filter) == 0 || slices.Contains(filter, emit.FigmaConnectFormat)) {
		stale, err := emit.StaleFigmaConnect(p, gen)
		if err != nil {
			return output.fail(err)
		}
		for _, file := range stale {
			if check {
				output.stale(file)
				code = ExitFindings
				continue
			}
			if err := root.Remove(file); err != nil {
				return output.fail(err)
			}
			output.removed(file)
		}
	}
	// A lock left behind once extends is dropped is stale too. When it is
	// airframe's own, --check names it and an unfiltered build removes it;
	// any other file there is only warned about.
	var warns []diag.Diagnostic
	if len(filter) == 0 {
		stale, ours, err := emit.StaleLock(p)
		if err != nil {
			return output.fail(err)
		}
		switch {
		case stale && ours && check:
			output.stale(emit.LockFile)
			code = ExitFindings
		case stale && ours:
			if err := root.Remove(emit.LockFile); err != nil {
				output.failure(fmt.Sprintf("remove stale %s: %v; delete it by hand", emit.LockFile, err))
				code = ExitUsage
			} else {
				output.removed(emit.LockFile)
			}
		case stale:
			warns = append(warns, diag.Diagnostic{
				Rule: "emitted-stale", Severity: diag.Warn, File: emit.LockFile,
				Message: lint.StaleLockMessage(false), Docs: diag.DocsURL("emitted-stale"),
			})
		}
	}
	// A colorset no token makes any more is stale too. --check names it;
	// build removes it through the root, unless it holds a file airframe
	// did not write, which keeps the folder whole and is warned about.
	stale, err := emit.StaleColorsets(p.FS, gen)
	if err != nil {
		return output.fail(err)
	}
	if check {
		for _, name := range stale {
			output.stale(name)
			code = ExitFindings
		}
		if len(warns) > 0 {
			output.findings(warns)
		}
		return code
	}
	remove, keep, err := planRemovals(p.FS, stale)
	if err != nil {
		return output.fail(err)
	}
	for _, s := range remove {
		if err := removeStale(root, s.Dir, s.Files); err != nil {
			output.failure(fmt.Sprintf("remove stale colorset %s: %v; delete it by hand", s.Dir, err))
			code = ExitUsage
			continue
		}
		output.removed(s.Dir)
	}
	for _, s := range keep {
		warns = append(warns, diag.Diagnostic{
			Rule: "emitted-stale", Severity: diag.Warn, File: s.Dir,
			Message: fmt.Sprintf("%s is stale: no token makes this colorset, but it holds files airframe did not write (%s), so build keeps it — delete it by hand",
				s.Dir, strings.Join(s.Foreign, ", ")),
			Docs: diag.DocsURL("emitted-stale"),
		})
	}
	if len(warns) > 0 {
		output.findings(warns)
	}
	return code
}

// orNone is s, or "-" when s is empty.
func orNone(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// layerTag is the "  [base]" suffix of a base token's header line, or "".
func layerTag(layer string) string {
	if layer == "" {
		return ""
	}
	return "  [" + layer + "]"
}

// writeShown writes s as show's text output.
func writeShown(w io.Writer, s report.Token) {
	var b strings.Builder
	fmt.Fprintf(&b, "%s%s\ntier: %s\ncomponent: %s\ntype: %s\ndescription: %s\nvalues:\n",
		s.Name, layerTag(s.Layer), orNone(s.Tier), orNone(s.Component), orNone(s.Type), orNone(s.Description))
	for _, v := range s.Values {
		fmt.Fprintf(&b, "  %s: %s\n", v.Key, orNone(v.Value))
		if len(v.Chain) < 2 && v.Problem == "" {
			if v.Resolved != "" && v.Resolved != v.Value {
				// A composite whose parts alias: its literal parts.
				fmt.Fprintf(&b, "    resolved: %s\n", v.Resolved)
			}
			continue
		}
		end := v.Resolved
		if v.Problem != "" {
			end = "? (" + v.Problem + ")"
		}
		fmt.Fprintf(&b, "    chain: %s → %s\n", strings.Join(v.Chain, " → "), end)
	}
	_, _ = io.WriteString(w, b.String())
}

// lookupToken finds the token name names, written with "-" or with the
// DTCG path's ".". It returns nil and, when one is close, a suggestion.
func lookupToken(set *tokens.Set, name string) (*tokens.Token, string) {
	if set == nil {
		return nil, ""
	}
	if t := report.LookupToken(set, name); t != nil {
		return t, ""
	}
	return nil, closest(name, slices.Collect(maps.Keys(set.Tokens)))
}

// closest is the name in names nearest to name, within two edits, the
// first in sorted order on a tie; "" when none is that close.
func closest(name string, names []string) string {
	best, bestD := "", 3
	for _, n := range slices.Sorted(slices.Values(names)) {
		if d := levenshtein(name, n); d < bestD {
			best, bestD = n, d
		}
	}
	return best
}

// unknownName is show's message for a name that is neither looked-up kind,
// with the closest candidate when one is near.
func unknownName(what, name string, candidates []string) string {
	msg := "unknown " + what + " " + name
	if s := closest(name, candidates); s != "" {
		msg += "; did you mean " + s + "?"
	}
	return msg
}

// levenshtein is the edit distance between a and b, by rune.
func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// loadToken loads the project and finds the named token. On failure it
// reports why and returns a nil token with the exit status.
func (inv *invocation) loadToken(name string) (*project.Project, *tokens.Token, int) {
	_, p, ds, err := inv.load()
	if err != nil {
		return nil, nil, inv.fail(err)
	}
	if p == nil {
		diag.WriteText(inv.stderr, ds, nil)
		return nil, nil, ExitFindings
	}
	t, suggestion := lookupToken(p.Tokens, name)
	if t == nil {
		msg := "unknown token " + name
		if inv.cmd.Name == "explain" {
			msg = "unknown rule or token " + name
		}
		if suggestion != "" {
			msg += "; did you mean " + suggestion + "?"
		}
		_, _ = fmt.Fprintf(inv.stderr, "airframe %s: %s\n", inv.cmd.Name, msg)
		return nil, nil, ExitFindings
	}
	return p, t, ExitOK
}

func runShow(inv *invocation) int {
	if len(inv.args) != 1 {
		return inv.usageError("show takes one token or component name")
	}
	name := inv.args[0]
	_, p, ds, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	if p == nil {
		diag.WriteText(inv.stderr, ds, nil)
		return ExitFindings
	}
	forced := *inv.bools["component"]
	c := p.Components[name]
	if forced {
		if c == nil {
			_, _ = fmt.Fprintf(inv.stderr, "airframe show: %s\n", unknownName("component", name, slices.Collect(maps.Keys(p.Components))))
			return ExitFindings
		}
		return inv.runShowComponent(p, c)
	}
	t, _ := lookupToken(p.Tokens, name)
	if t == nil {
		if c != nil {
			return inv.runShowComponent(p, c)
		}
		names := slices.Collect(maps.Keys(p.Components))
		if p.Tokens != nil {
			names = append(names, slices.Collect(maps.Keys(p.Tokens.Tokens))...)
		}
		_, _ = fmt.Fprintf(inv.stderr, "airframe show: %s\n", unknownName("token or component", name, names))
		return ExitFindings
	}
	if c != nil {
		// stderr, so --json stays one document.
		_, _ = fmt.Fprintf(inv.stderr, "(also a component: airframe show --component %s)\n", name)
	}
	s := report.DescribeToken(p.Tokens, t)
	s.Layer = p.LayerName(t)
	if *inv.bools["json"] {
		enc := json.NewEncoder(inv.stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		_ = enc.Encode(s) // a write error is Main's to report
		return ExitOK
	}
	writeShown(inv.stdout, s)
	return ExitOK
}

func runExplain(inv *invocation) int {
	if len(inv.args) != 1 {
		return inv.usageError("explain takes one rule ID or token name")
	}
	arg := inv.args[0]
	if page, ok := docs.Rule(arg); ok {
		_, _ = fmt.Fprintf(inv.stdout, "%s\n%s\n", report.PageBody(page), diag.DocsURL(arg))
		return ExitOK
	}
	p, t, code := inv.loadToken(arg)
	if t == nil {
		return code
	}
	shown := report.DescribeToken(p.Tokens, t)
	shown.Layer = p.LayerName(t)
	writeShown(inv.stdout, shown)
	readers := "- (no tier)"
	if t.Tier != "" {
		tier, ok := p.Config.Tiers[t.Tier]
		switch {
		case !ok:
			readers = "- (tier " + t.Tier + " is not configured)"
		case len(tier.ReadableBy) == 0:
			readers = "- (no tier may read it)"
		default:
			readers = strings.Join(tier.ReadableBy, ", ")
		}
	}
	_, _ = fmt.Fprintf(inv.stdout, "readable by: %s\n", readers)
	return ExitOK
}

// runRules lists every rule ID as a table or, with --json, as
// {"version":1,"rules":[…]}. It needs no project.
func runRules(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	doc := report.Rules()
	if *inv.bools["json"] {
		enc := json.NewEncoder(inv.stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		_ = enc.Encode(doc) // a write error is Main's to report
		return ExitOK
	}
	rules := doc.Rules
	tw := tabwriter.NewWriter(inv.stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "RULE\tDEFAULT\tSUMMARY")
	for _, r := range rules {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\n", r.ID, r.Default, r.Summary)
	}
	_ = tw.Flush()
	return ExitOK
}

func runSchema(inv *invocation) int {
	if len(inv.args) != 1 {
		return inv.usageError("schema takes one argument")
	}
	data, ok := schema.Source(inv.args[0])
	if !ok {
		return inv.usageError("unknown schema %s; use %s", inv.args[0], strings.Join(schema.Kinds, ", "))
	}
	_, _ = inv.stdout.Write(data)
	return ExitOK
}

func runVersion(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	_, _ = fmt.Fprintf(inv.stdout, "airframe %s\n", version.Version)
	return ExitOK
}
