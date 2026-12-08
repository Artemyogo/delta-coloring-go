package main

// The synchronous network: one goroutine per vertex, one channel per directed
// edge, and main as the global clock. This is the architecture of slides
// 15-17. The algorithm itself (what a vertex computes in each round) is the
// list of steps in steps.go.

import (
	"fmt"
	"log"
	"os"
	"slices"
	"sync"
	"time"
)

// Delay is slept by main between two rounds, so that a run can be followed in
// real time. Set by the -delay flag.
var Delay time.Duration

// LogRounds prints "round r started"; LogMessages prints every message.
var LogRounds, LogMessages bool

var logger = log.New(os.Stdout, "", 0)

func logf(format string, args ...any) { logger.Printf(format, args...) }

// Msg is what a vertex sends to every neighbor in every round: its current
// state, as far as the neighbors need it.
type Msg struct {
	From      int
	Path      []int // classes of the sender on all levels: which subgraph it is in
	Color     int   // the legal coloring of the current level (ψ, then KW)
	Def       int   // Defective-Color: the current defective color
	Low, High int   // Refine: the two choices, 0 while not made
}

func (m Msg) String() string {
	return fmt.Sprintf("{path %v color %d def %d low %d high %d}", m.Path, m.Color, m.Def, m.Low, m.High)
}

// State is everything a vertex remembers between rounds.
type State struct {
	ID, Color, Def int
	Low, High      int
	Path           []int // the classes this vertex is in, outermost first
	Step, T        int   // place in the schedule: step index, rounds done in it
}

func (s State) message() Msg {
	return Msg{From: s.ID, Path: s.Path, Color: s.Color, Def: s.Def, Low: s.Low, High: s.High}
}

// Node is one vertex: its state and its channels. in[u] carries messages from
// neighbor u, out[u] messages to u. Each has a buffer of one message, which
// is all a round needs: every channel is emptied in the round it is filled.
type Node struct {
	state State
	in    map[int]chan Msg
	out   map[int]chan Msg
	tick  chan int // main → node: "round r starts"
	done  chan int // node → main: "round finished, I sent k messages"
}

// NewNetwork builds one Node per vertex and one channel per directed edge.
// The initial state is the vertex identity; the color starts as ID+1, which
// is a legal n-coloring.
func NewNetwork(g *Graph) []*Node {
	nodes := make([]*Node, g.N())
	for v := range nodes {
		nodes[v] = &Node{
			state: State{ID: v, Color: v + 1},
			in:    make(map[int]chan Msg),
			out:   make(map[int]chan Msg),
			tick:  make(chan int),
		}
	}
	for v, adj := range g.Adj {
		for _, u := range adj {
			ch := make(chan Msg, 1)
			nodes[v].out[u] = ch
			nodes[u].in[v] = ch
		}
	}
	return nodes
}

// run is the goroutine of one vertex: one call of round per tick. When main
// closes the tick channel, the vertex finishes the steps that need no round.
func (v *Node) run(sched []Step, wg *sync.WaitGroup) {
	defer wg.Done()
	for r := range v.tick {
		v.done <- v.round(r, sched)
	}
	v.state = local(v.state, sched)
}

// round is the code of one round: load the state, run the local steps that
// are due, send the message to every neighbor, read one message from every
// neighbor, compute, save the state. It returns the number of messages sent.
func (v *Node) round(r int, sched []Step) int {
	s := v.state                      // load state
	for sched[s.Step].Rounds() == 0 { // local steps: no messages
		s = sched[s.Step].Compute(s, nil, 0)
		s.Step++
	}

	m := s.message()
	for u, ch := range v.out { // send
		ch <- m
		if LogMessages {
			logf("%d sent %v to %d", s.ID, m, u)
		}
	}
	var inbox []Msg
	for _, ch := range v.in { // read all
		// A message with another Path comes from a vertex in another
		// subgraph: it is dropped, so the step works on G(V_j).
		if msg := <-ch; slices.Equal(msg.Path, s.Path) {
			inbox = append(inbox, msg)
		}
	}

	s.T++
	s = sched[s.Step].Compute(s, inbox, s.T)
	if s.T == sched[s.Step].Rounds() {
		s.Step, s.T = s.Step+1, 0
	}
	v.state = s // save state
	return len(v.out)
}

// local runs the steps that take no round (push or pop a class, shift) left
// at the end of the schedule, after the last round. Inside round there is
// always a step with rounds ahead, so it needs no bound check there.
func local(s State, sched []Step) State {
	for s.Step < len(sched) && sched[s.Step].Rounds() == 0 {
		s = sched[s.Step].Compute(s, nil, 0)
		s.Step++
	}
	return s
}

// TotalRounds returns the number of rounds of a schedule. Every vertex can
// compute it, so every vertex knows when the algorithm ends.
func TotalRounds(sched []Step) (rounds int) {
	for _, st := range sched {
		rounds += st.Rounds()
	}
	return rounds
}

// Run starts one goroutine per node and drives the rounds: in every round
// main sends a tick to every node and waits until all of them are done.
func Run(nodes []*Node, sched []Step) (rounds, msgs int) {
	var wg sync.WaitGroup
	done := make(chan int, len(nodes))
	for _, v := range nodes {
		v.done = done
		wg.Add(1)
		go v.run(sched, &wg)
	}

	rounds = TotalRounds(sched)
	step, t := 0, 0 // only for the log: which step this round belongs to
	for r := 1; r <= rounds; r++ {
		for sched[step].Rounds() == 0 {
			step++
		}
		t++
		if LogRounds {
			logf("round %d started: %v, round %d of %d", r, sched[step], t, sched[step].Rounds())
		}
		for _, v := range nodes {
			v.tick <- r
		}
		for range nodes {
			msgs += <-done
		}
		if t == sched[step].Rounds() {
			step, t = step+1, 0
		}
		time.Sleep(Delay)
	}
	for _, v := range nodes {
		close(v.tick)
	}
	wg.Wait()
	return rounds, msgs
}

// Colors returns the color of every vertex once Run has finished.
func Colors(nodes []*Node) []int {
	c := make([]int, len(nodes))
	for v, node := range nodes {
		c[v] = node.state.Color
	}
	return c
}
