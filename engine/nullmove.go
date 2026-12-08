package engine

// MakeNull passes the turn without moving a piece. Null-move pruning searches
// what happens if the opponent moves twice; if that is already good enough to
// reach beta, the real move is very likely good too. UnmakeNull restores the
// exact position, key included.
func (p *Position) MakeNull() undo {
	u := undo{
		castle:     p.Castle,
		ep:         p.Ep,
		halfmove:   p.Halfmove,
		fullmove:   p.Fullmove,
		kings:      p.Kings,
		key:        p.Key,
		capturedSq: -1,
	}
	k := p.Key
	if p.Ep >= 0 {
		k ^= zobrist.ep[p.Ep]
	}
	k ^= zobrist.side
	p.Ep = -1
	p.Side = p.Side.Other()
	p.Halfmove++
	p.Key = k
	return u
}

// UnmakeNull reverts a null move.
func (p *Position) UnmakeNull(u undo) {
	p.Side = p.Side.Other()
	p.Castle = u.castle
	p.Ep = u.ep
	p.Halfmove = u.halfmove
	p.Fullmove = u.fullmove
	p.Kings = u.kings
	p.Key = u.key
}

// hasNonPawnMaterial reports whether c still has a knight, bishop, rook or
// queen. Null-move pruning is unsafe in bare-pawn endings, where having the
// move is often a disadvantage.
func (p *Position) hasNonPawnMaterial(c Color) bool {
	for _, pc := range p.Board {
		if pc == Empty || pc.Color() != c {
			continue
		}
		switch pc.Type() {
		case Knight, Bishop, Rook, Queen:
			return true
		}
	}
	return false
}
