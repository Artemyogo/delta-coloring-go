package main

// The algorithm as a fixed schedule: a list of steps that every vertex builds
// for itself from n, Δ and ε alone (invariant I7). A step knows how many
// rounds it takes and what a vertex computes in its t-th round from the
// messages of its own subgraph. Algorithm 2 (Delta-Color) becomes the
// function schedule, which unrolls the recursion into this list.

import "fmt"

// Step is one stage of the schedule. Rounds() == 0 marks a local step: it is
// computed without messages (in == nil, t == 0) and takes no round.
type Step interface {
	Rounds() int
	Compute(s State, in []Msg, t int) State
	fmt.Stringer
}

// FullSchedule is the whole algorithm: the initial coloring, then
// Delta-Color(G, Δ, depth, ·). depth <= 0 means log* Δ, as in the paper.
func FullSchedule(n, delta, depth int, eps float64) []Step {
	if depth <= 0 {
		depth = max(1, logStar(delta))
	}
	s, m := initSteps(n, delta)
	return append(s, schedule(delta, depth, m, eps)...)
}

// initSteps is the initial coloring: Linial steps from the identities (a
// legal n-coloring) until the palette stops shrinking. It returns the steps
// and the final palette m = O(Δ²).
func initSteps(n, delta int) (s []Step, m int) {
	m = max(n, 1)
	for next := recolorPalette(m, delta); next < m; next = recolorPalette(m, delta) {
		s = append(s, Linial{M: m, A: delta})
		m = next
	}
	return s, m
}

// schedule is Algorithm 2, Procedure Delta-Color(G, lam, depth, ψ), for a
// legal coloring ψ with palette 1..m.
func schedule(lam, depth, m int, eps float64) (s []Step) {
	if depth <= 1 { // base case: the KW procedure
		return kwSteps(lam, m)
	}
	p, q, _, d, ok := splitParams(lam, depth, m, eps)
	if !ok { // the split would not lower the degree bound
		return schedule(lam, depth-1, m, eps)
	}
	s = append(s, defectiveSteps(m, p, q)...)                         // 1. divide
	s = append(s, PushClass{}, Recolor{m, d})                         // 2. enter the class, recolor
	s = append(s, schedule(d, depth-1, recolorPalette(m, d), eps)...) //    recursion
	s = append(s, Shift{d})                                           //    leave the class
	return append(s, kwSteps(lam, p*p*(d+1))...)                      // 3. merge
}

// defectiveSteps is Procedure Defective-Color(p, q) on a legal m-coloring.
func defectiveSteps(m, p, q int) []Step {
	s := []Step{StartDefective{}}
	for chi := m; chi > p*p; chi = max(chi/q, 1) * p * p {
		s = append(s, Refine{Chi: chi, P: p, Q: q})
	}
	return s
}

// kwSteps is the KW iterative procedure: palette m → lam+1.
func kwSteps(lam, m int) (s []Step) {
	for half := lam + 1; m > half; m = (m + 2*half - 1) / (2 * half) * half {
		s = append(s, KWPhase{Lambda: lam})
	}
	return s
}

// ---------- Linial / Theorem 4.3 ----------

// Linial is one step of Linial's color reduction on the whole graph:
// palette M → q², for maximum degree A. One round.
type Linial struct{ M, A int }

func (Linial) Rounds() int { return 1 }

func (l Linial) String() string { return fmt.Sprintf("Linial step (palette %d, Δ = %d)", l.M, l.A) }

func (l Linial) Compute(s State, in []Msg, t int) State {
	d, q := polyParams(l.M, l.A)
	s.Color = linialColor(s.Color, colorsOf(in), d, q)
	return s
}

// Recolor is Theorem 4.3 inside a class: the legal coloring ψ (palette M) of
// G(V_j), whose degree is at most D, becomes an O(D²)-coloring. One round.
// If that would not shrink the palette, ψ is kept.
type Recolor struct{ M, D int }

func (Recolor) Rounds() int { return 1 }

func (r Recolor) String() string {
	return fmt.Sprintf("Recolor (Thm 4.3, palette %d, d = %d)", r.M, r.D)
}

func (r Recolor) Compute(s State, in []Msg, t int) State {
	if d, q := polyParams(r.M, r.D); q*q < r.M {
		s.Color = linialColor(s.Color, colorsOf(in), d, q)
	}
	return s
}

func colorsOf(in []Msg) []int {
	c := make([]int, len(in))
	for i, m := range in {
		c[i] = m.Color
	}
	return c
}

// ---------- Defective-Color ----------

// StartDefective is local: Defective-Color starts from the legal coloring ψ.
type StartDefective struct{}

func (StartDefective) Rounds() int    { return 0 }
func (StartDefective) String() string { return "Defective-Color starts: def := ψ" }
func (StartDefective) Compute(s State, in []Msg, t int) State {
	s.Def = s.Color
	return s
}

// Refine is one iteration of Defective-Color: Procedure Refine run in
// parallel inside every block of Q consecutive colors of the current palette
// 1..Chi (the last block takes the remainder).
//
// Let W be the size of the widest block and c the position of the vertex's
// color in its block. Round 1 only announces the colors. In round c+1 the
// vertex takes Low: the value in 1..P that the fewest same-block neighbors
// with a smaller color took. In round W+2-c it takes High the same way
// against the neighbors with a larger color. Those neighbors chose earlier
// and their choice arrives in this round's messages. Neighbors with the same
// color choose in the same round and cannot wait for each other, so they are
// ignored: they are the defect the input already had. A vertex shares Low
// and High with at most ⌊Λ/P⌋ of the others (pigeonhole), so the defect
// grows by at most ⌊Λ/P⌋ per iteration (Lemma 3.1). In the last round the new color is the pair (High, Low), renumbered so
// that blocks keep disjoint palettes.
type Refine struct{ Chi, P, Q int }

func (r Refine) blocks() int { return r.Chi / r.Q }

func (r Refine) widest() int {
	if h := r.blocks(); h >= 1 {
		return r.Chi - (h-1)*r.Q
	}
	return r.Chi
}

func (r Refine) Rounds() int { return r.widest() + 1 }

func (r Refine) String() string {
	return fmt.Sprintf("Refine (palette %d, p = %d, q = %d)", r.Chi, r.P, r.Q)
}

// block returns the block of a color and its position inside it.
func (r Refine) block(def int) (b, c int) {
	b = 1
	if h := r.blocks(); h >= 1 {
		b = min((def+r.Q-1)/r.Q, h)
	}
	return b, def - (b-1)*r.Q
}

func (r Refine) Compute(s State, in []Msg, t int) State {
	if t == 1 {
		s.Low, s.High = 0, 0
	}
	b, c := r.block(s.Def)
	W := r.widest()
	if t == c+1 {
		s.Low = r.leastUsed(b, c, in, true)
	}
	if t == W+2-c {
		s.High = r.leastUsed(b, c, in, false)
	}
	if t == r.Rounds() { // the last round: the new color
		s.Def = (s.High-1)*r.P + s.Low + (b-1)*r.P*r.P
	}
	return s
}

// leastUsed returns the value in 1..P chosen by the fewest neighbors in block
// b whose position is smaller (low) or larger (high) than c.
func (r Refine) leastUsed(b, c int, in []Msg, low bool) int {
	count := make([]int, r.P+1)
	for _, m := range in {
		mb, mc := r.block(m.Def)
		if mb != b || mc == c || (mc < c) != low {
			continue
		}
		if low {
			count[m.Low]++
		} else {
			count[m.High]++
		}
	}
	best := 1
	for x := 2; x <= r.P; x++ {
		if count[x] < count[best] {
			best = x
		}
	}
	return best
}

// ---------- the recursion ----------

// PushClass is local: the vertex enters its class j = def. From now on it
// only listens to neighbors in the same class: that is the subgraph G(V_j).
type PushClass struct{}

func (PushClass) Rounds() int    { return 0 }
func (PushClass) String() string { return "enter class j := def" }
func (PushClass) Compute(s State, in []Msg, t int) State {
	s.Path = append(append([]int(nil), s.Path...), s.Def)
	return s
}

// Shift is local: the recursion returned a color in 1..D+1 inside class j;
// the vertex moves it to the private range of its class and leaves the class.
type Shift struct{ D int }

func (Shift) Rounds() int { return 0 }
func (sh Shift) String() string {
	return fmt.Sprintf("shift by (d+1)(j-1), d = %d; leave the class", sh.D)
}
func (sh Shift) Compute(s State, in []Msg, t int) State {
	j := s.Path[len(s.Path)-1]
	s.Color += (sh.D + 1) * (j - 1)
	s.Path = append([]int(nil), s.Path[:len(s.Path)-1]...)
	return s
}

// ---------- the KW iterative procedure ----------

// KWPhase is one phase of the KW procedure for degree bound Lambda: Λ+1
// rounds, and the palette halves. The palette is cut into blocks of 2(Λ+1)
// colors. In round t the vertices with the t-th color of the upper half of
// their block move to the smallest color of the lower half that no
// same-block neighbor has. After the last round the lower halves are
// renumbered into one palette.
type KWPhase struct{ Lambda int }

func (k KWPhase) Rounds() int    { return k.Lambda + 1 }
func (k KWPhase) String() string { return fmt.Sprintf("KW phase (Λ = %d)", k.Lambda) }

func (k KWPhase) Compute(s State, in []Msg, t int) State {
	half := k.Lambda + 1
	b, c := (s.Color-1)/(2*half), (s.Color-1)%(2*half)+1
	if c == half+t { // my turn to move
		used := make([]bool, half+2)
		for _, m := range in {
			mb, mc := (m.Color-1)/(2*half), (m.Color-1)%(2*half)+1
			if mb == b && mc <= half {
				used[mc] = true
			}
		}
		c = 1
		for used[c] {
			c++
		}
		if c > half {
			panic("KWPhase: no free color; Λ is not a bound on the degree")
		}
	}
	if t == half { // end of phase: renumber
		s.Color = b*half + c
	} else {
		s.Color = b*2*half + c
	}
	return s
}
