package main

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

func idColoring(n int) []int {
	c := make([]int, n)
	for v := range c {
		c[v] = v + 1
	}
	return c
}

func complete(n int) *Graph {
	g := &Graph{Adj: make([][]int, n)}
	for u := 0; u < n; u++ {
		for v := 0; v < n; v++ {
			if u != v {
				g.Adj[u] = append(g.Adj[u], v)
			}
		}
	}
	return g
}

func path(n int) *Graph {
	g := &Graph{Adj: make([][]int, n)}
	for v := 0; v+1 < n; v++ {
		g.Adj[v] = append(g.Adj[v], v+1)
		g.Adj[v+1] = append(g.Adj[v+1], v)
	}
	return g
}

func star(n int) *Graph {
	g := &Graph{Adj: make([][]int, n)}
	for v := 1; v < n; v++ {
		g.Adj[0] = append(g.Adj[0], v)
		g.Adj[v] = append(g.Adj[v], 0)
	}
	return g
}

func TestLinialStepIsLegal(t *testing.T) {
	g := RandomGraph(5000, 12, rand.New(rand.NewSource(7)))
	delta := g.MaxDegree()
	colors, m, rounds := InitialColoring(g, delta)
	if !IsLegal(g, colors) {
		t.Fatal("initial coloring is not legal")
	}
	if MaxColor(colors) > m {
		t.Fatalf("color %d outside palette %d", MaxColor(colors), m)
	}
	if m >= g.N() || rounds == 0 {
		t.Fatalf("expected the palette to shrink below n=%d, got %d in %d rounds", g.N(), m, rounds)
	}
}

func TestRefineDefect(t *testing.T) {
	g := RandomGraph(2000, 40, rand.New(rand.NewSource(3)))
	delta := g.MaxDegree()
	group := make([]int, g.N())
	for _, p := range []int{2, 3, 5, 8} {
		out := refine(g, idColoring(g.N()), group, p)
		if MaxColor(out) > p*p {
			t.Fatalf("p=%d: color %d outside 1..%d", p, MaxColor(out), p*p)
		}
		if d := Defect(g, out); d > delta/p {
			t.Fatalf("p=%d: defect %d exceeds ⌊Δ/p⌋ = %d", p, d, delta/p)
		}
	}
}

func TestDefectiveColorBound(t *testing.T) {
	g := RandomGraph(4000, 60, rand.New(rand.NewSource(5)))
	delta := g.MaxDegree()
	init, m, _ := InitialColoring(g, delta)
	for _, pq := range [][2]int{{2, 8}, {3, 30}, {5, 200}, {6, 288}} {
		p, q := pq[0], pq[1]
		out, iters, rounds := DefectiveColor(g, init, m, p, q)
		if iters != defectiveIterations(m, p, q) {
			t.Fatalf("p=%d q=%d: iteration count mismatch", p, q)
		}
		if MaxColor(out) > p*p {
			t.Fatalf("p=%d q=%d: color %d outside 1..%d", p, q, MaxColor(out), p*p)
		}
		if d := Defect(g, out); d > iters*(delta/p) {
			t.Fatalf("p=%d q=%d: defect %d exceeds %d·⌊Δ/p⌋ = %d", p, q, d, iters, iters*(delta/p))
		}
		if rounds <= 0 {
			t.Fatalf("p=%d q=%d: no rounds charged", p, q)
		}
	}
}

func TestKWReduce(t *testing.T) {
	g := RandomGraph(3000, 25, rand.New(rand.NewSource(11)))
	delta := g.MaxDegree()
	out, rounds := KWReduce(g, idColoring(g.N()), g.N(), delta)
	if !IsLegal(g, out) || MaxColor(out) > delta+1 {
		t.Fatalf("not a legal (Δ+1)-coloring: legal=%v max=%d Δ=%d", IsLegal(g, out), MaxColor(out), delta)
	}
	phases := 0
	for m := g.N(); m > delta+1; phases++ {
		m = (m + 2*(delta+1) - 1) / (2 * (delta + 1)) * (delta + 1)
	}
	if rounds != phases*(delta+1) {
		t.Fatalf("rounds = %d, want %d phases × (Δ+1) = %d", rounds, phases, phases*(delta+1))
	}
}

func checkRun(t *testing.T, g *Graph, depth int, eps float64) Result {
	t.Helper()
	res := RunCentral(g, depth, eps)
	for name, c := range map[string][]int{"DeltaColor": res.Colors} {
		if len(c) != g.N() {
			t.Fatalf("%s: %d colors for %d vertices", name, len(c), g.N())
		}
		if !IsLegal(g, c) {
			t.Fatalf("%s: coloring is not legal", name)
		}
		if g.N() > 0 && (MaxColor(c) > res.Delta+1 || MaxColor(c) < 1) {
			t.Fatalf("%s: largest color %d, allowed %d", name, MaxColor(c), res.Delta+1)
		}
	}
	return res
}

func TestDeltaColorSmallGraphs(t *testing.T) {
	graphs := map[string]*Graph{
		"empty":     {},
		"one":       {Adj: make([][]int, 1)},
		"edgeless":  {Adj: make([][]int, 9)},
		"path":      path(50),
		"star":      star(40),
		"complete":  complete(17),
		"complete2": complete(2),
	}
	for name, g := range graphs {
		for depth := 0; depth <= 4; depth++ {
			t.Run(fmt.Sprintf("%s/depth%d", name, depth), func(t *testing.T) { checkRun(t, g, depth, 0.5) })
		}
	}
}

func TestDeltaColorRandomGraphs(t *testing.T) {
	cases := []struct {
		n, deg int
		eps    float64
	}{
		{300, 5, 0.5}, {2000, 16, 0.5}, {2000, 16, 0.25}, {6000, 64, 0.5},
		{6000, 64, 0.3}, {1500, 300, 0.5}, {1200, 700, 0.4}, {400, 399, 0.5},
	}
	for _, c := range cases {
		for seed := int64(1); seed <= 3; seed++ {
			for depth := 0; depth <= 3; depth++ {
				name := fmt.Sprintf("n%d/deg%d/eps%.2f/seed%d/depth%d", c.n, c.deg, c.eps, seed, depth)
				t.Run(name, func(t *testing.T) {
					g := RandomGraph(c.n, c.deg, rand.New(rand.NewSource(seed)))
					checkRun(t, g, depth, c.eps)
				})
			}
		}
	}
}

// At least one configuration must actually split, otherwise the tests above
// would only ever exercise the KW base case.
func TestDeltaColorReallySplits(t *testing.T) {
	g := RandomGraph(6000, 64, rand.New(rand.NewSource(1)))
	res := checkRun(t, g, 2, 0.5)
	lv := res.Trace.Levels[2]
	if lv == nil || lv.Skipped || lv.Classes < 2 {
		t.Fatalf("expected a real split at depth 2, got %+v", lv)
	}
	if lv.MaxDefect > lv.Bound || lv.Bound >= res.Delta {
		t.Fatalf("defect %d, bound %d, Δ %d", lv.MaxDefect, lv.Bound, res.Delta)
	}
	if base := res.Trace.Levels[1]; base == nil || !base.Base || base.Subgraphs != lv.Classes {
		t.Fatalf("expected %d base subgraphs, got %+v", lv.Classes, base)
	}
}

// The base case on the Petersen graph.
func TestPetersenExample(t *testing.T) {
	g := petersen()
	if g.MaxDegree() != 3 || g.N() != 10 {
		t.Fatalf("not the Petersen graph: n=%d Δ=%d", g.N(), g.MaxDegree())
	}
	psi := idColoring(10)
	after1, m1 := kwPhase(g, psi, 10, 3)
	after2, m2 := kwPhase(g, after1, m1, 3)
	if fmt.Sprint(after1) != "[1 2 3 4 2 2 1 1 5 6]" || m1 != 8 {
		t.Fatalf("after phase 1: %v, palette %d", after1, m1)
	}
	if fmt.Sprint(after2) != "[1 2 3 4 2 2 1 1 3 3]" || m2 != 4 {
		t.Fatalf("after phase 2: %v, palette %d", after2, m2)
	}
	colors, rounds := DeltaColor(g, 3, 1, psi, 10, 0.5, &Trace{})
	if fmt.Sprint(colors) != fmt.Sprint(after2) || rounds != 8 || !IsLegal(g, colors) {
		t.Fatalf("DeltaColor depth 1: %v in %d rounds", colors, rounds)
	}
}

// The round counts computed from the parameters alone must equal what a real
// run reports, for every depth.
func TestScheduleMatchesRuns(t *testing.T) {
	cases := []struct {
		n, deg int
		eps    float64
	}{
		{50, 3, 0.5}, {300, 5, 0.5}, {3000, 16, 0.5}, {3000, 16, 0.25},
		{20000, 64, 0.5}, {6000, 64, 0.3}, {1500, 300, 0.5}, {1200, 700, 0.4},
	}
	for _, c := range cases {
		g := RandomGraph(c.n, c.deg, rand.New(rand.NewSource(2)))
		for depth := 0; depth <= 4; depth++ {
			res := RunCentral(g, depth, c.eps)
			m, initRounds := initialPalette(g.N(), res.Delta)
			if m != res.InitPalette || initRounds != res.InitRounds {
				t.Fatalf("%+v: initial palette %d in %d rounds, computed %d in %d", c, res.InitPalette, res.InitRounds, m, initRounds)
			}
			if dc := deltaRounds(res.Delta, res.Depth, m, c.eps).Total(); dc != res.Rounds {
				t.Fatalf("%+v depth %d: Delta-Color took %d rounds, computed %d", c, res.Depth, res.Rounds, dc)
			}
		}
	}
}

// KW takes exactly (Δ+1)·⌈log2(m/(Δ+1))⌉ rounds.
func TestKWRoundsFormula(t *testing.T) {
	for delta := 1; delta <= 40; delta++ {
		for m := 1; m <= 5000; m += 7 {
			want := 0
			if m > delta+1 {
				want = (delta + 1) * int(math.Ceil(math.Log2(float64(m)/float64(delta+1))))
			}
			if got := kwRounds(m, delta); got != want {
				t.Fatalf("Δ=%d m=%d: %d rounds, formula %d", delta, m, got, want)
			}
		}
	}
}

// petersen returns the Petersen graph: an outer cycle 0..4, an inner
// five-pointed star 5..9, and a spoke from v to v+5. Every degree is 3.
func petersen() *Graph {
	g := &Graph{Adj: make([][]int, 10)}
	join := func(u, v int) {
		g.Adj[u] = append(g.Adj[u], v)
		g.Adj[v] = append(g.Adj[v], u)
	}
	for i := 0; i < 5; i++ {
		join(i, (i+1)%5)
		join(i, i+5)
		join(i+5, (i+2)%5+5)
	}
	return g
}

// The default run: n = 100, Δ = 8 has two levels, a real split and the base case.
func TestDefaultRunHasTwoLevels(t *testing.T) {
	g := RandomGraph(100, 8, rand.New(rand.NewSource(1)))
	res := checkRun(t, g, 0, 0.5)
	top, base := res.Trace.Levels[2], res.Trace.Levels[1]
	if res.Depth != 2 || top == nil || top.Skipped || top.Base || base == nil || !base.Base {
		t.Fatalf("expected a split at depth 2 and the base case at depth 1, got %+v / %+v", top, base)
	}
	if !runOnce(g, "random graph (seed 1)", 0, 0.5) {
		t.Fatal("the default run reported a failure")
	}
}
