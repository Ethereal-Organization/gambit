package engine

var (
	knightDeltas = [][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	kingDeltas   = [][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}
	bishopDirs   = [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	rookDirs     = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	queenDirs    = append(append([][2]int{}, bishopDirs...), rookDirs...)
)

func onboard(f, r int) bool { return f >= 0 && f < 8 && r >= 0 && r < 8 }

// LegalMoves returns every legal move in the current position.
func (p *Position) LegalMoves() []Move {
	pseudo := p.pseudoMoves(false)
	legal := make([]Move, 0, len(pseudo))
	us := p.Side
	for _, m := range pseudo {
		u := p.MakeMove(m)
		if !p.IsAttacked(p.Kings[us], us.Other()) {
			legal = append(legal, m)
		}
		p.UnmakeMove(u)
	}
	return legal
}

// captureMoves is the quiescence variant of LegalMoves: captures, en passant
// and promotions only.
func (p *Position) captureMoves() []Move {
	pseudo := p.pseudoMoves(true)
	captures := make([]Move, 0, len(pseudo))
	us := p.Side
	for _, m := range pseudo {
		u := p.MakeMove(m)
		if !p.IsAttacked(p.Kings[us], us.Other()) {
			captures = append(captures, m)
		}
		p.UnmakeMove(u)
	}
	return captures
}

// pseudoMoves generates moves without checking whether they leave the mover's
// king in check. capturesOnly is used by quiescence search.
func (p *Position) pseudoMoves(capturesOnly bool) []Move {
	moves := make([]Move, 0, 64)
	us := p.Side
	for sq := 0; sq < 64; sq++ {
		pc := p.Board[sq]
		if pc == Empty || pc.Color() != us {
			continue
		}
		f, r := sq&7, sq>>3
		from := uint8(sq)

		addTarget := func(to int) {
			target := p.Board[to]
			if target == Empty {
				if !capturesOnly {
					moves = append(moves, Move{From: from, To: uint8(to)})
				}
			} else if target.Color() != us {
				moves = append(moves, Move{From: from, To: uint8(to)})
			}
		}

		switch pc.Type() {
		case Pawn:
			dir, startRank, promoRank := 1, 1, 7
			if us == Black {
				dir, startRank, promoRank = -1, 6, 0
			}
			addPromotions := func(to int) {
				for _, promo := range []PieceType{Queen, Rook, Bishop, Knight} {
					moves = append(moves, Move{From: from, To: uint8(to), Promo: promo})
				}
			}

			one := sq + dir*8
			if rank := r + dir; rank >= 0 && rank < 8 && p.Board[one] == Empty {
				if rank == promoRank {
					addPromotions(one)
				} else if !capturesOnly {
					moves = append(moves, Move{From: from, To: uint8(one)})
					if r == startRank && p.Board[one+dir*8] == Empty {
						moves = append(moves, Move{From: from, To: uint8(one + dir*8)})
					}
				}
			}
			for _, df := range []int{-1, 1} {
				nf, nr := f+df, r+dir
				if !onboard(nf, nr) {
					continue
				}
				to := nr*8 + nf
				target := p.Board[to]
				if target != Empty && target.Color() != us {
					if nr == promoRank {
						addPromotions(to)
					} else {
						moves = append(moves, Move{From: from, To: uint8(to)})
					}
				} else if target == Empty && to == p.Ep {
					// Guard against FENs that claim an en passant square with
					// no pawn to capture.
					capSq := to - dir*8
					if cap := p.Board[capSq]; cap != Empty && cap.Type() == Pawn && cap.Color() != us {
						moves = append(moves, Move{From: from, To: uint8(to)})
					}
				}
			}

		case Knight, King:
			deltas := knightDeltas
			if pc.Type() == King {
				deltas = kingDeltas
			}
			for _, d := range deltas {
				nf, nr := f+d[0], r+d[1]
				if onboard(nf, nr) {
					addTarget(nr*8 + nf)
				}
			}
			if pc.Type() == King && !capturesOnly {
				p.addCastles(&moves, us)
			}

		case Bishop, Rook, Queen:
			dirs := bishopDirs
			if pc.Type() == Rook {
				dirs = rookDirs
			} else if pc.Type() == Queen {
				dirs = queenDirs
			}
			for _, d := range dirs {
				nf, nr := f+d[0], r+d[1]
				for onboard(nf, nr) {
					to := nr*8 + nf
					target := p.Board[to]
					if target == Empty {
						if !capturesOnly {
							moves = append(moves, Move{From: from, To: uint8(to)})
						}
					} else {
						if target.Color() != us {
							moves = append(moves, Move{From: from, To: uint8(to)})
						}
						break
					}
					nf += d[0]
					nr += d[1]
				}
			}
		}
	}
	return moves
}

func (p *Position) addCastles(moves *[]Move, us Color) {
	kingSq := 4
	if us == Black {
		kingSq = 60
	}
	if p.Kings[us] != kingSq {
		return
	}
	if us == White {
		if p.Castle&CastleWhiteKing != 0 &&
			p.Board[5] == Empty && p.Board[6] == Empty &&
			!p.IsAttacked(4, Black) && !p.IsAttacked(5, Black) && !p.IsAttacked(6, Black) {
			*moves = append(*moves, Move{From: 4, To: 6})
		}
		if p.Castle&CastleWhiteQueen != 0 &&
			p.Board[1] == Empty && p.Board[2] == Empty && p.Board[3] == Empty &&
			!p.IsAttacked(4, Black) && !p.IsAttacked(3, Black) && !p.IsAttacked(2, Black) {
			*moves = append(*moves, Move{From: 4, To: 2})
		}
		return
	}
	if p.Castle&CastleBlackKing != 0 &&
		p.Board[61] == Empty && p.Board[62] == Empty &&
		!p.IsAttacked(60, White) && !p.IsAttacked(61, White) && !p.IsAttacked(62, White) {
		*moves = append(*moves, Move{From: 60, To: 62})
	}
	if p.Castle&CastleBlackQueen != 0 &&
		p.Board[57] == Empty && p.Board[58] == Empty && p.Board[59] == Empty &&
		!p.IsAttacked(60, White) && !p.IsAttacked(59, White) && !p.IsAttacked(58, White) {
		*moves = append(*moves, Move{From: 60, To: 58})
	}
}

// IsAttacked reports whether sq is attacked by any piece of color by.
func (p *Position) IsAttacked(sq int, by Color) bool {
	f, r := sq&7, sq>>3

	// Pawns. A white pawn attacks upward, so attackers sit one rank below.
	if by == White {
		if r > 0 {
			if f > 0 && p.Board[sq-9] == WhitePawn {
				return true
			}
			if f < 7 && p.Board[sq-7] == WhitePawn {
				return true
			}
		}
	} else {
		if r < 7 {
			if f > 0 && p.Board[sq+7] == BlackPawn {
				return true
			}
			if f < 7 && p.Board[sq+9] == BlackPawn {
				return true
			}
		}
	}

	for _, d := range knightDeltas {
		nf, nr := f+d[0], r+d[1]
		if onboard(nf, nr) {
			pc := p.Board[nr*8+nf]
			if pc != Empty && pc.Color() == by && pc.Type() == Knight {
				return true
			}
		}
	}
	for _, d := range kingDeltas {
		nf, nr := f+d[0], r+d[1]
		if onboard(nf, nr) {
			pc := p.Board[nr*8+nf]
			if pc != Empty && pc.Color() == by && pc.Type() == King {
				return true
			}
		}
	}

	ray := func(dirs [][2]int, slider PieceType) bool {
		for _, d := range dirs {
			nf, nr := f+d[0], r+d[1]
			for onboard(nf, nr) {
				pc := p.Board[nr*8+nf]
				if pc != Empty {
					if pc.Color() == by && (pc.Type() == slider || pc.Type() == Queen) {
						return true
					}
					break
				}
				nf += d[0]
				nr += d[1]
			}
		}
		return false
	}
	return ray(rookDirs, Rook) || ray(bishopDirs, Bishop)
}

// InCheck reports whether color c's king is attacked.
func (p *Position) InCheck(c Color) bool {
	return p.IsAttacked(p.Kings[c], c.Other())
}

// ParseUCIMove matches s against the current legal moves. It also accepts the
// king-takes-rook encoding used by UCI front ends in Chess960 mode, because
// Nibbler always speaks that dialect even for standard chess.
func (p *Position) ParseUCIMove(s string) (Move, bool) {
	legal := p.LegalMoves()
	for _, m := range legal {
		if m.String() == s {
			return m, true
		}
	}
	if len(s) != 4 {
		return Move{}, false
	}
	from, okFrom := ParseSquare(s[:2])
	to, okTo := ParseSquare(s[2:])
	if !okFrom || !okTo {
		return Move{}, false
	}
	king := p.Board[from]
	if king.Type() != King || king.Color() != p.Side {
		return Move{}, false
	}
	rook := p.Board[to]
	if rook.Type() != Rook || rook.Color() != p.Side || from/8 != to/8 {
		return Move{}, false
	}
	kingTo := to
	if to > from {
		kingTo = (from/8)*8 + 6
	} else {
		kingTo = (from/8)*8 + 2
	}
	for _, m := range legal {
		if int(m.From) == from && int(m.To) == kingTo {
			return m, true
		}
	}
	return Move{}, false
}
