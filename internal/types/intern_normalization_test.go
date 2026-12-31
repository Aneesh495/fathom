package types

import (
	"fmt"
	"sort"
	"testing"
)

// literalArms expands every occurrence, intentionally ignoring shared nodes.
func literalArms(k Kind, parts []*Type) ([]*Type, int) {
	var arms []*Type
	visits := 0
	var walk func(*Type)
	walk = func(t *Type) {
		t = Repr(t)
		if t == nil {
			return
		}
		visits++
		if t.Kind == k {
			walk(t.L)
			walk(t.R)
		} else {
			arms = append(arms, t)
		}
	}
	for _, p := range parts {
		walk(p)
	}
	return arms, visits
}

func literalNormalize(c *Context, k Kind, parts []*Type) *Type {
	identity, absorb := c.Bot, c.Top
	if k == TyInter {
		identity, absorb = c.Top, c.Bot
	}
	arms, _ := literalArms(k, parts)
	seen := make(map[*Type]bool)
	var kept []*Type
	for _, p := range arms {
		if p.Kind == identity.Kind || seen[p] {
			continue
		}
		if p.Kind == absorb.Kind || p.Kind == TyError {
			return p
		}
		seen[p] = true
		kept = append(kept, p)
	}
	if len(kept) == 0 {
		return identity
	}
	if len(kept) == 1 {
		return kept[0]
	}
	// Independent stable key ordering, including inference variable IDs.
	sort.SliceStable(kept, func(i, j int) bool {
		a, b := kept[i], kept[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Kind == TyVar {
			return a.VarID < b.VarID
		}
		return a.ID < b.ID
	})
	return c.nary(k, kept)
}

func normalized(c *Context, k Kind, parts []*Type) *Type {
	if k == TyUnion {
		return c.Union(parts...)
	}
	return c.Inter(parts...)
}

// Build actual canonical interned trees using public constructors, then reuse
// every right suffix. No fabricated nodes or exponential-size input required.
func normalizationFixture(c *Context, k Kind, n int, shape string) []*Type {
	arms := make([]*Type, n)
	for i := range arms {
		arms[i] = c.LiteralInt(int64(i))
	}
	if shape == "reverse" {
		for i, j := 0, len(arms)-1; i < j; i, j = i+1, j-1 {
			arms[i], arms[j] = arms[j], arms[i]
		}
		return arms
	}
	if shape != "shared" {
		return arms
	}
	root := normalized(c, k, arms)
	roots := make([]*Type, 0, n)
	for root.Kind == k {
		roots = append(roots, root)
		root = root.R
	}
	return append(roots, root)
}

func TestNormalizationLiteralOracle(t *testing.T) {
	c := univ()
	seed := uint32(231)
	next := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int((seed >> 8) % uint32(n))
	}
	for _, k := range []Kind{TyUnion, TyInter} {
		other := TyInter
		if k == TyInter {
			other = TyUnion
		}
		v := c.Fresh("linked", 1)
		v.Link = c.LiteralInt(2)
		w := c.Fresh("free", 1)
		pool := []*Type{nil, c.Top, c.Bot, c.Error, c.IntType(), c.StringType(), v, w, c.LiteralInt(2)}
		for i := 0; i < 32; i++ {
			pool = append(pool, c.LiteralInt(int64(i+100)))
		}
		pool = append(pool, normalized(c, other, pool[9:14]))
		for _, parts := range [][]*Type{
			nil, {nil}, {c.Top, c.Error}, {c.Error, c.Top}, {c.Bot, c.Error},
			{c.Error, c.Bot}, {v, w, v, c.LiteralInt(2)}, {pool[len(pool)-1], pool[len(pool)-1]},
		} {
			if got, want := normalized(c, k, parts), literalNormalize(c, k, parts); got != want {
				t.Fatalf("%s boundary mismatch: %v != %v", k, got, want)
			}
		}
		for trial := 0; trial < 1024; trial++ {
			parts := make([]*Type, next(17))
			for i := range parts {
				parts[i] = pool[next(len(pool))]
			}
			want := literalNormalize(c, k, parts)
			if got := normalized(c, k, parts); got != want {
				t.Fatalf("%s trial %d canonical pointer changed", k, trial)
			}
			if trial%16 == 0 {
				pool = append(pool, want)
			}
		}
		for _, shape := range []string{"ordered", "reverse", "shared"} {
			parts := normalizationFixture(c, k, 512, shape)
			if got, want := normalized(c, k, parts), literalNormalize(c, k, parts); got != want {
				t.Fatalf("%s %s wide pointer changed", k, shape)
			}
			if shape == "shared" {
				arms, visits := literalArms(k, parts)
				if visits != 512*512 || len(arms) != 512*513/2 {
					t.Fatalf("unexpected fixture size: %d visits %d arms", visits, len(arms))
				}
				unique := flatten(k, parts)
				if len(unique) != 512 {
					t.Fatalf("%s shared suffix emitted %d arms, want 512", k, len(unique))
				}
				t.Logf("%s: %d literal visits, %d expanded arms, %d emitted arms", k, visits, len(arms), len(unique))
			}
		}
	}
}

func BenchmarkNormalization(b *testing.B) {
	for _, k := range []Kind{TyUnion, TyInter} {
		for _, n := range []int{2, 32, 512} {
			for _, shape := range []string{"ordered", "reverse", "shared"} {
				b.Run(fmt.Sprintf("%s/%s/%d", k, shape, n), func(b *testing.B) {
					c := univ()
					parts := normalizationFixture(c, k, n, shape)
					want := normalized(c, k, parts)
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if normalized(c, k, parts) != want {
							b.Fatal("canonical pointer changed")
						}
					}
				})
			}
		}
	}
}
