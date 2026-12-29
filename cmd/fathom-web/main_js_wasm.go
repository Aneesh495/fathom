package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/Aneesh495/fathom/internal/weblab"
)

func main() {
	analyze := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 2 {
			return "{\"status\":\"error\",\"error\":\"expected source and execute flag\"}"
		}
		report := weblab.Analyze(args[0].String(), args[1].Bool())
		encoded, err := json.Marshal(report)
		if err != nil {
			return "{\"status\":\"error\",\"error\":\"native result could not be encoded\"}"
		}
		return string(encoded)
	})
	js.Global().Set("fathomAnalyze", analyze)
	select {}
}
