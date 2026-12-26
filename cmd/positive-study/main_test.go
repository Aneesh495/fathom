package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Aneesh495/fathom/study/positive"
)

func invoke(command, limit, data string) (int, string) {
	var out, errs bytes.Buffer
	code := run([]string{command, limit}, strings.NewReader(data), &out, &errs)
	return code, out.String()
}

func TestStudyCommandsAndIndependentReplay(t *testing.T) {
	left := positive.Formula{Atoms: 2, Nodes: []positive.Node{{Kind: positive.Atom, Atom: 0}}}
	right := positive.Formula{Atoms: 2, Nodes: []positive.Node{{Kind: positive.Atom, Atom: 1}}}
	raw, _ := json.Marshal(request{Left: left, Right: right})
	code, output := invoke("INCLUDE", "1000", string(raw))
	if code != 0 || !strings.Contains(output, "\"counterexample\":1") || !strings.Contains(output, "\"included\":false") {
		t.Fatal(code, output)
	}
	code, envelope := invoke("PROVE", "1000", string(raw))
	if code != 0 || len(envelope) == 0 {
		t.Fatal(code, envelope)
	}
	if repeatCode, repeat := invoke("PROVE", "1000", string(raw)); repeatCode != 0 || repeat != envelope {
		t.Fatal("nondeterministic proof")
	}
	if replayCode, replay := invoke("REPLAY", "4", envelope); replayCode != 0 || !strings.Contains(replay, "\"valid\":true") {
		t.Fatal(replayCode, replay)
	}
	if replayCode, replay := invoke("REPLAY", "3", envelope); replayCode != 3 || strings.Contains(replay, "\"valid\"") {
		t.Fatal(replayCode, replay)
	}
	data, _ := hex.DecodeString(strings.TrimSpace(envelope))
	e, _ := positive.Decode(data)
	e.Certificate.Counterexample = 2
	forged, _ := positive.Encode(e)
	if replayCode, replay := invoke("REPLAY", "4", hex.EncodeToString(forged)); replayCode != 1 || !strings.Contains(replay, "\"valid\":false") {
		t.Fatal(replayCode, replay)
	}
	if proofCode, proof := invoke("PROVE", "0", string(raw)); proofCode != 3 || proof != "" {
		t.Fatal("partial envelope exposed")
	}
	whole := positive.Formula{Atoms: 64, Nodes: []positive.Node{{Kind: positive.True}}}
	js, _ := json.Marshal(whole)
	if code, output := invoke("COUNT", "1000", string(js)); code != 0 || !strings.Contains(output, "\"count\":\"18446744073709551616\"") {
		t.Fatal(code, output)
	}
}

func TestInvalidInputsDoNotProduceClaims(t *testing.T) {
	for _, sample := range []struct {
		command, limit, input string
	}{
		{"COUNT", "-1", "{}"},
		{"COUNT", "100", "{\"Atoms\":2,\"Nodes\":[],\"other\":1}"},
		{"COUNT", "100", "{} {}"},
		{"COUNT", "100", strings.Repeat(" ", 80001)},
		{"PROVE", "10", "{}"},
		{"REPLAY", "4", "not hex"},
		{"REPLAY", "4", "46424331"},
		{"UNKNOWN", "0", ""},
	} {
		code, output := invoke(sample.command, sample.limit, sample.input)
		if code != 2 || strings.Contains(output, "\"valid\":true") || strings.Contains(output, "\"included\":true") {
			t.Fatal(sample.command, code, output)
		}
	}
}


func TestProfileCommandReportsExactWorkAndUniverse(t *testing.T) {
	f := positive.Formula{Atoms: 2, Nodes: []positive.Node{{Kind: positive.Atom, Atom: 0}}}
	raw, _ := json.Marshal(f)
	code, output := invoke("PROFILE", "1000", string(raw))
	if code != 0 || !strings.Contains(output, "\"terms\":1") || !strings.Contains(output, "\"count\":\"2\"") || !strings.Contains(output, "\"universe\":\"4\"") {
		t.Fatal(code, output)
	}
	if code, output := invoke("PROFILE", "0", string(raw)); code != 3 || strings.Contains(output, "\"count\"") {
		t.Fatal(code, output)
	}
}
