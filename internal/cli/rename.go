// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/rename"
)

// renameCommand is rename's entry in Commands.
var renameCommand = Command{
	Name:    "rename",
	Args:    "<old> <new>",
	Summary: "Rename a token in its token files, airframe.yaml, components, invariants and every platform's consumer files, then rebuild; refuses a rename that would not load, build or rewrite every reference.",
	Flags: []Flag{
		{Name: "path", Arg: "a.b.c", Summary: "the new token's DTCG path (default: new split on \"-\", when old's path is old split on \"-\")"},
		{Name: "dry-run", Summary: "print the edits, moves, manual items and the stale colorsets it would remove or keep, and write nothing"},
		{Name: "allow-manual", Summary: "write the rename even though some references are left to finish by hand, listing them"},
		{Name: "base", Summary: "follow a rename made in the extended base: rewrite this project's references only"},
	},
}

// runRename plans the whole rename first (rename.Codemod, or
// rename.FollowBase with --base), then writes every source and consumer
// file it changes, then regenerates the outputs as build does. With
// --base the project may load with errors where it still reads old,
// which FollowBase judges. A refused plan, a plan with manual items and no
// --allow-manual, or a planned file changed on disk since it was read
// exits 1 and writes nothing.
func runRename(inv *invocation) int {
	if len(inv.args) != 2 {
		return inv.usageError("rename takes <old> <new>")
	}
	old, new := inv.args[0], inv.args[1]
	follow := *inv.bools["base"]
	if follow && inv.value("path") != "" {
		return inv.usageError("--path does not apply to --base: the new token's path is the base's")
	}
	dir, p, ds, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	if p == nil || (!follow && hasErrors(ds)) {
		diag.WriteText(inv.stderr, ds, nil)
		return ExitFindings
	}
	var pl *rename.EditPlan
	if follow {
		pl, err = rename.FollowBase(p, old, new)
	} else {
		pl, err = rename.Codemod(p, old, new, inv.value("path"))
	}
	var refusal *rename.Refusal
	if errors.As(err, &refusal) {
		_, _ = fmt.Fprintf(inv.stderr, "airframe %s\n", refusal.Msg)
		diag.WriteText(inv.stderr, refusal.Diagnostics, nil)
		return ExitFindings
	}
	if err != nil {
		return inv.fail(err)
	}
	dry := *inv.bools["dry-run"]
	verb := "renaming"
	if dry {
		verb = "would rename"
	}
	if follow {
		_, _ = fmt.Fprintf(inv.stdout, "%s %s to %s in this project's references, following base %s (path %s)\n", verb, old, new,
			p.Base.Name, strings.Join(pl.NewPath, "."))
	} else {
		_, _ = fmt.Fprintf(inv.stdout, "%s %s to %s (path %s → %s)\n", verb, old, new,
			strings.Join(pl.OldPath, "."), strings.Join(pl.NewPath, "."))
	}
	writePlan(inv.stdout, pl)
	files := maps.Clone(pl.Files)
	maps.Copy(files, pl.Consumers)
	if c := inv.refuseLinks(dir, files); c != ExitOK {
		return c
	}
	stale, err := staleByRename(p, pl)
	if err != nil {
		return inv.fail(err)
	}
	remove, keep, err := planRemovals(p.FS, stale)
	if err != nil {
		return inv.fail(err)
	}
	if dry {
		for _, s := range remove {
			_, _ = fmt.Fprintln(inv.stdout, "would remove", s.dir)
		}
		for _, s := range keep {
			_, _ = fmt.Fprintln(inv.stdout, "would keep", s.kept())
		}
		return ExitOK
	}
	if len(pl.Manual) > 0 && !*inv.bools["allow-manual"] {
		_, _ = fmt.Fprintf(inv.stderr, "airframe rename: %d reference(s) are left to finish by hand (manual, above); nothing was written. Pass --allow-manual to write the rest.\n", len(pl.Manual))
		return ExitFindings
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer func() { _ = root.Close() }()
	// The plan was made from what was read: a file changed on disk since
	// would be overwritten with edits made to its old bytes.
	for _, name := range slices.Sorted(maps.Keys(files)) {
		was, ok := pl.ConsumerSources[name]
		if !ok {
			was = p.Sources[name]
		}
		now, err := fs.ReadFile(root.FS(), name)
		if err != nil {
			return inv.fail(err)
		}
		if !bytes.Equal(now, was) {
			_, _ = fmt.Fprintf(inv.stderr, "airframe rename: %s changed since it was read; nothing was written\n", name)
			return ExitFindings
		}
	}
	renamed, err := writeStaged(root, files)
	for _, name := range renamed {
		_, _ = fmt.Fprintln(inv.stdout, "wrote", name)
	}
	if err != nil {
		if len(renamed) > 0 {
			_, _ = fmt.Fprintf(inv.stderr, "airframe rename: %v; %d of %d file(s) were already written (listed above), the rest were not\n",
				err, len(renamed), len(files))
		} else {
			_, _ = fmt.Fprintf(inv.stderr, "airframe rename: %v; nothing was written\n", err)
		}
		return ExitUsage
	}

	_, p, ds, err = inv.load()
	if err != nil {
		return inv.fail(err)
	}
	// The sources are written: a colorset that cannot be removed is
	// warned about, and the outputs are still regenerated.
	failed := false
	for _, s := range remove {
		if err := removeStale(root, s.dir, s.files); err != nil {
			_, _ = fmt.Fprintf(inv.stderr, "airframe rename: remove stale colorset %s: %v; delete it by hand\n", s.dir, err)
			failed = true
			continue
		}
		_, _ = fmt.Fprintln(inv.stdout, "removed", s.dir)
	}
	for _, s := range keep {
		_, _ = fmt.Fprintf(inv.stderr, "airframe rename: kept %s\n", s.kept())
	}
	code := inv.build(dir, p, ds, nil, false)
	if len(pl.Manual) > 0 {
		_, _ = fmt.Fprintf(inv.stdout, "%d reference(s) left to finish by hand (manual, above)\n", len(pl.Manual))
	}
	if failed {
		return ExitUsage
	}
	return code
}

// staleDir is a stale colorset folder: files are the entries airframe may
// remove with it (its Contents.json, when airframe wrote it, and any
// dotfile, such as Finder's .DS_Store), foreign the entries it did not
// write.
type staleDir struct {
	dir            string
	files, foreign []string
}

func (s staleDir) kept() string {
	return fmt.Sprintf("%s: it holds files airframe did not write (%s)", s.dir, strings.Join(s.foreign, ", "))
}

// planRemovals reads each stale colorset folder before anything is
// written. One holding only the Contents.json airframe wrote and dotfiles
// is to be removed; one holding anything else is kept, untouched. A
// Contents.json airframe did not write (Xcode's, for a colour added by
// hand to the catalog folder) is the user's, so it keeps its folder.
func planRemovals(fsys fs.FS, dirs []string) (remove, keep []staleDir, err error) {
	for _, d := range dirs {
		entries, err := fs.ReadDir(fsys, d)
		if err != nil {
			return nil, nil, err
		}
		s := staleDir{dir: d}
		for _, e := range entries {
			n := e.Name()
			ours := e.Type().IsRegular() && strings.HasPrefix(n, ".")
			if e.Type().IsRegular() && n == "Contents.json" {
				b, err := fs.ReadFile(fsys, d+"/"+n)
				if err != nil {
					return nil, nil, err
				}
				ours = emit.AuthoredByAirframe(b)
			}
			if ours {
				s.files = append(s.files, n)
			} else {
				s.foreign = append(s.foreign, n)
			}
		}
		if len(s.foreign) > 0 {
			keep = append(keep, s)
		} else {
			remove = append(remove, s)
		}
	}
	return remove, keep, nil
}

// staleByRename lists the colorset folders the rename makes stale: those
// no token makes once it is applied (pl.After, read over the disk) that
// were not stale before. They are the old name's, and the rename's to
// remove, planned before anything is written so a dry run can list them;
// the build that follows removes any other stale colorset.
func staleByRename(p *project.Project, pl *rename.EditPlan) ([]string, error) {
	gen, _ := emit.Build(p, nil) // it builds: Codemod checked
	before, err := emit.StaleColorsets(p.FS, gen)
	if err != nil {
		return nil, err
	}
	gen, _ = emit.Build(pl.After, nil)
	after, err := emit.StaleColorsets(pl.After.FS, gen)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(after, func(d string) bool { return slices.Contains(before, d) }), nil
}

// removeStale is removeColorset; a test replaces it to fail.
var removeStale = removeColorset

// removeColorset removes the generated colorset folder dir: files, the
// entries planRemovals found safe to remove, then the folder, which must
// then be empty, so a file the user added there since is never removed.
func removeColorset(root *os.Root, dir string, files []string) error {
	d := filepath.FromSlash(dir)
	for _, f := range files {
		if err := root.Remove(filepath.Join(d, f)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return root.Remove(d)
}

// writePlan prints a plan: one line per edit, file:line:col  old → new;
// then each move, file:line  move from → to, noting a move that changes
// the emitted order; then each manual item,
// file:line  manual: message.
func writePlan(w io.Writer, pl *rename.EditPlan) {
	var b strings.Builder
	for _, e := range pl.Edits {
		fmt.Fprintf(&b, "%s:%d:%d  %s → %s\n", e.File, e.Line, e.Col, e.Old, e.New)
	}
	for _, m := range pl.Moves {
		note := ""
		if m.Reordered {
			note = " (appended to its new group: the emitted order changes)"
		}
		fmt.Fprintf(&b, "%s:%d  move %s → %s%s\n", m.File, m.Line, m.From, m.To, note)
	}
	for _, m := range pl.Manual {
		fmt.Fprintf(&b, "%s:%d  manual: %s\n", m.File, m.Line, m.Message)
	}
	_, _ = io.WriteString(w, b.String())
}

// writeStaged and stageFile are project.WriteStaged and project.StageFile.
var (
	writeStaged = project.WriteStaged
	stageFile   = project.StageFile
)

// Registered here, not in the handlers literal, to keep that table's diff
// small while sibling commands land.
func init() { handlers["rename"] = runRename }
