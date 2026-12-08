package main

// The Kuhn-Wattenhofer iterative procedure, which the paper uses as a black
// box. It is also the base case of Delta-Color.

// KWReduce turns a legal coloring with palette 1..m of a graph of maximum
// degree at most delta into a legal coloring with palette 1..delta+1.
// Every phase halves the palette and takes delta+1 rounds, so the total is
// exactly (delta+1) * ceil(log2(m/(delta+1))) rounds.
func KWReduce(g *Graph, colors []int, m, delta int) (
	out []int, rounds int) {
	out = append([]int(nil), colors...)
	for m > delta+1 {
		out, m = kwPhase(g, out, m, delta)
		rounds += delta + 1
	}
	return out, rounds
}

// kwPhase is one phase. The palette is cut into blocks of 2(delta+1) colors,
// and all blocks work in parallel. In round r the vertices whose color is the
// r-th of the upper half of their block move to the lower half: each takes
// the smallest color there that no neighbor in its block has. Such vertices
// had the same color, so they are not adjacent and may all move at once.
// A vertex has at most delta neighbors and delta+1 colors to choose from, so
// one is always free. After delta+1 rounds every block uses only its lower
// half: the palette went from m to ceil(m/(2(delta+1))) * (delta+1).
func kwPhase(g *Graph, colors []int, m, delta int) (
	out []int, newM int) {
	half := delta + 1
	n := g.N()
	block := make([]int, n)          // the block a vertex belongs to
	inBlock := make([]int, n)        // its color inside the block, 1..2*half
	class := make([][]int, 2*half+1) // vertices by color inside the block
	for v, c := range colors {
		block[v] = (c - 1) / (2 * half)
		inBlock[v] = (c-1)%(2*half) + 1
		class[inBlock[v]] = append(class[inBlock[v]], v)
	}

	used := make([]bool, half+1)
	for r := 1; r <= half; r++ { // one round per color of the upper half
		for _, v := range class[half+r] {
			clear(used)
			for _, u := range g.Adj[v] {
				if block[u] == block[v] && inBlock[u] <= half {
					used[inBlock[u]] = true
				}
			}
			free := 1
			for free <= half && used[free] {
				free++
			}
			if free > half {
				panic("kwPhase: no free color; delta is not a bound on the maximum degree")
			}
			inBlock[v] = free
		}
	}

	out = make([]int, n)
	for v := range out {
		out[v] = block[v]*half + inBlock[v]
	}
	blocks := (m + 2*half - 1) / (2 * half)
	return out, blocks * half
}
