package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"astview/internal/ast"
	"astview/internal/color"
	"astview/internal/diff"
	"astview/internal/output/ascii"
	"astview/internal/output/svg"
	pyParser "astview/internal/parser/python"
	jsParser "astview/internal/parser/javascript"
)

type Config struct {
	InputFile   string
	InputFile2  string
	OutputFile  string
	Format      string
	Language    string
	Style       string
	ShowLines   bool
	ShowStats   bool
	DarkMode    bool
	Compact     bool
	Color       bool
	NoColor     bool
	ColorScheme string
	Diff        bool
}

func main() {
	config := parseFlags()

	if config.InputFile == "" {
		printUsage()
		os.Exit(1)
	}

	if config.Diff {
		runDiffMode(config)
		return
	}

	runNormalMode(config)
}

func runNormalMode(config *Config) {
	code, err := readFile(config.InputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	if config.Language == "" {
		config.Language = detectLanguage(config.InputFile)
	}

	var root *ast.Node
	switch config.Language {
	case "python", "py":
		root, err = pyParser.Parse(code)
	case "javascript", "js":
		root, err = jsParser.Parse(code)
	default:
		fmt.Fprintf(os.Stderr, "Unsupported language: %s\n", config.Language)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Parse error: %v\n", err)
		os.Exit(1)
	}

	if config.ShowStats {
		fmt.Println(ascii.GetStats(root))
		fmt.Println()
	}

	var output string
	switch config.Format {
	case "ascii", "text":
		output = renderASCII(root, config)
	case "svg":
		output = renderSVG(root, config)
	default:
		fmt.Fprintf(os.Stderr, "Unsupported format: %s\n", config.Format)
		os.Exit(1)
	}

	if config.OutputFile != "" {
		err = writeFile(config.OutputFile, output)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Output written to %s\n", config.OutputFile)
	} else {
		fmt.Println(output)
	}
}

func runDiffMode(config *Config) {
	if config.InputFile == "" || config.InputFile2 == "" {
		fmt.Fprintf(os.Stderr, "Error: diff mode requires two input files\n")
		os.Exit(1)
	}

	code1, err := readFile(config.InputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading first file: %v\n", err)
		os.Exit(1)
	}

	code2, err := readFile(config.InputFile2)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading second file: %v\n", err)
		os.Exit(1)
	}

	if config.Language == "" {
		config.Language = detectLanguage(config.InputFile)
	}

	var root1, root2 *ast.Node
	switch config.Language {
	case "python", "py":
		root1, err = pyParser.Parse(code1)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Parse error in first file: %v\n", err)
			os.Exit(1)
		}
		root2, err = pyParser.Parse(code2)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Parse error in second file: %v\n", err)
			os.Exit(1)
		}
	case "javascript", "js":
		root1, err = jsParser.Parse(code1)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Parse error in first file: %v\n", err)
			os.Exit(1)
		}
		root2, err = jsParser.Parse(code2)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Parse error in second file: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Unsupported language: %s\n", config.Language)
		os.Exit(1)
	}

	colorEnabled := shouldUseColor(config)
	output := diff.RenderDiff(root1, root2, colorEnabled)

	if config.OutputFile != "" {
		err = writeFile(config.OutputFile, output)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Diff output written to %s\n", config.OutputFile)
	} else {
		fmt.Println(output)
	}
}

func parseFlags() *Config {
	config := &Config{}

	flag.StringVar(&config.InputFile, "input", "", "Input source code file to parse")
	flag.StringVar(&config.InputFile, "i", "", "Input source code file to parse (shorthand)")
	flag.StringVar(&config.InputFile2, "diff-with", "", "Second file for diff comparison")
	flag.StringVar(&config.OutputFile, "output", "", "Output file (default: stdout)")
	flag.StringVar(&config.OutputFile, "o", "", "Output file (shorthand)")
	flag.StringVar(&config.Format, "format", "ascii", "Output format: ascii, svg")
	flag.StringVar(&config.Format, "f", "ascii", "Output format (shorthand)")
	flag.StringVar(&config.Language, "lang", "", "Programming language: python, javascript (auto-detected from file extension)")
	flag.StringVar(&config.Language, "l", "", "Programming language (shorthand)")
	flag.StringVar(&config.Style, "style", "normal", "Tree style: normal, simple, unicode, ascii (default: normal)")
	flag.StringVar(&config.Style, "s", "normal", "Tree style (shorthand)")
	flag.StringVar(&config.ColorScheme, "color-scheme", "default", "Color scheme: default, pastel, monokai")
	flag.BoolVar(&config.ShowLines, "lines", false, "Show line numbers")
	flag.BoolVar(&config.ShowLines, "n", false, "Show line numbers (shorthand)")
	flag.BoolVar(&config.ShowStats, "stats", false, "Show AST statistics")
	flag.BoolVar(&config.DarkMode, "dark", false, "Dark mode for SVG output")
	flag.BoolVar(&config.Compact, "compact", false, "Compact output")
	flag.BoolVar(&config.Color, "color", false, "Enable colored output (auto-detects terminal)")
	flag.BoolVar(&config.NoColor, "no-color", false, "Disable colored output")
	flag.BoolVar(&config.Diff, "diff", false, "Compare AST of two files")

	flag.Usage = printUsage
	flag.Parse()

	if config.InputFile == "" && flag.NArg() > 0 {
		config.InputFile = flag.Arg(0)
	}
	if config.Diff && config.InputFile2 == "" && flag.NArg() > 1 {
		config.InputFile2 = flag.Arg(1)
	}

	return config
}

func shouldUseColor(config *Config) bool {
	if config.NoColor {
		return false
	}
	if config.Color {
		return true
	}
	if config.OutputFile != "" {
		return false
	}
	return false
}

func printUsage() {
	fmt.Println("astview - AST Visualization Tool")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  astview [options] <input-file>")
	fmt.Println("  astview --diff <file1> <file2>")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -i, --input <file>       Input source code file to parse")
	fmt.Println("  -o, --output <file>      Output file (default: stdout)")
	fmt.Println("  -f, --format <format>    Output format: ascii, svg (default: ascii)")
	fmt.Println("  -l, --lang <lang>        Programming language: python, javascript (auto-detected)")
	fmt.Println("  -s, --style <style>      Tree style: normal, simple, unicode, ascii (default: normal)")
	fmt.Println("  -n, --lines              Show line numbers")
	fmt.Println("      --stats              Show AST statistics")
	fmt.Println("      --dark               Dark mode for SVG output")
	fmt.Println("      --compact            Compact output")
	fmt.Println("      --color              Enable colored output")
	fmt.Println("      --no-color           Disable colored output")
	fmt.Println("      --color-scheme <s>   Color scheme: default, pastel, monokai")
	fmt.Println("      --diff               Compare AST of two files")
	fmt.Println("      --diff-with <file>   Second file for diff")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  astview myscript.py")
	fmt.Println("  astview --color myscript.py")
	fmt.Println("  astview -f svg -o output.svg code.js")
	fmt.Println("  astview --lines --stats app.py")
	fmt.Println("  astview --diff old.py new.py")
	fmt.Println("  astview --diff -o diff.txt v1.js v2.js")
}

func detectLanguage(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".py", ".pyw":
		return "python"
	case ".js", ".jsx", ".mjs", ".cjs":
		return "javascript"
	case ".ts", ".tsx":
		return "javascript"
	default:
		return ""
	}
}

func readFile(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeFile(filename string, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}

func renderASCII(root *ast.Node, config *Config) string {
	renderer := ascii.NewRenderer()
	renderer.ShowLineNum = config.ShowLines
	renderer.ColorEnabled = shouldUseColor(config)

	switch config.ColorScheme {
	case "pastel":
		renderer.ColorScheme = color.PastelScheme
	case "monokai":
		renderer.ColorScheme = color.MonokaiScheme
	default:
		renderer.ColorScheme = color.DefaultScheme
	}

	switch config.Style {
	case "simple":
		renderer.Style = ascii.StyleSimple
	case "unicode":
		renderer.Style = ascii.StyleUnicode
	case "ascii":
		renderer.Style = ascii.StyleASCII
	}

	if config.Compact {
		renderer.MaxValueLen = 30
	}

	return renderer.Render(root)
}

func renderSVG(root *ast.Node, config *Config) string {
	if config.DarkMode {
		return svg.RenderSVGDark(root)
	} else if config.Compact {
		return svg.RenderSVGCompact(root)
	}
	return svg.RenderSVG(root)
}
