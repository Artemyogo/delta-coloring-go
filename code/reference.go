package main

// The central reference simulation of Delta-Color (Algorithm 2). It computes,
// for all vertices at once, what each vertex decides in a step, and adds up
// rounds. It is not the network (that is network.go and steps.go); it serves
// as an independent oracle: the tests check that the network produces exactly
// the same coloring in exactly the same number of rounds. It also records the
// per-level summary and the intermediate colorings that main prints.

// LevelInfo records what happened at one recursion depth. All subgraphs at
// the same depth share the same parameters, so one record per depth is enough.
type LevelInfo struct {
	Depth     int
	Lambda    int  // degree bound of the subgraphs handled at this depth
	Palette   int  // size of the legal palette handed in
	Subgraphs int  // how many subgraphs were handled at this depth
	Skipped   bool // the split could not lower the degree bound, so it was skipped
	Base      bool // base case: KW run directly

	P, Q, Iters int // Defective-Color parameters and its iteration count
	Bound       int // provable degree bound d for every class
	MaxDefect   int // largest defect actually observed
	Classes     int // non-empty classes produced, over all subgraphs

	SplitRounds, MergeRounds, BaseRounds int
}

// Trace collects one LevelInfo per recursion depth and, for the first split
// on the whole graph, the coloring after the main steps.
type Trace struct {
	Levels map[int]*LevelInfo
	Stages *Stages
}

// Stages are colorings of the whole graph in the first split, indexed by
// vertex, each in the palette of its own step.
type Stages struct {
	Lambda, P, D int
	Input        []int // ψ: the legal coloring handed in
	Classes      []int // φ: the class 1..p² of every vertex, after Defective-Color
	Shifted      []int // φ'_j(v) + (d+1)(j-1): a legal coloring of the whole graph
	Merged       []int // the output: colors 1..Λ+1
}

func (t *Trace) at(depth, lambda, palette int) *LevelInfo {
	if t.Levels == nil {
		t.Levels = make(map[int]*LevelInfo)
	}
	lv, ok := t.Levels[depth]
	if !ok {
		lv = &LevelInfo{Depth: depth, Lambda: lambda, Palette: palette}
		t.Levels[depth] = lv
	}
	return lv
}

// DeltaColor is Algorithm 2 on the graph g, whose maximum degree is at most
// lambda, with the legal coloring psi (palette 1..m). It returns a legal
// (lambda+1)-coloring and the number of rounds the network needs for it.
func DeltaColor(g *Graph, lambda, depth int, psi []int, m int, eps float64,
	tr *Trace) (colors []int, rounds int) {
	lv := tr.at(depth, lambda, m)
	lv.Subgraphs++

	if depth <= 1 {
		lv.Base = true
		colors, rounds = KWReduce(g, psi, m, lambda)
		lv.BaseRounds = max(lv.BaseRounds, rounds)
		return colors, rounds
	}

	p, q, iters, d, ok := splitParams(lambda, depth, m, eps)
	lv.P, lv.Q, lv.Iters, lv.Bound = p, q, iters, d
	if !ok { // the split would not lower the degree bound: try the next depth
		lv.Skipped = true
		return DeltaColor(g, lambda, depth-1, psi, m, eps, tr)
	}

	// Record the classes only for the first split, which runs on the whole
	// graph; the recursive calls on the classes come later.
	var st *Stages
	if tr.Stages == nil {
		st = &Stages{Lambda: lambda, P: p, D: d, Input: psi}
		tr.Stages = st
	}

	// 1. Divide.
	phi, _, splitRounds := DefectiveColor(g, psi, m, p, q)
	lv.MaxDefect = max(lv.MaxDefect, Defect(g, phi))
	lv.SplitRounds = max(lv.SplitRounds, splitRounds)

	classes := make([][]int, p*p+1)
	for v, c := range phi {
		classes[c] = append(classes[c], v)
	}

	// 2. Color every class, in parallel.
	union := make([]int, g.N())
	childRounds := 0
	for j := 1; j <= p*p; j++ {
		vs := classes[j]
		if len(vs) == 0 {
			continue
		}
		lv.Classes++
		sub := g.Induced(vs)
		subPsi := make([]int, len(vs))
		for i, v := range vs {
			subPsi[i] = psi[v] // psi is legal on g, hence on the class
		}
		subPsi, subM := recolor(sub, subPsi, m, d) // one round
		res, r := DeltaColor(sub, d, depth-1, subPsi, subM, eps, tr)
		childRounds = max(childRounds, r)
		for i, v := range vs {
			union[v] = res[i] + (d+1)*(j-1) // private palette for class j
		}
	}

	// 3. Merge.
	colors, mergeRounds := KWReduce(g, union, p*p*(d+1), lambda)
	lv.MergeRounds = max(lv.MergeRounds, mergeRounds)
	if st != nil {
		st.Classes, st.Shifted, st.Merged = phi, union, colors
	}
	return colors, splitRounds + 1 + childRounds + mergeRounds
}

// Result is the outcome of a full run on one graph.
type Result struct {
	Delta       int
	InitPalette int // palette of the initial O(Δ²)-coloring
	InitRounds  int
	Depth       int
	Colors      []int
	Rounds      int // rounds of DeltaColor, not counting the initial coloring
	Trace       *Trace
}

// RunCentral runs the initial coloring and DeltaColor on g.
func RunCentral(g *Graph, depth int, eps float64) Result {
	delta := g.MaxDegree()
	init, m, initRounds := InitialColoring(g, delta)
	if depth <= 0 {
		depth = max(1, logStar(delta))
	}
	res := Result{Delta: delta, InitPalette: m, InitRounds: initRounds, Depth: depth, Trace: &Trace{}}
	res.Colors, res.Rounds = DeltaColor(g, delta, depth, init, m, eps, res.Trace)
	return res
}
