package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	n := flag.Int("n", 100, "number of vertices of the random graph")
	deg := flag.Int("deg", 8, "upper bound on the degree of the random graph")
	seed := flag.Int64("seed", 1, "random seed")
	file := flag.String("graph", "", "read the graph from a file instead (see examples/)")
	eps := flag.Float64("eps", 0.5, "the constant ε in q = ⌈Λ^ε⌉·p²")
	depth := flag.Int("depth", 0, "recursion depth: 0 = log* Δ (the paper), 1 = base case only, 2 = Algorithm J")
	verbose := flag.Int("v", 1, "log: 0 = summary only, 1 = also \"round r started\", 2 = also every message")
	delay := flag.Duration("delay", 0, "pause between rounds, e.g. 200ms, to follow a run in real time")
	central := flag.Bool("central", false, "skip the network: run only the central reference simulation (for large graphs)")
	table := flag.Bool("table", false, "print how rounds and messages scale with n and Δ")
	flag.Parse()

	Delay = *delay
	LogRounds, LogMessages = *verbose >= 1, *verbose >= 2

	if *table {
		LogRounds, LogMessages = false, false
		if !runTable(*seed, *eps) {
			os.Exit(1)
		}
		return
	}

	var g *Graph
	name := fmt.Sprintf("random graph (seed %d)", *seed)
	if *file != "" {
		var err error
		if g, err = ReadGraph(*file); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		name = *file
	} else {
		g = RandomGraph(*n, *deg, rand.New(rand.NewSource(*seed)))
	}
	if *central {
		if !runCentral(g, name, *depth, *eps) {
			os.Exit(1)
		}
		return
	}
	if !runOnce(g, name, *depth, *eps) {
		os.Exit(1)
	}
}

// runOnce colors g on the network, checks the result, and compares it with
// the central reference simulation.
func runOnce(g *Graph, name string, depth int, eps float64) bool {
	delta := g.MaxDegree()
	sched := FullSchedule(g.N(), delta, depth, eps)

	fmt.Printf("graph: %s, n = %d, |E| = %d, Δ = %d\n", name, g.N(), edges(g), delta)
	fmt.Println("\nschedule (every vertex builds it from n, Δ and ε):")
	printSchedule(sched)
	fmt.Println()

	nodes := NewNetwork(g)
	start := time.Now()
	rounds, msgs := Run(nodes, sched)
	colors := Colors(nodes)

	fmt.Printf("\nnetwork: %d goroutines, %d channels\n", g.N(), 2*edges(g))
	ok := report("Delta-Color", g, colors, rounds, delta)
	fmt.Printf("messages: %d = %d rounds · 2|E|, wall time %v\n", msgs, rounds, time.Since(start).Round(time.Millisecond))

	ref := RunCentral(g, depth, eps)
	same := slices.Equal(colors, ref.Colors) && rounds == ref.InitRounds+ref.Rounds
	fmt.Printf("central reference simulation: %d + %d rounds, ", ref.InitRounds, ref.Rounds)
	if same {
		fmt.Println("same coloring")
	} else {
		fmt.Println("DIFFERENT coloring or rounds")
	}
	printLevels(ref)
	if g.N() <= 200 {
		printStages(g, ref)
	}
	return ok && same
}

// runCentral colors g with the central reference simulation only.
func runCentral(g *Graph, name string, depth int, eps float64) bool {
	ref := RunCentral(g, depth, eps)
	fmt.Printf("graph: %s, n = %d, |E| = %d, Δ = %d\n", name, g.N(), edges(g), ref.Delta)
	fmt.Println("central reference simulation (no goroutines, no messages)")
	ok := report("Delta-Color", g, ref.Colors, ref.InitRounds+ref.Rounds, ref.Delta)
	printLevels(ref)
	return ok
}

// printSchedule lists the steps with the rounds they occupy. Consecutive
// identical steps are shown once, with a count.
func printSchedule(sched []Step) {
	r := 0
	for i := 0; i < len(sched); {
		j := i
		for j < len(sched) && sched[j] == sched[i] {
			j++
		}
		k := sched[i].Rounds() * (j - i)
		where := "local  "
		if k == 1 {
			where = fmt.Sprintf("%5d      ", r+1)
		} else if k > 1 {
			where = fmt.Sprintf("%5d..%-5d", r+1, r+k)
		}
		times := ""
		if j-i > 1 {
			times = fmt.Sprintf(" × %d", j-i)
		}
		fmt.Printf("  %s %v%s\n", where, sched[i], times)
		r += k
		i = j
	}
	fmt.Printf("  total: %d rounds\n", r)
}

// printLevels prints, level by level, what the reference run did.
func printLevels(res Result) {
	fmt.Printf("\ninitial coloring (Linial): %d colors in %d rounds\n", res.InitPalette, res.InitRounds)
	fmt.Println("Delta-Color, level by level:")
	depths := make([]int, 0, len(res.Trace.Levels))
	for d := range res.Trace.Levels {
		depths = append(depths, d)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(depths)))
	for _, d := range depths {
		lv := res.Trace.Levels[d]
		fmt.Printf("  depth %d: %d subgraph(s) of degree ≤ %d, palette %d\n", lv.Depth, lv.Subgraphs, lv.Lambda, lv.Palette)
		switch {
		case lv.Base:
			fmt.Printf("           base case: %d rounds\n", lv.BaseRounds)
		case lv.Skipped && lv.P < 2:
			fmt.Printf("           skipped: log^(%d) Λ is below 2, nothing to split with\n", lv.Depth-1)
		case lv.Skipped:
			fmt.Printf("           skipped: p = %d gives degree bound %d·⌊Λ/p⌋ = %d ≥ Λ\n", lv.P, lv.Iters, lv.Bound)
		default:
			fmt.Printf("           split:  p = %d, q = %d, %d iterations → %d classes, %d rounds\n", lv.P, lv.Q, lv.Iters, lv.Classes, lv.SplitRounds)
			fmt.Printf("           degree of a class: bound %d, largest seen %d\n", lv.Bound, lv.MaxDefect)
			fmt.Printf("           merge:  %d colors → %d, %d rounds\n", lv.P*lv.P*(lv.Bound+1), lv.Lambda+1, lv.MergeRounds)
		}
	}
}

// printStages prints the coloring of every vertex at the main steps of the
// top split: input, Defective-Color, shift and merge.
func printStages(g *Graph, res Result) {
	st := res.Trace.Stages
	fmt.Println("\nColors after each step (vertex v is column v):")
	if st == nil {
		fmt.Println("  no split happened: the base case colors the graph directly")
		return
	}
	show := func(title string, c []int) {
		fmt.Printf("\n%s\n", title)
		for i := 0; i < len(c); i += 25 {
			fmt.Printf("  %3d..%-3d", i, min(i+25, len(c))-1)
			for _, x := range c[i:min(i+25, len(c))] {
				fmt.Printf(" %3d", x)
			}
			fmt.Println()
		}
	}
	show("1. input ψ (initial coloring)", st.Input)
	show(fmt.Sprintf("2. divide: φ = class of each vertex (Defective-Color, p = %d)", st.P), st.Classes)
	show(fmt.Sprintf("3. shift: φ'_j(v) + (d+1)(j-1), class j gets colors (j-1)·%d+1 .. j·%d", st.D+1, st.D+1), st.Shifted)
	show("4. merge: reduce to Δ+1 colors (output)", st.Merged)
}

// report prints one result line and returns whether the coloring is a legal
// (Δ+1)-coloring.
func report(name string, g *Graph, colors []int, rounds, delta int) bool {
	legal := IsLegal(g, colors)
	used := MaxColor(colors)
	ok := legal && used <= delta+1
	verdict := "legal"
	if !legal {
		verdict = "NOT LEGAL"
	} else if used > delta+1 {
		verdict = "TOO MANY COLORS"
	}
	fmt.Printf("%s: %d rounds, largest color %d of %d allowed, %s\n", name, rounds, used, delta+1, verdict)
	return ok
}

// ReadGraph reads a graph from a text file: the first number is n, then one
// edge "u v" per line, vertices numbered 0..n-1. Text after # is ignored.
func ReadGraph(path string) (*Graph, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var nums []int
	sc := bufio.NewScanner(f)
	for line := 1; sc.Scan(); line++ {
		text, _, _ := strings.Cut(sc.Text(), "#")
		for _, w := range strings.Fields(text) {
			x, err := strconv.Atoi(w)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %q is not a number", path, line, w)
			}
			nums = append(nums, x)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(nums) == 0 || len(nums)%2 != 1 {
		return nil, fmt.Errorf("%s: expected n followed by pairs u v", path)
	}
	g := &Graph{Adj: make([][]int, nums[0])}
	seen := make(map[[2]int]bool)
	for i := 1; i < len(nums); i += 2 {
		u, v := nums[i], nums[i+1]
		if u < 0 || v < 0 || u >= g.N() || v >= g.N() || u == v {
			return nil, fmt.Errorf("%s: bad edge %d %d", path, u, v)
		}
		if seen[[2]int{min(u, v), max(u, v)}] {
			continue
		}
		seen[[2]int{min(u, v), max(u, v)}] = true
		g.Adj[u] = append(g.Adj[u], v)
		g.Adj[v] = append(g.Adj[v], u)
	}
	return g, nil
}

// ---------- scaling ----------

// runTable prints three tables: rounds and messages measured on the network
// for growing n and for growing Δ, and rounds computed from the schedule for
// Δ far beyond what can be simulated.
func runTable(seed int64, eps float64) bool {
	ok := true
	measure := func(n, deg int) {
		g := RandomGraph(n, deg, rand.New(rand.NewSource(seed)))
		delta := g.MaxDegree()
		m, initRounds := initialPalette(g.N(), delta)
		nodes := NewNetwork(g)
		rounds, msgs := Run(nodes, FullSchedule(g.N(), delta, 0, eps))
		colors := Colors(nodes)
		ok = ok && IsLegal(g, colors) && MaxColor(colors) <= delta+1
		kw := kwRounds(m, delta)
		fmt.Printf("%8d %4d %8d %7d %7d %8d %8.1f %12d\n", n, delta, edges(g), initRounds, kw,
			rounds-initRounds, float64(rounds-initRounds)/float64(delta), msgs)
	}
	head := "       n    Δ      |E|  Linial  KWonly  DeltaC     DC/Δ     messages"

	fmt.Println("Measured on the network, random graphs, Δ = 16, n growing")
	fmt.Println(head)
	for _, n := range []int{100, 300, 1000, 3000, 10000} {
		measure(n, 16)
	}

	fmt.Println("\nMeasured on the network, random graphs, n = 1000, Δ growing")
	fmt.Println(head)
	for _, deg := range []int{4, 8, 16, 32, 64} {
		measure(1000, deg)
	}

	fmt.Println("\nComputed from the schedule (no graph), n ≥ palette, depth = log* Δ")
	fmt.Println("        Δ   palette/Δ²    KW/Δ    DC/Δ   = split + merge +  base")
	for e := 6; e <= 28; e += 2 {
		delta := 1 << e
		m, _ := initialPalette(math.MaxInt64/4, delta)
		d := float64(delta)
		c := deltaRounds(delta, max(1, logStar(delta)), m, eps)
		fmt.Printf("     2^%-2d %12.2f %7.2f %7.2f %9.2f %7.2f %7.2f\n", e, float64(m)/d/d,
			float64(kwRounds(m, delta))/d, float64(c.Total())/d,
			float64(c.Split+c.Recolor)/d, float64(c.Merge)/d, float64(c.Base)/d)
	}
	return ok
}
