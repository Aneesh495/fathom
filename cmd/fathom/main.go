package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Aneesh495/fathom/internal/compile"
	"github.com/Aneesh495/fathom/internal/driver"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		_ = usage(stderr)
		return fmt.Errorf("missing command")
	}
	switch args[0] {
	case "run", "eval", "check", "dis", "givens":
		if len(args) != 2 {
			_ = usage(stderr)
			return fmt.Errorf("%s requires exactly one source file", args[0])
		}
		return command(args[0], args[1], stdout, stderr)
	case "help", "-h", "--help":
		return usage(stdout)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func command(cmd, path string, stdout, stderr io.Writer) error {
	src, err := driver.ReadFile(path)
	if err != nil {
		return err
	}
	load := driver.Load
	if cmd == "givens" {
		load = driver.LoadWithGivenTrace
	}
	info, diags, err := load([]driver.Source{src})
	if diags != nil && diags.ErrorCount() > 0 {
		fmt.Fprintln(stderr, diags.Render())
	}
	if cmd == "givens" && info != nil {
		return errors.Join(err, json.NewEncoder(stdout).Encode(info.Givens))
	}
	if err != nil {
		return err
	}
	switch cmd {
	case "check":
		_, err := fmt.Fprintf(stdout, "checked %s\n", path)
		return err
	case "eval":
		res, err := driver.Eval(info)
		return errors.Join(err, writeResult(stdout, res.Value, res.Output))
	case "dis":
		prog, err := compile.Compile(info)
		if prog != nil {
			for _, fn := range prog.Funcs {
				if _, writeErr := fmt.Fprintln(stdout, compile.Disasm(fn)); writeErr != nil {
					return errors.Join(err, writeErr)
				}
			}
		}
		return err
	default:
		res, err := driver.Compile(info)
		return errors.Join(err, writeResult(stdout, res.Value, res.Output))
	}
}

func writeResult(w io.Writer, value, output string) error {
	if output != "" {
		if !strings.HasSuffix(output, "\n") {
			output += "\n"
		}
		if _, err := io.WriteString(w, output); err != nil {
			return err
		}
	}
	if value != "" && value != "()" {
		_, err := fmt.Fprintln(w, value)
		return err
	}
	return nil
}

func usage(w io.Writer) error {
	_, err := io.WriteString(w, `fathom is a Scala 3 kernel.

Usage:
  fathom run <file.scala>     compile and execute on the bytecode machine
  fathom eval <file.scala>    execute with the reference walker
  fathom check <file.scala>   parse and typecheck
  fathom givens <file.scala>  report given-resolution evidence as JSON
  fathom dis <file.scala>     print bytecode

`)
	return err
}
