// Command csfs-validate validates a CSFS file or directory tree against
// the embedded CSFS schemas.
//
//	csfs-validate [--json] [--keys <dir>] <path>
//
// Exit status is 0 when the path is valid, 1 when it has validation
// errors, and 2 on a usage or I/O error (missing path, unknown flag,
// wrong argument count).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/csfs-dev/csfs/validator"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// jsonError is the --json output shape for one validator.Error.
type jsonError struct {
	File         string `json:"file"`
	Line         int    `json:"line,omitempty"`
	InstancePath string `json:"instancePath"`
	SchemaPath   string `json:"schemaPath"`
	Keyword      string `json:"keyword"`
	Message      string `json:"message"`
}

// run implements the CLI against injected stdout/stderr so it can be unit
// tested without exec'ing the built binary.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("csfs-validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "print errors as a JSON array")
	keysDir := fs.String("keys", "", "directory of trusted Ed25519 public keys (*.pub) for evidence signature verification")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: csfs-validate [--json] [--keys <dir>] <path>")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}

	keysFlagSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "keys" {
			keysFlagSet = true
		}
	})

	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	path := fs.Arg(0)

	var opts []validator.Option
	if keysFlagSet {
		if *keysDir == "" {
			fmt.Fprintln(stderr, "csfs-validate: --keys requires a non-empty directory path")
			return 2
		}
		keys, err := validator.LoadPublicKeysDir(*keysDir)
		if err != nil {
			fmt.Fprintf(stderr, "csfs-validate: %v\n", err)
			return 2
		}
		opts = append(opts, validator.WithPublicKeys(keys))
	}

	info, err := os.Stat(path)
	if err != nil {
		fmt.Fprintf(stderr, "csfs-validate: %v\n", err)
		return 2
	}

	var errs validator.Errors
	if info.IsDir() {
		errs, err = validator.ValidateTree(path, opts...)
	} else {
		errs, err = validator.ValidateFile(path, opts...)
	}
	if err != nil {
		fmt.Fprintf(stderr, "csfs-validate: %v\n", err)
		return 2
	}

	var writeErr error
	if *jsonOut {
		writeErr = writeJSON(stdout, errs)
	} else {
		writeErr = writeText(stdout, errs)
	}
	if writeErr != nil {
		fmt.Fprintf(stderr, "csfs-validate: writing output: %v\n", writeErr)
		return 2
	}

	if len(errs) > 0 {
		return 1
	}
	return 0
}

func writeText(w io.Writer, errs validator.Errors) error {
	for _, e := range errs {
		if _, err := fmt.Fprintln(w, e.String()); err != nil {
			return err
		}
	}
	return nil
}

func writeJSON(w io.Writer, errs validator.Errors) error {
	out := make([]jsonError, len(errs))
	for i, e := range errs {
		out[i] = jsonError{
			File:         e.File,
			Line:         e.Line,
			InstancePath: e.InstancePath,
			SchemaPath:   e.SchemaPath,
			Keyword:      e.Keyword,
			Message:      e.Message,
		}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}
