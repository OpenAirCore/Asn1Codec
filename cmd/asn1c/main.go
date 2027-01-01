package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator"
	"codeup.aliyun.com/radionxt/Asn1Codec/parser"
)

func main() {
	var (
		outDir           string
		astOut           string
		pkgName          string
		encoding         string
		lang             string
		capabilitiesPath string
		allowUnsupported bool
	)
	flag.StringVar(&outDir, "o", "", "output directory for generated code (default: <module>-codec)")
	flag.StringVar(&astOut, "ast", "", "output AST JSON file (e.g. module.json)")
	flag.StringVar(&pkgName, "pkg", "", "override package name")
	flag.StringVar(&lang, "lang", "go", "output language: go or zig")
	flag.StringVar(&encoding, "encoding", "uper", "encoding rule: uper or aper")
	flag.BoolVar(&allowUnsupported, "allow-unsupported", false, "emit explicit error stubs for unsupported constructs")
	flag.StringVar(&capabilitiesPath, "capabilities", "", "write unsupported construct report as JSON")
	flag.Usage = usage
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: input file required")
		usage()
		os.Exit(1)
	}
	inputFile := args[0]

	// Read input
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fatalf("cannot read input file: %v", err)
	}

	// Parse (supports multi-module files)
	mod, err := parser.ParseStringMulti(string(data))
	if err != nil {
		fatalf("parse error: %v", err)
	}
	types, classes, sets := countAssignments(mod)
	fmt.Printf("Parsed %s (%d assignments: %d types, %d classes, %d object sets)\n",
		inputFile, len(mod.Assignments), types, classes, sets)

	// Output AST JSON if requested
	if astOut != "" {
		if err := mod.WriteJSON(astOut); err != nil {
			fatalf("cannot write AST: %v", err)
		}
		fmt.Printf("AST written to %s\n", astOut)
	}

	// Resolve output directory
	dir := outDir
	if dir == "" {
		base := filepath.Base(inputFile)
		base = strings.TrimSuffix(base, filepath.Ext(base))
		dir = base + "_codec"
	}

	// Generate source — file-per-type
	var files map[string]string
	var errGen error
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "go", "":
		files, errGen = generator.GenerateGoFilesWithOptions(mod, generator.Options{
			PackageName:      pkgName,
			Encoding:         encoding,
			AllowUnsupported: allowUnsupported,
		})
	case "zig":
		var caps map[string][]string
		files, caps, errGen = generator.GenerateZigFilesWithOptionsAndCapabilities(mod, generator.Options{
			PackageName:      pkgName,
			Encoding:         encoding,
			AllowUnsupported: allowUnsupported,
		})
		if errGen == nil && capabilitiesPath != "" {
			if caps == nil {
				caps = map[string][]string{}
			}
			data, mErr := json.MarshalIndent(caps, "", "  ")
			if mErr != nil {
				fatalf("cannot encode capabilities: %v", mErr)
			}
			data = append(data, '\n')
			if wErr := os.WriteFile(capabilitiesPath, data, 0644); wErr != nil {
				fatalf("cannot write capabilities: %v", wErr)
			}
		}
	default:
		fatalf("unsupported language %q: expected go or zig", lang)
	}
	if errGen != nil {
		fatalf("generation error: %v", errGen)
	}

	// Write output
	if err := os.MkdirAll(dir, 0755); err != nil {
		fatalf("cannot create output dir: %v", err)
	}
	totalBytes := 0
	for name, content := range files {
		outFile := filepath.Join(dir, name)
		if err := os.WriteFile(outFile, []byte(content), 0644); err != nil {
			fatalf("cannot write output: %v", err)
		}
		totalBytes += len(content)
	}
	fmt.Printf("Generated %d files in %s (%d bytes total)\n", len(files), dir, totalBytes)
}

func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
	os.Exit(1)
}

func usage() {
	fmt.Fprintf(os.Stderr, `asn1c — ASN.1 codec generator

Usage:
  asn1c [flags] <input.asn1>

Flags:
  -o <dir>      Output directory (default: <input>_codec)
  -ast <file>   Output AST as JSON
  -pkg <name>   Override package name
  -lang <l>     Output language: go (default) or zig
  -encoding <e> Encoding rule: uper (default) or aper
  -capabilities <file> Write unsupported construct report as JSON (zig)
`)
}

func countAssignments(mod *ast.Module) (types, classes, sets int) {
	for _, a := range mod.Assignments {
		switch {
		case a.Type != nil:
			types++
		case a.ObjectClass != nil:
			classes++
		case a.ObjectSet != nil:
			sets++
		}
	}
	return
}

func sanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, " ", "_")
	return strings.ToLower(name)
}
