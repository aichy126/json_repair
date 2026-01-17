package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/aichy126/json_repair"
)

const version = "1.0.0"

func main() {
	// Define flags
	var (
		inPlace     = flag.Bool("i", false, "edit file in place")
		output      = flag.String("o", "", "output file (default: stdout)")
		ensureASCII = flag.Bool("ensure-ascii", false, "escape non-ASCII characters")
		indent      = flag.Int("indent", 2, "number of spaces for indentation (0 for compact)")
		strict      = flag.Bool("strict", false, "strict mode - error on invalid JSON instead of repairing")
		showVersion = flag.Bool("version", false, "show version information")
		help        = flag.Bool("help", false, "show help message")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "json-repair - Repair and format invalid JSON\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  json-repair [options] [file]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  # Repair JSON from file\n")
		fmt.Fprintf(os.Stderr, "  json-repair input.json\n\n")
		fmt.Fprintf(os.Stderr, "  # Repair JSON from stdin\n")
		fmt.Fprintf(os.Stderr, "  cat input.json | json-repair\n\n")
		fmt.Fprintf(os.Stderr, "  # Edit file in place\n")
		fmt.Fprintf(os.Stderr, "  json-repair -i input.json\n\n")
		fmt.Fprintf(os.Stderr, "  # Output to file\n")
		fmt.Fprintf(os.Stderr, "  json-repair input.json -o output.json\n\n")
		fmt.Fprintf(os.Stderr, "  # Strict mode (error instead of repair)\n")
		fmt.Fprintf(os.Stderr, "  json-repair --strict input.json\n\n")
		fmt.Fprintf(os.Stderr, "  # Ensure ASCII output\n")
		fmt.Fprintf(os.Stderr, "  json-repair --ensure-ascii input.json\n\n")
	}

	flag.Parse()

	// Show version
	if *showVersion {
		fmt.Printf("json-repair version %s\n", version)
		return
	}

	// Show help
	if *help {
		flag.Usage()
		return
	}

	// Validate flags
	if *inPlace && *output != "" {
		fmt.Fprintln(os.Stderr, "Error: cannot use -i and -o together")
		os.Exit(1)
	}

	if *inPlace && flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "Error: -i requires a file argument")
		os.Exit(1)
	}

	// Prepare options
	var opts []json_repair.Option
	if *ensureASCII {
		opts = append(opts, json_repair.WithEnsureASCII(true))
	}
	if *indent >= 0 {
		opts = append(opts, json_repair.WithIndent(*indent))
	}
	if *strict {
		opts = append(opts, json_repair.WithStrictMode(true))
	}

	// Get input and repair
	var result string
	var err error
	var inputFile string

	if flag.NArg() > 0 {
		// Read from file
		inputFile = flag.Arg(0)
		result, err = json_repair.RepairFile(inputFile, opts...)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error repairing file: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Read from stdin
		result, err = json_repair.RepairReader(os.Stdin, opts...)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error repairing stdin: %v\n", err)
			os.Exit(1)
		}
	}

	// Write output
	if *inPlace {
		// Write back to input file
		err = os.WriteFile(inputFile, []byte(result), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
	} else if *output != "" {
		// Write to output file
		err = os.WriteFile(*output, []byte(result), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Write to stdout
		fmt.Println(result)
	}
}
