// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	inventory "github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
)

// FigmaConnectFormat selects the component templates independently of token outputs.
const FigmaConnectFormat = "figma-connect"

var connectPlatform = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)
var connectIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// FigmaConnect emits one deterministic template per supported implementation of
// a component with a Figma mapping. Implementation files remain the source of
// truth; the generator never reads or publishes a Figma document.
func FigmaConnect(p *project.Project) (map[string][]byte, []diag.Diagnostic) {
	files := map[string][]byte{}
	var findings []diag.Diagnostic
	for _, id := range slices.Sorted(maps.Keys(p.Components)) {
		c := p.Components[id]
		if c.Figma == "" || c.Base {
			continue
		}
		for _, platform := range slices.Sorted(maps.Keys(c.Implementations)) {
			source := c.Implementations[platform]
			if strings.HasPrefix(source, "n/a:") {
				continue
			}
			extension := strings.ToLower(path.Ext(source))
			if !slices.Contains([]string{".jsx", ".tsx", ".swift", ".kt", ".xaml"}, extension) {
				continue
			}
			name := strings.TrimSuffix(path.Base(source), path.Ext(source))
			if !connectIdentifier.MatchString(name) {
				name = Pascal(id)
			}
			if !connectPlatform.MatchString(platform) || !connectPlatform.MatchString(id) || !connectIdentifier.MatchString(name) || !fs.ValidPath(source) || strings.Contains(source, `\`) || strings.ContainsFunc(source, func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }) {
				findings = append(findings, diag.Diagnostic{
					Rule: "emit-failed", Severity: diag.Error, File: c.File,
					Line: c.LineOf("implementations." + platform), Path: "implementations." + platform,
					Message: "Code Connect requires a safe platform name, component identifier and repository-relative implementation path; fix the implementation declaration",
					Docs:    diag.DocsURL("emit-failed"),
				})
				continue
			}
			file := path.Join(p.Config.Content, "generated", FigmaConnectFormat, platform, id+".figma.ts")
			files[file] = connectTemplate(p, c, platform, source, name, extension)
		}
	}
	return files, findings
}

func connectTemplate(p *project.Project, c *inventory.Component, platform, source, name, extension string) []byte {
	var out strings.Builder
	fmt.Fprintf(&out, "// url=%s\n// source=%s\n// component=%s\n// %s\n", c.Figma, source, name, header(p))
	out.WriteString("import figma from 'figma'\n\n")
	var props map[string]inventory.Property
	if c.Contract != nil {
		props = c.Contract.Properties
	}
	hasMapped := slices.ContainsFunc(slices.Collect(maps.Values(props)), func(prop inventory.Property) bool { return prop.Type != "integer" })
	if hasMapped {
		out.WriteString("const instance = figma.selectedInstance\n")
	}
	for _, key := range slices.Sorted(maps.Keys(props)) {
		prop := props[key]
		accessor := ""
		switch prop.Type {
		case "integer":
			fmt.Fprintf(&out, "// Integer property %s requires manual mapping (default: %v).\n", key, prop.Default)
			continue
		case "boolean":
			accessor = "getBoolean(" + connectJSON(key) + ")"
		case "string":
			accessor = "getString(" + connectJSON(key) + ")"
		case "enum":
			values := map[string]string{}
			for _, value := range prop.Values {
				values[value] = value
				switch extension {
				case ".swift":
					values[value] = contractValue(key, prop, value, false)
				case ".kt":
					values[value] = "ComponentContracts." + Pascal(c.ID) + "." + contractValue(key, prop, value, true)
				}
			}
			accessor = "getEnum(" + connectJSON(key) + ", " + connectJSON(values) + ")"
		}
		fmt.Fprintf(&out, "const property%s = instance.%s\n", Pascal(key), accessor)
	}
	if extension == ".xaml" && hasMapped {
		out.WriteString("const escapeAttribute = (value: unknown) => String(value).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/\"/g, '&quot;')\n")
	}
	var arguments []string
	for _, key := range slices.Sorted(maps.Keys(props)) {
		prop := props[key]
		if prop.Type == "integer" {
			continue
		}
		value := "property" + Pascal(key)
		argument := ""
		switch extension {
		case ".tsx", ".jsx":
			argument = "${figma.helpers.react.renderProp(" + connectJSON(key) + ", " + value + ")}"
		case ".swift":
			if prop.Type == "string" {
				value = "JSON.stringify(" + value + ")"
			}
			argument = SwiftIdent(key) + ": ${" + value + "}"
		case ".kt":
			if prop.Type == "string" {
				value = "JSON.stringify(" + value + ").replace(/\\$/g, '\\\\$')"
			}
			argument = KotlinIdent(key) + " = ${" + value + "}"
		case ".xaml":
			argument = Pascal(key) + "=\"${escapeAttribute(" + value + ")}\""
		}
		arguments = append(arguments, argument)
	}
	snippet := name + "(" + strings.Join(arguments, ", ") + ")"
	switch extension {
	case ".tsx", ".jsx":
		snippet = "<" + name + strings.Join(arguments, "") + " />"
	case ".xaml":
		snippet = "<" + name + " " + strings.Join(arguments, " ") + " />"
	}
	// Native identifier quoting uses backticks. Escape those in the outer TS template.
	snippet = strings.ReplaceAll(snippet, "`", "\\`")
	fmt.Fprintf(&out, "\nexport default {\n  example: figma.code`%s`,\n  imports: [],\n  id: %s,\n}\n", snippet, connectJSON(platform+"/"+c.ID))
	return []byte(out.String())
}

func connectJSON(value any) string {
	// All values passed here are strings or string maps, which cannot fail to marshal.
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

// StaleFigmaConnect lists unneeded marked templates in Airframe's own output
// directory. Handwritten templates and symbolic links are never removed.
func StaleFigmaConnect(p *project.Project, generated map[string][]byte) ([]string, error) {
	directory := path.Join(p.Config.Content, "generated", FigmaConnectFormat)
	var stale []string
	err := fs.WalkDir(p.FS, directory, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			if file == directory && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if entry.IsDir() || !entry.Type().IsRegular() || !strings.HasSuffix(file, ".figma.ts") || generated[file] != nil {
			return nil
		}
		data, err := fs.ReadFile(p.FS, file)
		if err != nil {
			return err
		}
		lines := strings.SplitN(string(data), "\n", 5)
		if len(lines) == 5 && strings.HasPrefix(lines[0], "// url=") && strings.HasPrefix(lines[1], "// source=") && strings.HasPrefix(lines[2], "// component=") && strings.HasPrefix(lines[3], "// GENERATED by airframe from ") {
			stale = append(stale, file)
		}
		return nil
	})
	return stale, err
}
