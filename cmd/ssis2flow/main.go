package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/etl-madness/flow-tools/internal/ssis2flow/mapper"
	"github.com/etl-madness/flow-tools/internal/ssis2flow/ssis"
	"github.com/etl-madness/flow-tools/pkg/flowxml"
	"github.com/etl-madness/flow-tools/pkg/report"
)

//go:embed product_version.json
var productVersionJSON []byte

type productVersion struct {
	Version     string `json:"version"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "-version", "--version", "version":
		if err := printVersion(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "analyze":
		runAnalyze(os.Args[2:])
	case "convert":
		runConvert(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func printVersion() error {
	var pv productVersion
	if err := json.Unmarshal(productVersionJSON, &pv); err != nil {
		return fmt.Errorf("parse embedded product_version.json: %w", err)
	}
	fmt.Printf("%s %s\n%s\n", pv.Title, pv.Version, pv.Description)
	return nil
}

func usage() {
	fmt.Println("ssis2flow - Convert SSIS (.dtsx) packages to flowcore XML")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  ssis2flow -version")
	fmt.Println("  ssis2flow analyze <package.dtsx>")
	fmt.Println("  ssis2flow convert <package.dtsx> [--out ./output] [--include-conn-strings=true|false]")
}

func runAnalyze(args []string) {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	_ = fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "error: missing path to .dtsx file")
		os.Exit(2)
	}

	pkgPath := fs.Arg(0)
	pkg, err := ssis.ParseFile(pkgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Package: %s\n", pkg.Name)
	fmt.Printf("Connections: %d\n", len(pkg.Connections))
	for _, c := range pkg.Connections {
		expr := ""
		if c.ConnectionStringExpr != "" {
			expr = " [expr: " + c.ConnectionStringExpr + "]"
		}
		fmt.Printf("  - %s (%s) id=%s%s\n", c.Name, c.CreationName, c.ID, expr)
	}
	fmt.Printf("Variables: %d\n", len(pkg.Variables))
	for _, v := range pkg.Variables {
		fmt.Printf("  - %s::%s = %q\n", v.Namespace, v.Name, v.Value)
	}
	fmt.Printf("Executables: %d\n", len(pkg.Executables))
	for _, e := range pkg.Executables {
		fmt.Printf("  - %s (%s)\n", e.Name, e.CreationName)
	}
	fmt.Printf("Precedence Constraints: %d\n", len(pkg.PrecedenceConstraints))
}

func runConvert(args []string) {
	fs := flag.NewFlagSet("convert", flag.ExitOnError)
	outDir := fs.String("out", "./output", "output directory for generated XML and reports")
	includeConnStrings := fs.Bool("include-conn-strings", true, "populate generated connection variables with static ConnectionString values from the .dtsx file")
	_ = fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "error: missing path to .dtsx file")
		os.Exit(2)
	}

	pkgPath := fs.Arg(0)
	pkg, err := ssis.ParseFile(pkgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	rep := report.New(pkg.Name)
	opts := mapper.Options{
		IncludeConnStrings: *includeConnStrings,
	}
	pipeline := mapper.ConvertWithOptions(pkg, rep, opts)

	xmlBytes, err := flowxml.Marshal(pipeline)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal error: %v\n", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir error: %v\n", err)
		os.Exit(1)
	}

	base := strings.TrimSuffix(filepath.Base(pkgPath), filepath.Ext(pkgPath))
	xmlPath := filepath.Join(*outDir, base+".xml")
	mdPath := filepath.Join(*outDir, base+".report.md")
	jsonPath := filepath.Join(*outDir, base+".report.json")

	if err := os.WriteFile(xmlPath, xmlBytes, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write xml error: %v\n", err)
		os.Exit(1)
	}
	if err := rep.WriteMarkdown(mdPath); err != nil {
		fmt.Fprintf(os.Stderr, "write markdown report error: %v\n", err)
		os.Exit(1)
	}
	if err := rep.WriteJSON(jsonPath); err != nil {
		fmt.Fprintf(os.Stderr, "write json report error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Converted %s -> %s\n", pkgPath, xmlPath)
	fmt.Printf("Reports: %s, %s\n", mdPath, jsonPath)
}
 