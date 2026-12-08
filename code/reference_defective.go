package main

import "sort"

// refine is Procedure Refine (Section 3.1), run in parallel on every group.
//
// Input: a coloring phi and a partition of the vertices into groups; inside
// a group, phi is m-defective. Output: a coloring with palette 1..p*p that
// is (m + floor(deg/p))-defective inside each group.
//
// Each vertex waits for its same-group neighbors with a smaller phi, then
// takes the value in 1..p that the fewest of them took. It does the same
// against the neighbors with a larger phi. The new color is the pair.
//
// Vertices with equal phi choose in the same round and ignore each other, so
// handling them one after another here gives the same result.
func refine(g *Graph, phi, group []int, p int) []int {
	n := g.N()
	order := make([]int, n)
	for v := range order {
		order[v] = v
	}
	sort.SliceStable(order, func(a, b int) bool { return phi[order[a]] < phi[order[b]] })

	low := make([]int, n)  // chosen against neighbors with smaller phi
	high := make([]int, n) // chosen against neighbors with larger phi
	count := make([]int, p+1)

	leastUsed := func(v int, chosen []int, smaller bool) int {
		for i := range count {
			count[i] = 0
		}
		for _, u := range g.Adj[v] {
			if group[u] != group[v] || phi[u] == phi[v] {
				continue
			}
			if (phi[u] < phi[v]) == smaller {
				count[chosen[u]]++
			}
		}
		best := 1
		for c := 2; c <= p; c++ {
			if count[c] < count[best] {
				best = c
			}
		}
		return best
	}

	for _, v := range order {
		low[v] = leastUsed(v, low, true)
	}
	for i := n - 1; i >= 0; i-- {
		v := order[i]
		high[v] = leastUsed(v, high, false)
	}

	out := make([]int, n)
	for v := range out {
		out[v] = (high[v]-1)*p + low[v]
	}
	return out
}

// defectiveIterations returns how many iterations DefectiveColor performs.
// It depends only on m, p and q, so every vertex can compute it locally.
func defectiveIterations(m, p, q int) int {
	iters := 0
	for chi := m; chi > p*p; iters++ {
		chi = max(chi/q, 1) * p * p
	}
	return iters
}

// DefectiveColor is Procedure Defective-Color (Algorithm 1 of the paper).
//
// Input: a legal coloring phi with palette 1..m, and parameters p*p < q.
// Output: a coloring with palette 1..p*p whose defect is at most
// iters * floor(Δ/p), where iters is the number of iterations performed.
//
// Each iteration cuts the palette into blocks of q colors, runs refine inside
// every block in parallel, and renumbers. The palette shrinks by a factor
// q/(p*p) and the defect grows by at most floor(Δ/p).
//
// Rounds: refine on a palette of size chi takes chi+1 rounds. Every vertex
// waits that long because it cannot tell when the others have finished.
func DefectiveColor(g *Graph, phi []int, m, p, q int) (out []int, iters, rounds int) {
	if p < 1 || p*p >= q {
		panic("DefectiveColor: need 1 <= p and p*p < q")
	}
	cur := append([]int(nil), phi...)
	group := make([]int, len(cur))

	for chi := m; chi > p*p; iters++ {
		h := chi / q // number of blocks; 0 means the whole palette is one small block
		widest := chi
		if h >= 1 {
			widest = chi - (h-1)*q // the last block absorbs the remainder: q..2q-1 colors
		}
		for v, c := range cur {
			group[v] = 1
			if h >= 1 {
				group[v] = min((c+q-1)/q, h)
			}
		}
		refined := refine(g, cur, group, p)
		for v := range cur {
			cur[v] = refined[v] + (group[v]-1)*p*p
		}
		chi = max(h, 1) * p * p
		rounds += widest + 1
	}
	return cur, iters, rounds
}
