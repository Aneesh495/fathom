// Package weblab exposes the original compiler pipeline without filesystem or network input.
package weblab

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Aneesh495/fathom/internal/compile"
	"github.com/Aneesh495/fathom/internal/driver"
	"github.com/Aneesh495/fathom/internal/vm"
)

const MaxSourceBytes = 8192

type Execution struct {
	Value  string `json:"value"`
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

type Report struct {
	Status      string          `json:"status"`
	Diagnostics string          `json:"diagnostics"`
	Givens      json.RawMessage `json:"givens"`
	Bytecode    string          `json:"bytecode"`
	Reference   *Execution      `json:"reference,omitempty"`
	Machine     *Execution      `json:"machine,omitempty"`
	Agree       *bool           `json:"agree,omitempty"`
	Error       string          `json:"error,omitempty"`
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// Analyze elaborates the source and optionally runs both original interpreters.
// The browser calls it exclusively inside a disposable worker with a deadline.
func Analyze(source string, execute bool) (report Report) {
	report.Status = "error"
	report.Givens = json.RawMessage("[]")
	// Ordinary panics become a visible diagnostic; a fatal runtime failure is
	// separately detected by the isolated browser worker and never a fallback.
	defer func() {
		if p := recover(); p != nil {
			report.Status = "error"
			report.Error = fmt.Sprintf("native compiler stopped: %v", p)
			report.Reference = nil
			report.Machine = nil
			report.Agree = nil
		}
	}()
	if len(source) == 0 || len(source) > MaxSourceBytes {
		report.Error = "source must contain 1–8192 UTF-8 bytes"
		return
	}
	info, diags, err := driver.LoadWithGivenTrace([]driver.Source{{Name: "playground.scala", Text: source}})
	if diags != nil && diags.ErrorCount() > 0 {
		report.Diagnostics = diags.Render()
	}
	if info != nil {
		if givens, marshalErr := json.Marshal(info.Givens); marshalErr == nil && string(givens) != "null" {
			report.Givens = givens
		}
	}
	if err != nil {
		report.Error = errText(err)
		return
	}
	program, err := compile.Compile(info)
	if err != nil {
		report.Error = errText(err)
		return
	}
	var disassembly strings.Builder
	for _, fn := range program.Funcs {
		disassembly.WriteString(compile.Disasm(fn))
		disassembly.WriteByte('\n')
	}
	report.Bytecode = disassembly.String()
	report.Status = "checked"
	if !execute {
		return
	}
	ref, refErr := driver.Eval(info)
	machine, machineErr := vm.Run(program)
	report.Reference = &Execution{Value: ref.Value, Output: ref.Output, Error: errText(refErr)}
	report.Machine = &Execution{Value: machine.Value, Output: machine.Output, Error: errText(machineErr)}
	agree := refErr == nil && machineErr == nil && ref.Value == machine.Value && ref.Output == machine.Output
	report.Agree = &agree
	if agree {
		report.Status = "agree"
	} else {
		report.Status = "execution-error"
		report.Error = "execution failed or the two engines disagreed"
	}
	return
}
