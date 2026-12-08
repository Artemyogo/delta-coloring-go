package main

import "math"

// Parameters of Delta-Color and closed formulas for its round counts.
//
// Every procedure in this program runs on a fixed schedule: how many rounds
// it takes depends only on its parameters (palette, degree bound, p, q), not
// on the graph. This file computes those round counts from the parameters
// alone. The tests check that they equal what a real run reports, and
// main.go uses them to evaluate the formulas for degrees far too large to
// build a graph for.

// iterLog returns log2 applied j times to x (the paper's log^(j) x), or 0 once
// the value drops to 1 or below.
func iterLog(x float64, j int) float64 {
	for i := 0; i < j; i++ {
		if x <= 1 {
			return 0
		}
		x = math.Log2(x)
	}
	return x
}

// logStar returns the smallest i with log^(i) x <= 2.
func logStar(x int) int {
	i := 0
	for v := float64(x); v > 2; i++ {
		v = math.Log2(v)
	}
	return i
}

// splitParams returns the parameters of one level of Delta-Color: the number
// p of colors per stage of Refine, the block size q, the number of iterations
// of Defective-Color and the resulting bound d on the degree of a class.
// ok is false when the split cannot lower the degree bound; the level is
// then skipped.
func splitParams(lambda, depth, m int, eps float64) (p, q, iters, d int, ok bool) {
	p = int(iterLog(float64(lambda), depth-1)) // the paper's k = floor(log^(i-1) Λ)
	if p < 2 {
		return p, 0, 0, lambda, false
	}
	q = p * p * max(2, int(math.Ceil(math.Pow(float64(lambda), eps))))
	iters = defectiveIterations(m, p, q)
	d = iters * (lambda / p)
	return p, q, iters, d, d < lambda
}

// recolorPalette returns the palette after the one-round recoloring of
// Theorem 4.3 on a subgraph of maximum degree at most A.
func recolorPalette(m, A int) int {
	if _, q := polyParams(m, A); q*q < m {
		return q * q
	}
	return m
}

// initialPalette returns the palette of InitialColoring on n vertices and the
// number of rounds it takes.
func initialPalette(n, delta int) (m, rounds int) {
	for m = max(n, 1); recolorPalette(m, delta) < m; rounds++ {
		m = recolorPalette(m, delta)
	}
	return m, rounds
}

// kwRounds returns the rounds of KWReduce: (delta+1) * ceil(log2(m/(delta+1))).
func kwRounds(m, delta int) (rounds int) {
	for half := delta + 1; m > half; rounds += half {
		m = (m + 2*half - 1) / (2 * half) * half
	}
	return rounds
}

// defectiveRounds returns the rounds of DefectiveColor.
func defectiveRounds(m, p, q int) (rounds int) {
	for chi := m; chi > p*p; {
		h := chi / q
		widest := chi
		if h >= 1 {
			widest = chi - (h-1)*q
		}
		rounds += widest + 1
		chi = max(h, 1) * p * p
	}
	return rounds
}

// Cost splits the rounds of one run of DeltaColor by what they are spent on.
type Cost struct {
	Split   int // Defective-Color, all levels
	Recolor int // one round per level
	Merge   int // KW reduction of the union, all levels
	Base    int // KW reduction at depth 1
}

// Total returns all rounds together.
func (c Cost) Total() int { return c.Split + c.Recolor + c.Merge + c.Base }

// deltaRounds returns the rounds of DeltaColor(g, lambda, depth, psi, m, eps)
// for any graph g. All classes of a level have the same parameters and run in
// parallel, so the cost of a level is the cost of one class.
func deltaRounds(lambda, depth, m int, eps float64) Cost {
	if depth <= 1 {
		return Cost{Base: kwRounds(m, lambda)}
	}
	p, q, _, d, ok := splitParams(lambda, depth, m, eps)
	if !ok {
		return deltaRounds(lambda, depth-1, m, eps)
	}
	c := deltaRounds(d, depth-1, recolorPalette(m, d), eps)
	c.Split += defectiveRounds(m, p, q)
	c.Recolor++
	c.Merge += kwRounds(p*p*(d+1), lambda)
	return c
}
