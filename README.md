# Distributed (Δ+1)-coloring in linear (in Δ) time

An implementation and write-up of Section 4 of L. Barenboim and M. Elkin, *Distributed (Δ+1)-coloring in linear (in Δ) time* (STOC 2009, arXiv:0812.1379): a deterministic (Δ+1)-coloring in O(Δ) + ½ log* n rounds.

## The problem

**Vertex coloring.** Every vertex of a network must choose a color so that the two ends of every edge get different colors, using at most Δ+1 colors, where Δ is the maximum degree.

| | |
|---|---|
| Network | an arbitrary undirected graph with n vertices and maximum degree Δ; every vertex is a processor |
| Timing | **synchronous**: in every round each vertex sends a message to each neighbor, receives, and computes |
| Knowledge | vertices have distinct identities and know n and Δ |
| Messages | O(log n) bits; local computation is free |
| Failures | none |
| Cost | number of rounds |

**The idea.** Divide, color, merge. A *defective* coloring splits the graph into pieces of small degree. The pieces are colored in parallel, each with its own palette, and the palettes are then merged into Δ+1 colors. Applying the same idea to the pieces, log* Δ levels deep, gives O(Δ) rounds instead of the O(Δ log Δ) of Kuhn and Wattenhofer.

## Contents

| Path | Content |
|---|---|
| `code/` | the implementation in Go, with tests |
| `code/examples/` | small graphs to read with `-graph` |
| `report/` | the report: `delta_coloring_report.pdf`, its Markdown source, and `build.sh` to rebuild it |
| `slides/` | the presentation: `delta_coloring.pdf` and its LaTeX source |

## Run

Requires Go 1.21 or newer; no other dependencies.

```
cd code
go run .                                     # n = 100, Δ = 8: a split and the base case (default)
go run . -graph examples/split10.txt -v 2    # small graph with a real split, every message printed
go run . -n 10 -deg 5 -v 2 -delay 300ms      # the same, slowly, to follow it in real time
go run . -table                              # how rounds and messages scale with n and Δ (~20 s)
go test ./...                                # all tests (~15 s)
```

`go run . -h` lists all flags; section 7 of the report explains them.

## The code

The network is simulated as the course requires: **one vertex = one goroutine**, **one channel per directed edge** (buffer 1), and `main` as the clock of the synchronous rounds.

| File | Content |
|---|---|
| `network.go` | `Msg`, `State`, `Node`; `Node.round`, the code of one round (load state, send, read all, compute, save state); `Run`, which drives the rounds; logging ("round r started", "X sent M to Y") and the global `Delay` |
| `steps.go` | the algorithm as a fixed schedule: the `Step` interface, `schedule` (Algorithm 2, Delta-Color) and every step: `Linial`, `Refine` (Defective-Color), `PushClass`, `Recolor` (Theorem 4.3), `Shift`, `KWPhase` |
| `main.go` | command line, reading or generating the graph, printing the results, the scaling tables |
| `graph.go` | the graph type, random graphs, the legality checks |
| `linial.go` | Linial's polynomial recoloring: the local rule `linialColor`, shared by both implementations |
| `formulas.go` | the parameters of a level (`splitParams`) and closed formulas for every round count |
| `reference.go`, `reference_defective.go`, `reference_kw.go` | a central reference simulation, written independently, used as an oracle |
| `network_test.go` | the network must give exactly the reference's coloring, in exactly the same number of rounds, with rounds · 2\|E\| messages |
| `reference_test.go` | legality, defect bounds, round formulas, the Petersen example |

Slides 15–18 show `network.go` and `steps.go`.
