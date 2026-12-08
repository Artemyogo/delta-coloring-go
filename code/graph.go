package main

import "math/rand"

// Graph is an undirected simple graph. The neighbors of vertex v are Adj[v].
// Colorings are slices indexed by vertex, with colors numbered from 1.
type Graph struct {
	Adj [][]int
}

// N returns the number of vertices.
func (g *Graph) N() int { return len(g.Adj) }

// edges returns |E|, the number of edges.
func edges(g *Graph) (m int) {
	for _, a := range g.Adj {
		m += len(a)
	}
	return m / 2
}

// MaxDegree returns Δ, the largest number of neighbors of any vertex.
func (g *Graph) MaxDegree() int {
	d := 0
	for _, a := range g.Adj {
		d = max(d, len(a))
	}
	return d
}

// Induced returns the subgraph induced by vs. Local vertex i stands for vs[i].
//
// In the distributed setting no subgraph is built: a vertex simply ignores
// neighbors that are not in its own class.
func (g *Graph) Induced(vs []int) *Graph {
	local := make([]int, g.N())
	for i := range local {
		local[i] = -1
	}
	for i, v := range vs {
		local[v] = i
	}
	sub := &Graph{Adj: make([][]int, len(vs))}
	for i, v := range vs {
		for _, u := range g.Adj[v] {
			if local[u] >= 0 {
				sub.Adj[i] = append(sub.Adj[i], local[u])
			}
		}
	}
	return sub
}

// RandomGraph returns a random graph on n vertices in which no vertex has
// more than maxDeg neighbors. Most vertices end up close to that degree.
func RandomGraph(n, maxDeg int, rng *rand.Rand) *Graph {
	g := &Graph{Adj: make([][]int, n)}
	if n < 2 || maxDeg < 1 {
		return g
	}
	seen := make(map[uint64]struct{})
	for t := 0; t < 2*n*maxDeg; t++ {
		u, v := rng.Intn(n), rng.Intn(n)
		if u == v || len(g.Adj[u]) >= maxDeg || len(g.Adj[v]) >= maxDeg {
			continue
		}
		if u > v {
			u, v = v, u
		}
		key := uint64(u)<<32 | uint64(v)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		g.Adj[u] = append(g.Adj[u], v)
		g.Adj[v] = append(g.Adj[v], u)
	}
	return g
}

// IsLegal reports whether no edge joins two vertices of the same color.
func IsLegal(g *Graph, colors []int) bool {
	return Defect(g, colors) == 0
}

// Defect returns the largest number of neighbors that share a vertex's color.
// A coloring is m-defective when this is at most m.
func Defect(g *Graph, colors []int) int {
	worst := 0
	for v, adj := range g.Adj {
		same := 0
		for _, u := range adj {
			if colors[u] == colors[v] {
				same++
			}
		}
		worst = max(worst, same)
	}
	return worst
}

// MaxColor returns the largest color used.
func MaxColor(colors []int) int {
	m := 0
	for _, c := range colors {
		m = max(m, c)
	}
	return m
}
