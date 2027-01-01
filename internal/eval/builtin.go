package eval

import (
	"math"

	"github.com/Aneesh495/fathom/internal/types"
)

func (m *Machine) builtin(op types.Builtin, recv Value, args []Value) Value {
	arg := func(i int) Value {
		if i < len(args) {
			return args[i]
		}
		return Value{}
	}
	switch op {
	case types.BuiltinAdd:
		if recv.Tag == VFloat || arg(0).Tag == VFloat {
			return Value{Tag: VFloat, F: asFloat(recv) + asFloat(arg(0))}
		}
		return integer(recv.I + arg(0).I)
	case types.BuiltinSub:
		if recv.Tag == VFloat || arg(0).Tag == VFloat {
			return Value{Tag: VFloat, F: asFloat(recv) - asFloat(arg(0))}
		}
		return integer(recv.I - arg(0).I)
	case types.BuiltinMul:
		if recv.Tag == VFloat || arg(0).Tag == VFloat {
			return Value{Tag: VFloat, F: asFloat(recv) * asFloat(arg(0))}
		}
		return integer(recv.I * arg(0).I)
	case types.BuiltinDiv:
		if recv.Tag == VFloat || arg(0).Tag == VFloat {
			d := asFloat(arg(0))
			if d == 0 {
				return m.fail("division by zero")
			}
			return Value{Tag: VFloat, F: asFloat(recv) / d}
		}
		if arg(0).I == 0 {
			return m.fail("division by zero")
		}
		return integer(recv.I / arg(0).I)
	case types.BuiltinMod:
		if recv.Tag == VFloat || arg(0).Tag == VFloat {
			d := asFloat(arg(0))
			if d == 0 {
				return m.fail("division by zero")
			}
			return Value{Tag: VFloat, F: math.Mod(asFloat(recv), d)}
		}
		if arg(0).I == 0 {
			return m.fail("division by zero")
		}
		return integer(recv.I % arg(0).I)
	case types.BuiltinNeg:
		if recv.Tag == VFloat {
			return Value{Tag: VFloat, F: -recv.F}
		}
		return integer(-recv.I)
	case types.BuiltinEq:
		return truth(equal(recv, arg(0)))
	case types.BuiltinNe:
		return truth(!equal(recv, arg(0)))
	case types.BuiltinLt, types.BuiltinLe, types.BuiltinGt, types.BuiltinGe:
		return truth(ordered(op, recv, arg(0)))
	case types.BuiltinNot:
		return truth(!recv.Truth())
	case types.BuiltinBitAnd:
		return integer(recv.I & arg(0).I)
	case types.BuiltinBitOr:
		return integer(recv.I | arg(0).I)
	case types.BuiltinBitXor:
		return integer(recv.I ^ arg(0).I)
	case types.BuiltinBitNot:
		return integer(^recv.I)
	case types.BuiltinShl:
		return integer(recv.I << uint(arg(0).I))
	case types.BuiltinShr:
		return integer(recv.I >> uint(arg(0).I))
	case types.BuiltinConcat:
		return str(recv.String() + arg(0).String())
	case types.BuiltinToString:
		return str(recv.String())
	case types.BuiltinLength:
		if recv.Tag == VString {
			return integer(int64(len([]rune(recv.S))))
		}
		return m.fail("length of non-string")
	case types.BuiltinPrint:
		m.out.Write([]byte(arg(0).String()))
		return unit()
	case types.BuiltinPrintln:
		m.out.Write([]byte(arg(0).String() + "\n"))
		return unit()
	case types.BuiltinNone:
		return recv
	case types.BuiltinSubstring:
		if recv.Tag != VString {
			return m.fail("substring of non-string")
		}
		runes := []rune(recv.S)
		from, until := arg(0).I, arg(1).I
		if from < 0 || until > int64(len(runes)) || from > until {
			return m.fail("substring index out of bounds")
		}
		return str(string(runes[from:until]))
	case types.BuiltinCharAt:
		if recv.Tag != VString {
			return m.fail("charAt of non-string")
		}
		runes := []rune(recv.S)
		i := arg(0).I
		if i < 0 || i >= int64(len(runes)) {
			return m.fail("charAt index out of bounds")
		}
		return Value{Tag: VChar, C: runes[i]}
	default:
		return m.fail("unimplemented primitive")
	}
}

func asFloat(v Value) float64 {
	if v.Tag == VFloat {
		return v.F
	}
	return float64(v.I)
}

func equal(a, b Value) bool {
	type pair struct{ a, b Value }
	type objectPair struct{ a, b *Object }
	pending := []pair{{a, b}}
	seen := make(map[objectPair]bool)
	for len(pending) > 0 {
		n := len(pending) - 1
		a, b := pending[n].a, pending[n].b
		pending[n] = pair{}
		pending = pending[:n]
		if a.Tag != b.Tag {
			return false
		}
		switch a.Tag {
		case VUnit, VNull:
		case VBool:
			if a.B != b.B {
				return false
			}
		case VInt:
			if a.I != b.I {
				return false
			}
		case VFloat:
			if a.F != b.F {
				return false
			}
		case VChar:
			if a.C != b.C {
				return false
			}
		case VString:
			if a.S != b.S {
				return false
			}
		case VObj:
			if a.Obj == b.Obj {
				continue
			}
			if a.Obj == nil || b.Obj == nil || a.Obj.Class != b.Obj.Class || !a.Obj.Class.Has(types.FlagCase) {
				return false
			}
			if len(a.Obj.Fields) != len(b.Obj.Fields) {
				return false
			}
			key := objectPair{a.Obj, b.Obj}
			if seen[key] {
				continue
			}
			// Equality of recursive case values is a bisimulation.
			// Mark a pair before descending; every other reachable field
			// must still be checked once.
			seen[key] = true
			for i := len(a.Obj.Fields) - 1; i >= 0; i-- {
				pending = append(pending, pair{a.Obj.Fields[i], b.Obj.Fields[i]})
			}
		default:
			return false
		}
	}
	return true
}

func ordered(op types.Builtin, a, b Value) bool {
	if a.Tag == VFloat || b.Tag == VFloat {
		return compareOrdered(op, asFloat(a), asFloat(b))
	}
	return compareOrdered(op, a.I, b.I)
}

func compareOrdered[T int64 | float64](op types.Builtin, a, b T) bool {
	switch op {
	case types.BuiltinLt:
		return a < b
	case types.BuiltinLe:
		return a <= b
	case types.BuiltinGt:
		return a > b
	default:
		return a >= b
	}
}
