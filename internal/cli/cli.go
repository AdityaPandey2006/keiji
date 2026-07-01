package cli

import (
	"fmt"
	"io"
)

const Version = "0.1.0"

func Run(args []string, stdout io.Writer, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stdout)
		return nil
	}

	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "keiji version %s\n", Version)
		return nil
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n\nRun 'keiji help' to see available commands.", args[0])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "keiji is a causal flight recorder for OCI containers.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  keiji <command>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  version    Print version information")
	fmt.Fprintln(w, "  help       Show this help message")
}
