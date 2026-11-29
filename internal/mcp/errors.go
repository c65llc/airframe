// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Error results are not fenced, so their text must never carry project
// content: a token name, a component file, a parser's quote of a line or a
// "did you mean" that names a token could hold instructions. Only messages
// the server wrote, which quote at most the caller's own arguments, reach
// the model as they are; every other error is replaced by a fixed sentence
// for its kind. The audit line keeps the original, for the person reading
// the log.

// toolError is a message the server wrote for the caller.
type toolError string

func (e toolError) Error() string { return string(e) }

// failf is a toolError.
func failf(format string, args ...any) error { return toolError(fmt.Sprintf(format, args...)) }

// twoVoiced is an error of the functions this package exports for other
// callers (Find, Show, PlanTokenSet, …): Error is neutral, naming no MCP
// tool, and inMCP is what the MCP tools say instead, pointing at their own
// tools. forMCP picks the MCP voice.
type twoVoiced struct{ neutral, inMCP string }

func (e twoVoiced) Error() string { return e.neutral }

// voiced is a twoVoiced error: the neutral message, then the MCP one.
func voiced(neutral, inMCP string) error { return twoVoiced{neutral, inMCP} }

// forMCP is err as an MCP tool returns it: a twoVoiced error in its MCP
// voice, any other unchanged.
func forMCP(err error) error {
	var v twoVoiced
	if errors.As(err, &v) {
		return toolError(v.inMCP)
	}
	return err
}

// public is the text of err that may go to the model; git, when not nil,
// gives the text of airframe_diff's own errors.
func public(err error, git Git) string {
	var te toolError
	if errors.As(err, &te) {
		return te.Error()
	}
	if git != nil {
		if text, ok := git.Public(err); ok {
			return text
		}
	}
	return "the server could not read or write the project's files; check that the project directory is readable and writable, then retry"
}

// argsError is the text for arguments that do not decode: the argument
// named, never Go's type names.
func argsError(err error) error {
	var typeErr *json.UnmarshalTypeError
	msg := err.Error()
	switch {
	case errors.As(err, &typeErr) && typeErr.Field != "":
		return failf("invalid arguments: %s has the wrong type; tools/list gives each tool's input schema", typeErr.Field)
	case strings.HasPrefix(msg, "json: unknown field "):
		return failf("invalid arguments: unknown argument %s; tools/list gives each tool's input schema", strings.TrimPrefix(msg, "json: unknown field "))
	}
	return failf("invalid arguments: they must be a JSON object; tools/list gives each tool's input schema")
}
