package engine

// Zobrist keys give every position a cheap 64-bit fingerprint, which is what
// makes a transposition table possible. The table is filled from a fixed seed
// so every build and test agrees on the keys.

var zobrist struct {
	piece  [2][7][64]uint64
	side   uint64
	castle [16]uint64
	ep     [65]uint64
}

func init() {
	// xorshift64*: no dependency, deterministic, and random enough for hashing.
	state := uint64(0x9E3779B97F4A7C15)
	next := func() uint64 {
		state ^= state >> 12
		state ^= state << 25
		state ^= state >> 27
		return state * 2685821657736338717
	}
	for c := 0; c < 2; c++ {
		for t := 1; t < 7; t++ {
			for sq := 0; sq < 64; sq++ {
				zobrist.piece[c][t][sq] = next()
			}
		}
	}
	zobrist.side = next()
	for i := range zobrist.castle {
		zobrist.castle[i] = next()
	}
	for i := range zobrist.ep {
		zobrist.ep[i] = next()
	}
}

// computeKey builds the key from scratch. MakeMove maintains it incrementally;
// the two must always agree.
func (p *Position) computeKey() uint64 {
	var k uint64
	for sq, pc := range p.Board {
		if pc == Empty {
			continue
		}
		k ^= zobrist.piece[pc.Color()][pc.Type()][sq]
	}
	if p.Side == Black {
		k ^= zobrist.side
	}
	k ^= zobrist.castle[p.Castle]
	if p.Ep >= 0 {
		k ^= zobrist.ep[p.Ep]
	}
	return k
}
