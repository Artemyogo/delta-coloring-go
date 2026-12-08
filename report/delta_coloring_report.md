# Distributed (Δ+1)-coloring in O(Δ) + ½ log* n rounds

Report on Section 4 of L. Barenboim and M. Elkin, *Distributed (Δ+1)-coloring in linear (in Δ) time* (STOC 2009, arXiv:0812.1379), with a simulation in Go.

Code: folder `code/`. Slides: `slides/delta_coloring.pdf`. Theorem, lemma and algorithm numbers are those of the paper. All logarithms are base 2. Wherever the paper writes O(·), this report also gives the expression behind it ("written out").

---

## 1. The problem

**Vertex coloring.** Every vertex of a network must choose a color so that the two ends of every edge get different colors (a *legal* coloring), using at most Δ+1 colors, where Δ is the maximum degree. Δ+1 colors always suffice; the question is how many rounds of communication are needed.

**The variant considered:**

| | |
|---|---|
| Network | An arbitrary undirected graph G with n vertices and maximum degree Δ. Every vertex is a processor. |
| Timing | **Synchronous.** In every round each vertex sends a message to each neighbor, receives, and computes. |
| Knowledge | Vertices have distinct identities and know n and Δ. |
| Messages | A message carries O(log n) bits: a color, or a few. Local computation is free. |
| Failures | None. |
| Cost | The number of rounds. |

**What was known.**

| Result | Colors | Rounds, as stated | Rounds, written out |
|---|---|---|---|
| Linial 1987 | O(Δ²) | log* n + O(1) | palette c·Δ² for a constant c |
| Szegedy, Vishwanathan 1993 (SV) | O(Δ²) | ½ log* n + O(1) | the same palette, half the rounds |
| Kuhn, Wattenhofer 2006 (KW) | Δ+1 | O(Δ log Δ + log* n) | (Δ+1)·⌈log(c·Δ²/(Δ+1))⌉ + log* n + O(1) |
| **Barenboim, Elkin 2009** | Δ+1 | O(Δ) + ½ log* n | ≤ 5c·Δ + o(Δ) + ½ log* n (section 4.2) |

Linial also proved that any f(Δ)-coloring needs ½ log* n − O(1) rounds, so the second term cannot be improved. Szegedy and Vishwanathan argued that *locally iterative* algorithms, which shrink a legal palette step by step, are unlikely to beat Ω(Δ log Δ). The algorithm of this paper is not of that kind.

**Notation.** log<sup>(0)</sup> x = x and log<sup>(i+1)</sup> x = log(log<sup>(i)</sup> x). log* x is the smallest i with log<sup>(i)</sup> x ≤ 2. For Δ = 65536 the iterated logarithms are 16, 4, 2, so log* Δ = 3.

An **m-defective p-coloring** uses p colors, and every vertex has at most m neighbors of its own color. With m = 0 it is a legal coloring. The fact everything rests on: *each color class induces a subgraph of maximum degree at most m*. A defective coloring cuts the graph into vertex-disjoint pieces of small degree.

---

## 2. The idea of the algorithm

### 2.1 The tools

Section 4 uses four procedures as black boxes.

| Tool | As stated in the paper | Written out |
|---|---|---|
| Linial / SV: initial coloring | O(Δ²) colors in log* n + O(1), resp. ½ log* n + O(1) rounds | c·Δ² colors. In the code: q² with q the smallest prime above 2Δ, about 4Δ² |
| KW iterative procedure: m colors → Δ+1 | O(Δ·log(m/Δ)) rounds | exactly (Δ+1)·⌈log(m/(Δ+1))⌉ rounds |
| Refine(p), on an m<sub>0</sub>-defective χ-coloring | O(χ) rounds | χ+1 rounds; the result is an (m<sub>0</sub> + ⌊Δ/p⌋)-defective p²-coloring |
| Defective-Color(p, q), p² < q, on a legal c·Δ²-coloring | O((log Δ / log(q/p²))·Δ/p)-defective p²-coloring in O(q·log Δ / log(q/p²)) rounds | I iterations of Refine: defect ≤ I·⌊Δ/p⌋, rounds ≤ 2q·I, where I ≤ ⌈log(c·Δ²/p²) / log(q/p²)⌉ |

With q = Δ<sup>ε</sup>·p² the number of iterations is I ≤ ⌈(2 + log c / log Δ)/ε⌉, a constant. In all runs of the program, with ε = ½, it was 3 or 4. Then the defect is O(Δ/p) and the time O(Δ<sup>ε</sup>·p²).

### 2.2 Divide, color, merge

1. **Divide.** Defective-Color(p, q) gives p² classes. A vertex has at most d = I·⌊Δ/p⌋ neighbors in its own class.
2. **Color.** Every class is colored on its own with d+1 colors, all classes in parallel, each with a private palette. Their degree is only d ≈ I·Δ/p, so whatever runs on them is that much faster.
3. **Merge.** The union is legal but uses p²·(d+1) colors. The KW procedure reduces it to Δ+1 in (Δ+1)·⌈log(p²(d+1)/(Δ+1))⌉ ≈ (Δ+1)·log(I·p) rounds, instead of the (Δ+1)·log(c·Δ) that KW needs from scratch.

### 2.3 From one split to log* Δ levels

**Algorithm J** (Corollary 4.1) splits once with p = log Δ, colors the classes with the KW algorithm and merges. Its three steps cost O(Δ<sup>ε</sup>) + ½ log* n, O(Δ + log* n) and O(Δ log log Δ) rounds. Written out, with d = I·⌊Δ/log Δ⌋:

> 2q·I + (d+1)·⌈log(c·d²/(d+1))⌉ + (Δ+1)·⌈log(log² Δ·(d+1)/(Δ+1))⌉ + O(log* n) ≈ I·Δ + (Δ+1)·(log log Δ + log I) + O(log* n).

**Bootstrapping** (Theorem 4.2). Step 2 may use any (Δ+1)-coloring algorithm. If A<sub>k</sub> runs in T<sub>k</sub>(Δ) = O(Δ·log<sup>(k)</sup> Δ) + (k/2)·log* n, then A<sub>k+1</sub> splits with p = log<sup>(k)</sup> Δ, runs A<sub>k</sub> on the classes (the factor log<sup>(k)</sup> cancels against the smaller degree) and merges:

> T<sub>k+1</sub>(Δ) = 2q·I + T<sub>k</sub>(d) + (Δ+1)·⌈log(p²(d+1)/(Δ+1))⌉ + ½ log* n = O(Δ·log<sup>(k+1)</sup> Δ) + ((k+1)/2)·log* n.

**Why not simply take k = log\* Δ?** Two things break when k is not a constant, and each has a fix.

- *The log\* n term multiplies.* Every level calls Defective-Color, which starts with SV: ½ log* n becomes (k/2)·log* n. **Fix:** run SV once. Afterwards every subgraph obtains its coloring from the first one in a single round (Theorem 4.3).
- *The hidden constants add up.* Each level hides an O(Δ) for its merge; counted level by level this gives O(Δ·log* Δ). **Fix:** a sharper count, in which the level costs form a geometric series (Lemma 4.5).

### 2.4 Procedure Delta-Color

Delta-Color(G, Λ, i, ψ) receives a graph of maximum degree at most Λ, a depth i and a legal coloring ψ. The first call is Delta-Color(G, Δ, log* Δ, λ), where λ is the c·Δ²-coloring from the single SV call.

1. If i = 1: reduce ψ to Λ+1 colors with the KW procedure. This is the base case.
2. Otherwise set k = ⌊log<sup>(i−1)</sup> Λ⌋ and d = ⌊Λ/k⌋, and run Defective-Color(p = k, q = ⌊Λ<sup>ε</sup>⌋). It gives k² classes V<sub>j</sub>.
3. For every class, in parallel: recolor G(V<sub>j</sub>) with O(d²) colors in one round (Theorem 4.3); call Delta-Color(G(V<sub>j</sub>), d, i−1, ·), which returns d+1 colors; add (d+1)·(j−1) to them.
4. Reduce the union to Λ+1 colors with the KW procedure.

### 2.5 Invariants

- **I1 (input).** Δ(G) ≤ Λ, and ψ is a legal coloring of G with colors in 1..m.
- **I2 (after the split).** φ uses colors 1..k², and every vertex has at most d neighbors in its own class.
- **I3 (after the recoloring).** φ<sub>j</sub> is a legal coloring of G(V<sub>j</sub>) with O(d²) colors.
- **I4 (after the recursion).** φ'<sub>j</sub> is a legal coloring of G(V<sub>j</sub>) with colors in 1..d+1.
- **I5 (after the shift).** ψ(v) = φ'<sub>j</sub>(v) + (d+1)(j−1) is a legal coloring of G with colors in 1..k²(d+1).
- **I6 (output).** A legal coloring of G with colors in 1..Λ+1.
- **I7 (fixed schedule).** The number of rounds of every step depends only on n, Δ and the level, which every vertex knows. So all vertices of a subgraph switch from one step to the next in the same round, without any extra message.

---

## 3. Correctness: a map of the proof

**Theorem 4.4** (Delta-Color returns a legal (Λ+1)-coloring) is proven by induction on i.

| Step | Why it holds | Where |
|---|---|---|
| I1 ⇒ I6 for i = 1 | correctness of the KW procedure | [Kuhn, Wattenhofer] |
| I1 ⇒ I2 | each iteration of Refine adds at most ⌊Λ/p⌋ to the defect (pigeonhole: a vertex takes the value in 1..p that the fewest earlier neighbors took) | Lemma 3.1, Theorem 3.5 |
| I2 ⇒ I3 | a legal coloring of G is legal on every subgraph; Theorem 4.3 turns it into O(d²) colors in one round | Theorem 4.3 |
| I3 ⇒ I4 | induction: I1 holds for the recursive call with Λ := d | Theorem 4.4 |
| I4 ⇒ I5 | same class: different by I4, same shift. Classes j > ℓ: ψ(v) − ψ(u) ≥ (d+1) + 1 − (d+1) = 1 | Theorem 4.4 |
| I5 ⇒ I6 | KW procedure on a legal k²(d+1)-coloring | [Kuhn, Wattenhofer] |

**Theorem 4.3** says: for every A there is a collection of Θ(A³) subsets of {1, …, c·A²} such that no set is covered by the union of A others. Each color gets a set; a vertex picks an element of its set that is in none of its ≤ A neighbors' sets. The paper only cites the collection. The code uses the classical one: a color is a polynomial f of degree ≤ D over the field F<sub>q</sub>, and its set is {(x, f(x))}. Two polynomials agree in at most D points, so A other sets cover at most D·A < q of the q points. Written out, these are q<sup>D+1</sup> sets over q² elements; with D = 2 and q ≈ 2A that is 8A³ sets and 4A² elements.

**The KW phase** (the base case). The palette is cut into blocks of 2(Δ+1) colors. In round r, the vertices with the r-th color of the upper half of their block move to a color of the lower half that no neighbor in their block has. They share a color, so they are pairwise non-adjacent and can move at once. A mover has at most Δ neighbors and Δ+1 candidate colors, so one is free. Blocks keep disjoint palettes after renumbering, so neighbors in other blocks can be ignored. One phase is Δ+1 rounds and halves the palette.

### Where the code departs from Algorithm 2 as printed

- **The degree bound of a class.** Printed: d := ⌊Λ/k⌋. Theorem 3.5 only gives O(Λ/k); the bound that is actually proven is I·⌊Λ/k⌋. The code passes d = I·⌊Λ/k⌋ to the recursion, so I2 holds for every input. A vertex can compute I from m, p and q.
- **The parameter q.** Printed: q := ⌊Λ<sup>ε</sup>⌋. Defective-Color requires p² < q, which fails for small Λ (Λ = 64, ε = ½ gives q = 8 but p² = 36). The code uses q = p²·⌈Λ<sup>ε</sup>⌉, the setting suggested in Section 3.2.
- **Levels that cannot help.** If I·⌊Λ/p⌋ ≥ Λ, the split does not lower the degree bound and the level is skipped. This happens whenever p ≤ I.
- **Initial coloring.** Linial's algorithm instead of SV. It produces the same kind of c·Δ²-coloring in log* n + O(1) instead of ½ log* n + O(1) rounds.

The first two are my reading of a gap between the pseudocode and the theorems it relies on; they do not change the asymptotic result.

---

## 4. Complexity

### 4.1 The recurrence

Let τ(i, Δ) be the number of rounds of Delta-Color with depth i, with k = ⌊log<sup>(i−1)</sup> Δ⌋ and d = ⌊Δ/k⌋.

> τ(i, Δ) = τ<sub>RC</sub> + 1 + τ(i−1, d) + τ<sub>KW</sub>,  τ(1, Δ) = (Δ+1)·⌈log(c·Δ²/(Δ+1))⌉.

- τ<sub>RC</sub> ≤ c·Δ<sup>ε</sup> is Defective-Color (Theorem 3.6; no SV call, because the coloring is handed in). In the code: ≤ 2q·I.
- The 1 is the round of Theorem 4.3.
- The merge starts from k²(d+1) ≤ k·Δ + k² colors, so τ<sub>KW</sub> = (Δ+1)·⌈log(k²(d+1)/(Δ+1))⌉ ≤ (Δ+1)·⌈log(k+1)⌉ ≤ 2(Δ+1)·log<sup>(i)</sup> Δ.

**Why the sum is geometric.** A merge costs 2·(degree)·log k. One level down the degree is smaller by the upper level's k, and the new log k is at most that same k, so the two cancel: a merge costs at most twice the degree of the level *above*. The degree more than halves from level to level, because k > 2. The merges therefore cost ≤ 4Δ at the top level, then ≤ 2Δ, < Δ, < Δ/2, and so on.

### 4.2 Lemma 4.5 and Theorem 4.6

**Lemma 4.5.** For 0 < i ≤ log* Δ, with c ≥ 2 the constant of Theorem 3.6 and of the SV palette:

> τ(i, Δ) ≤ i + i·c·Δ<sup>ε</sup> + c·Σ<sub>j=0..i</sub> Δ/2<sup>j</sup> + c·Σ<sub>j=0..i−1</sub> log<sup>(j)</sup> Δ + c·(Δ+1)·log<sup>(i)</sup> Δ.

Every term, written out for i = log* Δ, where log<sup>(i)</sup> Δ ≤ 2:

| Term | Where it comes from | Size |
|---|---|---|
| i | one round of Theorem 4.3 per level | log* Δ |
| i·c·Δ<sup>ε</sup> | one Defective-Color per level | c·Δ<sup>ε</sup>·log* Δ = o(Δ) |
| c·Σ Δ/2<sup>j</sup> | the merges inside the recursion | < 2c·Δ |
| c·Σ log<sup>(j)</sup> Δ | rounding: the ceilings and the +1 in Δ+1 | c·(Δ + log Δ + log log Δ + …) |
| c·(Δ+1)·log<sup>(i)</sup> Δ | the merge of the top level | ≤ 2c·(Δ+1) |

**Theorem 4.6.** One SV call followed by Delta-Color with i = log* Δ computes a (Δ+1)-coloring in O(Δ) + ½ log* n rounds. Adding up the table: at most 5c·Δ + o(Δ) + ½ log* n rounds.

### 4.3 Consequences

- **MIS.** A (Δ+1)-coloring gives a maximal independent set in Δ+1 more rounds: O(Δ) + ½ log* n in total.
- **Fewer rounds for more colors** (Theorem 4.7, Corollary 4.9). For 1 < t ≤ Δ<sup>1/4</sup>: one split with p = t and q = Δ<sup>3/4</sup>, then Delta-Color on every class with a private palette and no merge. That gives O(Δ·t) colors, written out t²(d+1) ≈ I·Δ·t, in O(Δ/t) + ½ log* n rounds, written out 2q·I + τ(log* d, d) + ½ log* n. A constant number of cheaper splits extends this to t ≤ Δ<sup>1−ε</sup>.
- **Arboricity a** (Corollary 4.10). Replacing KW by Delta-Color in the authors' earlier algorithm removes its a·log a term: O(a·t) colors in O((a/t)·log n + a) rounds.

---

## 5. The code

### 5.1 The network

Every vertex is a **goroutine**, and every directed edge is a **channel** with a buffer of one message (`network.go`). `main` builds or reads the graph and acts as the global clock: in every round it sends a tick to every vertex and waits until all of them report that they are done. This makes the network synchronous.

| Type | Role |
|---|---|
| `State` | everything a vertex remembers between rounds: `ID`, `Color` (the legal coloring of the current level), `Def` (Defective-Color), `Low`, `High` (the two choices of Refine), `Path` (its class on every level of the recursion), and `Step`, `T` (where it is in the schedule) |
| `Msg` | what a vertex sends to each neighbor in each round: its `Path`, `Color`, `Def`, `Low`, `High` |
| `Node` | a `State`, the channels `in[u]` and `out[u]` to every neighbor u, and the `tick` and `done` channels to `main` |

**The code of one round** is `Node.round`. It loads the state, runs the local steps that are due, sends its message to every neighbor, reads one message from every neighbor, calls the `Compute` of the current step, and saves the state. A message whose `Path` differs from the receiver's comes from another class and is dropped. This is how a vertex "runs on G(V<sub>j</sub>)" without anyone building a subgraph.

**The algorithm as a schedule** (`steps.go`). By invariant I7 the whole run is a fixed list of steps that every vertex computes for itself from n, Δ and ε: `FullSchedule` is the initial coloring followed by `schedule`, which is Algorithm 2 with the recursion unrolled. A step implements `Rounds()` and `Compute(state, inbox, t)`.

| Step | Rounds | What a vertex does |
|---|---|---|
| `Linial{M, A}` | 1 | Linial's recoloring with polynomials: palette M → q² (initial coloring) |
| `StartDefective` | 0 | Def := Color |
| `Refine{Chi, P, Q}` | W+1 | one iteration of Defective-Color, see below |
| `PushClass` | 0 | enter class j = Def: append j to `Path` |
| `Recolor{M, D}` | 1 | Theorem 4.3 inside the class: palette M → O(D²) |
| `KWPhase{Λ}` | Λ+1 | one phase of the KW procedure: in round t the vertices with the t-th color of the upper half of their block move down |
| `Shift{D}` | 0 | Color += (D+1)(j−1); leave the class: remove j from `Path` |

For the default input (n = 100, Δ = 8) the schedule printed by the program is

```
  local   Defective-Color starts: def := ψ
      1..47    Refine (palette 100, p = 3, q = 27)
     48..75    Refine (palette 27, p = 3, q = 27)
  local   enter class j := def
     76        Recolor (Thm 4.3, palette 100, d = 4)
     77..101   KW phase (Λ = 4) × 5
  local   shift by (d+1)(j-1), d = 4; leave the class
    102..128   KW phase (Λ = 8) × 3
```

**Refine in rounds.** Let W be the size of the widest block and c the position of the vertex's color in its block. Round 1 only announces colors. In round c+1 the vertex chooses `Low`, the value in 1..p that the fewest same-block neighbors with a smaller color chose. Those neighbors chose in rounds ≤ c, so their choice is in this round's messages. In round W+2−c it chooses `High` symmetrically, against the neighbors with a larger color. Both passes run at the same time, so one iteration takes W+1 rounds. Neighbors with the same color are ignored; they make up the defect that was already there.

**Logging.** `-v 1` prints "round r started: <step>, round t of k", and `-v 2` also prints "X sent M to Y" for every message. At the end the program prints the number of rounds and messages, and checks that the coloring is legal and uses at most Δ+1 colors. `-delay 200ms` pauses between rounds so that a run can be followed in real time.

**Messages.** Every vertex sends one message to each neighbor in every round, as the synchronous model allows, so a run sends exactly rounds · 2|E| messages. A message carries a few colors, of O(log n) bits each, and the path, which has at most log* Δ entries of O(log Δ) bits. A vertex could instead remember each neighbor's class after the split; the path in the message is a convenience of the simulation.

### 5.2 The central reference simulation

`reference.go`, `reference_defective.go` and `reference_kw.go` contain a second, independent implementation. It computes each step for all vertices at once, in an ordinary loop, and adds up rounds. Where the network works in parallel (the classes of a level), it takes the maximum of the round counts, not the sum. It serves as an oracle: `TestNetworkMatchesReference` checks, on random graphs, paths, stars, complete graphs and the Petersen graph, at depths 0 to 3 and two values of ε, that the network produces **exactly the same coloring in exactly the same number of rounds**. The reference also records the per-level summary and the intermediate colorings that the program prints after the run. The local rule of Linial's step (`linialColor`) is shared by both implementations; everything else is written twice.

Because of I7 the number of rounds depends only on the parameters. `formulas.go` computes it without any graph (`deltaRounds`), and the tests check that it equals what a real run reports. This makes it possible to evaluate the algorithm for degrees far too large to simulate (section 6.3).

### 5.3 From the paper to the functions

| In the paper | Network (`steps.go`) | Reference |
|---|---|---|
| Linial's O(Δ²)-coloring; Theorem 4.3 | `Linial`, `Recolor` | `InitialColoring`, `linialStep`, `recolor` |
| Procedure Refine; Algorithm 1, Defective-Color | `Refine`, `defectiveSteps` | `refine`, `DefectiveColor` |
| KW iterative procedure | `KWPhase`, `kwSteps` | `KWReduce`, `kwPhase` |
| Algorithm 2, Delta-Color | `schedule` (lines 8–14: `PushClass`, `Recolor`, recursion, `Shift`) | `DeltaColor` |
| Parameters k, q, I, d | `splitParams` (shared, `formulas.go`) | |

### 5.4 Checking

`go test ./...` (about 15 seconds) also checks that every output is a legal coloring with at most Δ+1 colors (random graphs with Δ up to 700, paths, stars, complete graphs, several depths); that no class exceeds its degree bound (I2) and the defects of Refine and Defective-Color are within Lemma 3.1 and Theorem 3.5; that the KW procedure takes exactly (Δ+1)·⌈log(m/(Δ+1))⌉ rounds; that the formulas of `formulas.go` equal the rounds of real runs; that the example of section 6.1 comes out exactly as printed there; and that every vertex leaves every class it entered. `go test -race` finds no data race in the network.

---

## 6. Results

### 6.1 The base case on the Petersen graph

The base case (depth 1, the KW procedure) on the Petersen graph (checked in the tests): n = 10, Δ = 3. The outer cycle has the vertices 1..5, the inner star 6..10, and vertex v is joined to v+5. The input coloring is the identities, so m = 10 and the blocks of 2(Δ+1) = 8 colors are {1..8} and {9, 10}.

| Round | Who moves | Colors it sees in its block | Move |
|---|---|---|---|
| 1 | vertex 5 | 1, 4 (vertex 10 is in the other block) | 5 → 2 |
| 2 | vertex 6 | 1 (vertex 8 is still in the upper half) | 6 → 2 |
| 3 | vertex 7 | 2 (vertices 9, 10 are in the other block) | 7 → 1 |
| 4 | vertex 8 | 3, and 2 at vertex 6 | 8 → 1 |
| | renumbering | block 2 gets the colors 5..8 | 9 → 5, 10 → 6 |
| 5 | vertex 9 | 4, 2, 1 | 5 → 3 |
| 6 | vertex 10 | 2, 1, 1 | 6 → 3 |

The colors of vertices 1..10 go from 1 2 3 4 5 6 7 8 9 10 to 1 2 3 4 2 2 1 1 5 6 after phase 1 and to 1 2 3 4 2 2 1 1 3 3 after phase 2: a legal coloring with 4 = Δ+1 colors. In rounds 7 and 8 nobody moves, since no vertex has color 7 or 8. They are still counted, because a vertex cannot know that. The total is 8 = (Δ+1)·⌈log(m/(Δ+1))⌉ = 4·⌈log 2.5⌉.

`go run . -graph examples/petersen.txt -v 2` replays this run on the network and prints all 240 messages. In the file the vertices are numbered 0..9, so vertex i there is vertex i+1 here.

### 6.2 One full run

`go run . -n 20000 -deg 64 -v 0` (a random graph with Δ = 64; every number is printed by the program). On the network this is 20,000 goroutines and 1,278,368 channels, and it takes about 2¼ minutes; with `-central` the same numbers come out in a second.

| Step | What happens | Rounds |
|---|---|---|
| initial | Linial: 20000 → 131² = 17161 colors (131 is the smallest prime above 2Δ) | 1 |
| depth 3 | p = ⌊log<sup>(2)</sup> 64⌋ = 2 gives I·⌊Λ/p⌋ = 4·32 ≥ Λ | skipped |
| depth 2, split | p = ⌊log 64⌋ = 6, q = 36·8 = 288, I = 3: 36 classes with degree bound d = 3·⌊64/6⌋ = 30 (largest degree seen: 4) | 1108 ≤ 2q·I = 1728 |
| | recoloring of every class: 17161 → 61² = 3721 colors | 1 |
| depth 1 | base case in 36 classes in parallel: 3721 → 31 colors | 217 = 31·⌈log(3721/31)⌉ |
| depth 2, merge | 36·31 = 1116 → 65 colors | 325 = 65·⌈log(1116/65)⌉ |

Delta-Color: 1108 + 1 + 217 + 325 = **1651 rounds**. KW alone, from the same initial coloring: 65·⌈log(17161/65)⌉ = **585 rounds**. Both outputs are legal and use at most 65 colors. The network sends 1652 · 2|E| = 2,111,863,936 messages and ends with exactly the coloring of the reference simulation.

### 6.3 How rounds and messages scale

`go run . -table` prints the three tables below (about 20 seconds). The first two are measured on the network, goroutines and channels included. "Linial" is the rounds of the initial coloring, "KW alone" the rounds the KW procedure would need from the same initial coloring, "Delta-Color" the rounds after the initial coloring, and "messages" counts all messages of the run.

**Growing n** (random graphs, Δ = 16, depth log* Δ).

| n | \|E\| | Linial | KW alone | Delta-Color | messages |
|---|---|---|---|---|---|
| 100 | 788 | 0 | 51 | 178 | 280,528 |
| 300 | 2,378 | 0 | 85 | 297 | 1,412,532 |
| 1,000 | 7,937 | 0 | 102 | 427 | 6,778,198 |
| 3,000 | 23,815 | 1 | 119 | 412 | 19,671,190 |
| 10,000 | 79,393 | 1 | 119 | 412 | 65,578,618 |

The number of rounds depends on n only through the initial coloring. As long as n is below the palette size of Linial's step (37² = 1,369 for Δ = 16), the identities are already the initial coloring and the palette is n. From then on it is fixed, and only the Linial rounds grow, like log* n. The number of messages is exactly rounds · 2|E|: every vertex sends to every neighbor in every round. With the rounds fixed it grows linearly in n, and in general it is O((Δ + log* n) · n · Δ).

**Growing Δ** (random graphs, n = 1,000).

| Δ | \|E\| | Linial | KW alone | Delta-Color | Delta-Color / Δ | messages |
|---|---|---|---|---|---|---|
| 4 | 1,909 | 1 | 25 | 25 | 6.2 | 99,268 |
| 8 | 3,925 | 1 | 54 | 175 | 21.9 | 1,381,600 |
| 16 | 7,937 | 0 | 102 | 427 | 26.7 | 6,778,198 |
| 32 | 15,944 | 0 | 165 | 626 | 19.6 | 19,961,888 |
| 64 | 31,953 | 0 | 260 | 921 | 14.4 | 58,857,426 |

For Δ = 4 no level can split (p = ⌊log 4⌋ = 2 ≤ I), so Delta-Color is exactly the KW procedure. For Δ ≥ 16 the identities are already the initial coloring (palette n = 1,000, below Linial's 4Δ²), which helps both algorithms; section 6.2 shows Δ = 64 with the full palette.

**Larger Δ, computed from the schedule** (no graph; n large enough for the palette q² ≈ 4Δ²). All columns are rounds divided by Δ. These numbers come from `deltaRounds` in `formulas.go`, which the tests check against real runs.

| Δ | KW | Delta-Color | of which split | merge | base |
|---|---|---|---|---|---|
| 2<sup>10</sup> | 13.0 | 19.45 | 11.15 | 5.00 | 3.30 |
| 2<sup>12</sup> | 15.0 | 18.39 | 9.14 | 6.00 | 3.25 |
| 2<sup>14</sup> | 17.0 | 17.80 | 7.51 | 6.00 | 4.29 |
| 2<sup>16</sup> | 19.0 | **14.73** | 3.48 | 7.00 | 4.25 |
| 2<sup>20</sup> | 23.0 | **12.76** | 1.76 | 7.00 | 4.00 |
| 2<sup>24</sup> | 27.0 | **11.58** | 0.58 | 7.00 | 4.00 |
| 2<sup>28</sup> | 31.0 | **11.22** | 0.22 | 7.00 | 4.00 |

### 6.4 Reading the tables

- **KW grows like Δ·log Δ.** Its rounds per unit of Δ are ⌈log(4Δ²/(Δ+1))⌉ ≈ log Δ + 2, which rises by 2 whenever Δ is multiplied by 4.
- **Delta-Color settles near 11·Δ.** The split costs about 2q·I = O(Δ<sup>ε</sup>·log² Δ) rounds, which is o(Δ) and fades. What remains is the merge, ⌈log(p²(d+1)/(Δ+1))⌉ ≈ ⌈log(I·p)⌉ = 7 per unit of Δ, and the base case, about I = 4 per unit of Δ.
- **The crossover is near Δ ≈ 2<sup>15</sup>.** Below it the split costs more than the logarithm it saves, so for every graph that can actually be simulated KW is faster. This is what "linear in Δ" means in practice: an asymptotic statement with a large constant.
- **At most one level really splits.** In every row the levels with a small p are skipped, because p ≤ I. Only the level with p = ⌊log Δ⌋ splits, so in this range the program behaves like Algorithm J and its merge still grows like log log Δ. A second level needs log log Δ > I, that is Δ > 2<sup>32</sup>. The full recursion of Theorem 4.6 pays off only beyond that.

---

## 7. How to run the code

Requires Go 1.21 or newer; no other dependencies.

```
cd code

go run .                                          # n = 100, Δ = 8: a split and the base case (default)
go run . -graph examples/petersen.txt -v 2        # the run of section 6.1, every message printed
go run . -graph examples/split10.txt -v 2         # the smallest input with a real split, every message
go run . -n 10 -deg 5 -v 2 -delay 300ms           # the same graph, slowly, to follow it in real time
go run . -n 3000 -deg 1000 -depth 2 -central      # Algorithm J on a dense graph, reference simulation only
go run . -table                                   # the tables of section 6.3 (about 20 seconds)
go test ./...                                     # all tests (about 15 seconds)
go test -race -run Network ./...                  # the network under the race detector (about 35 seconds)
```

| Flag | Meaning | Default |
|---|---|---|
| `-n N` | number of vertices of the random graph | 100 |
| `-deg D` | upper bound on its degrees; Δ is the largest degree that occurs | 8 |
| `-seed S` | seed of the random graph | 1 |
| `-graph FILE` | read the graph from a file instead: first n, then one edge `u v` per line, vertices 0..n−1, `#` starts a comment | none |
| `-depth I` | recursion depth: 0 = log* Δ as in the paper, 1 = base case only, 2 = Algorithm J | 0 |
| `-eps E` | the constant ε in q = p²·⌈Λ<sup>ε</sup>⌉ | 0.5 |
| `-v L` | log: 0 = summary, 1 = also "round r started", 2 = also every message "X sent M to Y" | 1 |
| `-delay T` | pause between rounds, e.g. `300ms` | 0 |
| `-central` | skip the network and run only the central reference simulation (for graphs too large to simulate with goroutines) | off |
| `-table` | print the tables of section 6.3 | off |

The source files are listed in `README.md`. A run prints the schedule, then the log, then the number of rounds and messages. It checks that the coloring is legal and uses at most Δ+1 colors, compares it with the central reference simulation, and prints the reference's level-by-level summary. For n ≤ 200 it also prints the coloring after each main step of the top split. It exits with an error if any check fails.
