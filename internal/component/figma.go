// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

const figmaLinkProblem = "figma must be an HTTPS Figma design or file URL with one numeric node-id"
const figmaLinkRecovery = "copy the component's link from Figma and retry"

var (
	figmaFileKey = regexp.MustCompile(`^[A-Za-z0-9]{1,128}$`)
	figmaNodeID  = regexp.MustCompile(`^[0-9]+[:-][0-9]+$`)
)

// FigmaNode identifies one node in a design file or branch, with the node ID
// in Figma's canonical numeric colon form.
type FigmaNode struct {
	FileKey string
	ID      string
}

// ParseFigmaComponentURL validates a copied Figma component node URL without
// accessing the network. A branch node belongs to the branch's own file key.
// A nil error guarantees a single canonical node ID and a safe Figma origin.
func ParseFigmaComponentURL(raw string) (FigmaNode, error) {
	invalid := errors.New(figmaLinkProblem + "; " + figmaLinkRecovery)
	if len(raw) == 0 || len(raw) > 4096 || strings.ContainsFunc(raw, unicode.IsSpace) {
		return FigmaNode{}, invalid
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || (u.Host != "figma.com" && u.Host != "www.figma.com") {
		return FigmaNode{}, invalid
	}
	parts := strings.Split(strings.TrimPrefix(u.EscapedPath(), "/"), "/")
	if len(parts) < 2 || (parts[0] != "design" && parts[0] != "file") || !figmaFileKey.MatchString(parts[1]) {
		return FigmaNode{}, invalid
	}
	key := parts[1]
	if len(parts) > 2 && parts[2] == "branch" {
		if len(parts) < 4 || len(parts) > 5 || !figmaFileKey.MatchString(parts[3]) {
			return FigmaNode{}, invalid
		}
		key = parts[3]
	} else if len(parts) > 3 {
		return FigmaNode{}, invalid
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return FigmaNode{}, invalid
	}
	for parameter := range query {
		// Match the suite's copied design links. Authentication parameters
		// never belong in a committed component mapping or its reports.
		switch parameter {
		case "node-id", "t", "m", "mode", "viewport", "scaling", "page-id", "p", "type", "starting-point-node-id", "show-proto-sidebar", "hide-ui":
		default:
			return FigmaNode{}, invalid
		}
	}
	ids := query["node-id"]
	if len(ids) != 1 || !figmaNodeID.MatchString(ids[0]) {
		return FigmaNode{}, invalid
	}
	return FigmaNode{FileKey: key, ID: strings.Replace(ids[0], "-", ":", 1)}, nil
}
