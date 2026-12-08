package engine

import "math/bits"

// Piece values in centipawns. King material is folded into mate scores.
var pieceValue = [7]int{0, 100, 320, 330, 500, 900, 0}

// Piece-square tables, written with rank 1 first. They are read from White's
// point of view; black mirrors the rank. Values are small nudges on top of
// material, not a replacement for it.
var (
	pawnPST = [8][8]int{
		{0, 0, 0, 0, 0, 0, 0, 0},
		{5, 10, 10, -20, -20, 10, 10, 5},
		{5, -5, -10, 0, 0, -10, -5, 5},
		{0, 0, 0, 20, 20, 0, 0, 0},
		{5, 5, 10, 25, 25, 10, 5, 5},
		{10, 10, 20, 30, 30, 20, 10, 10},
		{50, 50, 50, 50, 50, 50, 50, 50},
		{0, 0, 0, 0, 0, 0, 0, 0},
	}
	knightPST = [8][8]int{
		{-50, -40, -30, -30, -30, -30, -40, -50},
		{-40, -20, 0, 5, 5, 0, -20, -40},
		{-30, 5, 10, 15, 15, 10, 5, -30},
		{-30, 0, 15, 20, 20, 15, 0, -30},
		{-30, 5, 15, 20, 20, 15, 5, -30},
		{-30, 0, 10, 15, 15, 10, 0, -30},
		{-40, -20, 0, 0, 0, 0, -20, -40},
		{-50, -40, -30, -30, -30, -30, -40, -50},
	}
	bishopPST = [8][8]int{
		{-20, -10, -10, -10, -10, -10, -10, -20},
		{-10, 5, 0, 0, 0, 0, 5, -10},
		{-10, 10, 10, 10, 10, 10, 10, -10},
		{-10, 0, 10, 10, 10, 10, 0, -10},
		{-10, 5, 5, 10, 10, 5, 5, -10},
		{-10, 0, 5, 10, 10, 5, 0, -10},
		{-10, 0, 0, 0, 0, 0, 0, -10},
		{-20, -10, -10, -10, -10, -10, -10, -20},
	}
	rookPST = [8][8]int{
		{0, 0, 0, 5, 5, 0, 0, 0},
		{-5, 0, 0, 0, 0, 0, 0, -5},
		{-5, 0, 0, 0, 0, 0, 0, -5},
		{-5, 0, 0, 0, 0, 0, 0, -5},
		{-5, 0, 0, 0, 0, 0, 0, -5},
		{-5, 0, 0, 0, 0, 0, 0, -5},
		{5, 10, 10, 10, 10, 10, 10, 5},
		{0, 0, 0, 0, 0, 0, 0, 0},
	}
	queenPST = [8][8]int{
		{-20, -10, -10, -5, -5, -10, -10, -20},
		{-10, 0, 5, 0, 0, 0, 0, -10},
		{-10, 5, 5, 5, 5, 5, 0, -10},
		{0, 0, 5, 5, 5, 5, 0, -5},
		{-5, 0, 5, 5, 5, 5, 0, -5},
		{-10, 0, 5, 5, 5, 5, 0, -10},
		{-10, 0, 0, 0, 0, 0, 0, -10},
		{-20, -10, -10, -5, -5, -10, -10, -20},
	}
	kingPST = [8][8]int{
		{20, 30, 10, 0, 0, 10, 30, 20},
		{20, 20, 0, 0, 0, 0, 20, 20},
		{-10, -20, -20, -20, -20, -20, -20, -10},
		{-20, -30, -30, -40, -40, -30, -30, -20},
		{-30, -40, -40, -50, -50, -40, -40, -30},
		{-30, -40, -40, -50, -50, -40, -40, -30},
		{-30, -40, -40, -50, -50, -40, -40, -30},
		{-30, -40, -40, -50, -50, -40, -40, -30},
	}
	// The king belongs in the centre once the board is bare; the midgame table
	// above would keep it hiding on the back rank and lose endgames.
	kingEndgamePST = [8][8]int{
		{-50, -30, -30, -30, -30, -30, -30, -50},
		{-30, -30, 0, 0, 0, 0, -30, -30},
		{-30, -10, 20, 30, 30, 20, -10, -30},
		{-30, -10, 30, 40, 40, 30, -10, -30},
		{-30, -10, 30, 40, 40, 30, -10, -30},
		{-30, -10, 20, 30, 30, 20, -10, -30},
		{-30, -30, 0, 0, 0, 0, -30, -30},
		{-50, -30, -30, -30, -30, -30, -30, -50},
	}
	pst = [7][8][8]int{
		{}, pawnPST, knightPST, bishopPST, rookPST, queenPST, kingPST,
	}
)

// Passed pawn bonuses by relative rank. The endgame values are much larger:
// a pawn with a clear path matters most once the board is empty.
var (
	passedMG = [8]int{0, 5, 10, 20, 35, 60, 100, 0}
	passedEG = [8]int{0, 10, 20, 40, 70, 120, 180, 0}
)

// Evaluate returns the static score in centipawns from the side to move's
// point of view. Positive is good for the side to move.
func (p *Position) Evaluate() int {
	score := 0
	phase := 0 // 24 with all the pieces, 0 with bare kings
	kingMG, kingEG := 0, 0
	bishops := [2]int{}
	var pawnRank [2][8]uint8 // per file, a bit per occupied rank
	var rooks [2][10]int
	rookCount := [2]int{}

	for sq, pc := range p.Board {
		if pc == Empty {
			continue
		}
		t := pc.Type()
		c := pc.Color()
		r, f := sq>>3, sq&7
		switch t {
		case Knight, Bishop:
			phase++
		case Rook:
			phase += 2
			if rookCount[c] < len(rooks[c]) {
				rooks[c][rookCount[c]] = sq
				rookCount[c]++
			}
		case Queen:
			phase += 4
		case Pawn:
			pawnRank[c][f] |= 1 << r
		}
		if t == Bishop {
			bishops[c]++
		}
		v := pieceValue[t]
		if c == White {
			if t == King {
				kingMG += kingPST[r][f]
				kingEG += kingEndgamePST[r][f]
				continue
			}
			v += pst[t][r][f]
			score += v
		} else {
			if t == King {
				kingMG -= kingPST[7-r][f]
				kingEG -= kingEndgamePST[7-r][f]
				continue
			}
			v += pst[t][7-r][f]
			score -= v
		}
	}
	if phase > 24 {
		phase = 24
	}

	score += (kingMG*phase + kingEG*(24-phase)) / 24
	if bishops[White] >= 2 {
		score += 30
	}
	if bishops[Black] >= 2 {
		score -= 30
	}

	score += passedPawnScore(pawnRank, White, phase)
	score -= passedPawnScore(pawnRank, Black, phase)
	score += rookFileScore(rooks[White][:rookCount[White]], pawnRank, White)
	score -= rookFileScore(rooks[Black][:rookCount[Black]], pawnRank, Black)

	if p.Side == Black {
		return -score
	}
	return score
}

// passedPawnScore rewards pawns with no enemy pawn ahead on their own or an
// adjacent file. pawnRank is the side's per-file rank mask.
func passedPawnScore(pawnRank [2][8]uint8, c Color, phase int) int {
	us, them := c, c.Other()
	total := 0
	for f := 0; f < 8; f++ {
		mask := pawnRank[us][f]
		for mask != 0 {
			r := bits.TrailingZeros8(mask)
			mask &^= 1 << r

			ahead := uint8(0xFF) << (r + 1) // ranks above
			if c == Black {
				ahead = (1 << r) - 1 // ranks below
			}
			passed := true
			for af := f - 1; af <= f+1; af++ {
				if af < 0 || af > 7 {
					continue
				}
				if pawnRank[them][af]&ahead != 0 {
					passed = false
					break
				}
			}
			if !passed {
				continue
			}
			rel := r
			if c == Black {
				rel = 7 - r
			}
			total += (passedMG[rel]*phase + passedEG[rel]*(24-phase)) / 24
		}
	}
	return total
}

// rookFileScore gives a bonus to rooks with no friendly pawns in front of
// them, and a little more when the file is completely open.
func rookFileScore(rooks []int, pawnRank [2][8]uint8, c Color) int {
	total := 0
	for _, sq := range rooks {
		f := sq & 7
		own, enemy := pawnRank[c][f], pawnRank[c.Other()][f]
		if own == 0 {
			if enemy == 0 {
				total += 25
			} else {
				total += 12
			}
		}
	}
	return total
}
