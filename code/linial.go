package main

import "math"

// This file implements Linial's color reduction with polynomials over a
// prime field. One step is exactly the one-round recoloring of Theorem 4.3:
// each color is mapped to a set, no set is covered by the union of A others,
// and a vertex picks an element of its set that no neighbor's set contains.
//
// The set family: write a color as the coefficients of a polynomial f of
// degree <= d over F_q and take the set {(x, f(x)) : x in F_q}. Two different
// polynomials agree in at most d points, so A other sets cover at most d*A
// of the q points. With q > d*A one point is always free.

func isPrime(x int) bool {
	if x < 2 {
		return false
	}
	for i := 2; i*i <= x; i++ {
		if x%i == 0 {
			return false
		}
	}
	return true
}

func nextPrime(x int) int {
	x = max(x, 2)
	for !isPrime(x) {
		x++
	}
	return x
}

// powAtLeast reports whether b^e >= m, stopping before it can overflow.
func powAtLeast(b, e, m int) bool {
	r := 1
	for i := 0; i < e && r < m; i++ {
		r *= b
	}
	return r >= m
}

// polyParams picks the polynomial degree d and the prime q that give the
// smallest new palette q*q, subject to q > d*A (a free point exists) and
// q^(d+1) >= m (every one of the m colors gets its own polynomial).
func polyParams(m, A int) (deg, q int) {
	for d := 1; d <= 40; d++ {
		root := int(math.Pow(float64(m), 1/float64(d+1)))
		for root > 1 && powAtLeast(root-1, d+1, m) {
			root--
		}
		for !powAtLeast(root, d+1, m) {
			root++
		}
		c := nextPrime(max(d*A+1, root))
		if q == 0 || c < q {
			deg, q = d, c
		}
	}
	return deg, q
}

// linialColor is the local rule of one Linial step, as one vertex runs it:
// c is its color in 1..m, nbr the colors of its neighbors (at most A of
// them), and (d, q) = polyParams(m, A). It returns the new color in 1..q*q.
//
// Color c-1, written in base q, gives the coefficients of a polynomial f of
// degree <= d. The vertex takes the first x in F_q at which no neighbor's
// polynomial agrees with its own, and becomes the point (x, f(x)).
func linialColor(c int, nbr []int, d, q int) int {
	for x := 0; x < q; x++ {
		fv := polyEval(c, x, d, q)
		free := true
		for _, cu := range nbr {
			if polyEval(cu, x, d, q) == fv {
				free = false
				break
			}
		}
		if free {
			return x*q + fv + 1
		}
	}
	panic("linialColor: no free point; the input coloring is not legal or A is not a degree bound")
}

// polyEval evaluates at x the polynomial whose coefficients are the base-q
// digits of c-1 (lowest digit = constant term), modulo q.
func polyEval(c, x, d, q int) int {
	var coef [41]int
	c--
	for i := 0; i <= d; i++ {
		coef[i] = c % q
		c /= q
	}
	r := 0
	for i := d; i >= 0; i-- {
		r = (r*x + coef[i]) % q
	}
	return r
}

// linialStep applies linialColor to every vertex at once: one round of the
// central reference simulation. It turns a legal coloring with palette 1..m
// of a graph of maximum degree at most A into one with palette 1..q*q.
func linialStep(g *Graph, colors []int, m, A int) (out []int, newM int) {
	d, q := polyParams(m, A)
	out = make([]int, g.N())
	nbr := make([]int, 0, A)
	for v := range out {
		nbr = nbr[:0]
		for _, u := range g.Adj[v] {
			nbr = append(nbr, colors[u])
		}
		out[v] = linialColor(colors[v], nbr, d, q)
	}
	return out, q * q
}

// recolor is the one-round recoloring of Theorem 4.3: it shrinks the palette
// to O(A*A) when that is an improvement and leaves the coloring alone otherwise.
func recolor(g *Graph, colors []int, m, A int) ([]int, int) {
	if _, q := polyParams(m, A); q*q >= m {
		return colors, m
	}
	return linialStep(g, colors, m, A)
}

// InitialColoring computes a legal O(Δ²)-coloring from the vertex IDs by
// repeating linialStep until the palette stops shrinking. That takes about
// log* n rounds. The paper uses the Szegedy-Vishwanathan algorithm instead,
// which needs only half as many rounds; the result is the same kind of object.
func InitialColoring(g *Graph, delta int) (colors []int, m, rounds int) {
	n := g.N()
	colors = make([]int, n)
	for v := range colors {
		colors[v] = v + 1 // the unique ID is a legal n-coloring
	}
	m = max(n, 1)
	for {
		if _, q := polyParams(m, delta); q*q >= m {
			return colors, m, rounds
		}
		colors, m = linialStep(g, colors, m, delta)
		rounds++
	}
}
