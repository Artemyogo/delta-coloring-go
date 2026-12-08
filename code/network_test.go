package main

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

// The network (goroutines and channels) must compute exactly the coloring of
// the central reference simulation, in exactly the same number of rounds,
// with every vertex sending one message per neighbor per round.
func TestNetworkMatchesReference(t *testing.T) {
	graphs := map[string]*Graph{
		"one":      {Adj: make([][]int, 1)},
		"edgeless": {Adj: make([][]int, 6)},
		"path":     path(30),
		"star":     star(25),
		"complete": complete(12),
		"petersen": petersen(),
	}
	for _, c := range []struct{ n, deg int }{{100, 8}, {300, 5}, {400, 16}, {600, 30}} {
		for seed := int64(1); seed <= 2; seed++ {
			graphs[fmt.Sprintf("random n%d deg%d seed%d", c.n, c.deg, seed)] =
				RandomGraph(c.n, c.deg, rand.New(rand.NewSource(seed)))
		}
	}
	for name, g := range graphs {
		for depth := 0; depth <= 3; depth++ {
			for _, eps := range []float64{0.5, 0.3} {
				t.Run(fmt.Sprintf("%s/depth%d/eps%.1f", name, depth, eps), func(t *testing.T) {
					ref := RunCentral(g, depth, eps)
					nodes := NewNetwork(g)
					rounds, msgs := Run(nodes, FullSchedule(g.N(), ref.Delta, depth, eps))
					got := Colors(nodes)
					if !slices.Equal(got, ref.Colors) {
						t.Fatalf("network %v\nreference %v", got, ref.Colors)
					}
					if want := ref.InitRounds + ref.Rounds; rounds != want {
						t.Fatalf("network took %d rounds, reference %d", rounds, want)
					}
					if want := rounds * 2 * edges(g); msgs != want {
						t.Fatalf("%d messages, want rounds·2|E| = %d", msgs, want)
					}
				})
			}
		}
	}
}

// Every vertex must end with an empty Path: every class it entered, it left.
func TestNetworkLeavesAllClasses(t *testing.T) {
	g := RandomGraph(200, 8, rand.New(rand.NewSource(4)))
	nodes := NewNetwork(g)
	sched := FullSchedule(g.N(), g.MaxDegree(), 0, 0.5)
	Run(nodes, sched)
	for v, node := range nodes {
		if len(node.state.Path) != 0 || node.state.Step != len(sched) {
			t.Fatalf("vertex %d ends with path %v at step %d of %d", v, node.state.Path, node.state.Step, len(sched))
		}
	}
}
