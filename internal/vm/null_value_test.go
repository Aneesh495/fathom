package vm

import "testing"

func TestNullValueHasDistinctRuntimeIdentity(t *testing.T) {
	m := &Machine{}
	null := val{tag: tNull}
	unit := val{tag: tUnit}
	if m.equal(null, unit) || m.equal(unit, null) {
		t.Fatal("null must not compare equal to Unit")
	}
	if !m.equal(null, null) || !m.equal(unit, unit) {
		t.Fatal("null and Unit must each compare equal to themselves")
	}
	if m.show(null) != "null" || m.show(unit) != "()" {
		t.Fatalf("wrong rendering: null=%q unit=%q", m.show(null), m.show(unit))
	}
}
