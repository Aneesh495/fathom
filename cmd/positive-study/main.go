// Command positive-study is a standalone finite mathematical workbench.
// It does not invoke Fathom's compiler, virtual machine or user programs.
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/Aneesh495/fathom/study/positive"
)

type request struct {
	Left  positive.Formula
	Right positive.Formula
}

func input(in io.Reader) ([]byte, bool) {
	data, err := io.ReadAll(io.LimitReader(in, 80002))
	return data, err == nil && len(data) <= 80000
}

func parseJSON(data []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return false
	}
	var extra any
	return d.Decode(&extra) == io.EOF
}

func statusCode(s positive.Status) int {
	switch s {
	case positive.Complete:
		return 0
	case positive.Unknown:
		return 3
	default:
		return 2
	}
}

func run(args []string, in io.Reader, out, errout io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(errout, "usage: positive-study COUNT|PROFILE|INCLUDE|PROVE|REPLAY work-limit")
		return 2
	}
	limit, err := strconv.Atoi(args[1])
	if err != nil || limit < 0 || limit > 10000000 {
		fmt.Fprintln(errout, "invalid finite work limit")
		return 2
	}
	data, ok := input(in)
	if !ok {
		fmt.Fprintln(errout, "invalid or oversized input")
		return 2
	}
	write := func(v any, code int) int {
		if json.NewEncoder(out).Encode(v) != nil {
			return 2
		}
		return code
	}
	switch args[0] {
	case "COUNT", "PROFILE":
		var formula positive.Formula
		if !parseJSON(data, &formula) {
			return 2
		}
		if args[0] == "PROFILE" {
			r := formula.Profile(limit)
			result := map[string]any{"status": r.Status, "work": r.TotalWork, "normalize_work": r.NormalizeWork}
			if r.Status == positive.Complete {
				result["terms"] = r.Terms
				result["count"] = r.Satisfying.String()
				result["universe"] = r.Universe.String()
			}
			return write(result, statusCode(r.Status))
		}
		r := formula.Count(limit)
		result := map[string]any{"status": r.Status, "work": r.Work}
		if r.Value != nil {
			result["count"] = r.Value.String()
		}
		return write(result, statusCode(r.Status))
	case "INCLUDE", "PROVE":
		var req request
		if !parseJSON(data, &req) {
			return 2
		}
		if args[0] == "INCLUDE" {
			r := positive.Include(req.Left, req.Right, limit)
			result := map[string]any{"status": r.Status, "work": r.Work}
			if r.Status == positive.Complete {
				result["included"] = r.Included
				if !r.Included {
					result["counterexample"] = r.Counterexample
				}
			}
			return write(result, statusCode(r.Status))
		}
		p := positive.Prove(req.Left, req.Right, limit)
		if p.Status != positive.Complete {
			fmt.Fprintln(errout, p.Status)
			return statusCode(p.Status)
		}
		encoded, err := positive.Encode(positive.Envelope{Left: req.Left, Right: req.Right, Certificate: *p.Certificate})
		if err != nil {
			return 2
		}
		if _, err := fmt.Fprintln(out, hex.EncodeToString(encoded)); err != nil {
			return 2
		}
		return 0
	case "REPLAY":
		decoded, err := hex.DecodeString(string(bytes.TrimSpace(data)))
		if err != nil {
			return 2
		}
		r := positive.Replay(decoded, limit)
		code := statusCode(r.Status)
		result := map[string]any{"status": r.Status, "cases": r.Cases}
		if r.Status == positive.Complete {
			result["valid"] = r.Valid
			if !r.Valid {
				code = 1
			}
		}
		return write(result, code)
	default:
		fmt.Fprintln(errout, "unknown study command")
		return 2
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
