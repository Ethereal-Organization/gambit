// Package engine is a small, dependency-free chess engine.
//
// Squares are 0..63 with a1 = 0, h1 = 7, a8 = 56. Moves are made and unmade
// on a single Position; the undo record is all the caller needs to rewind.
package engine

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// StartFEN is the standard chess starting position.
const StartFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

// Color is the side to move or the owner of a piece.
type Color int

const (
	White Color = iota
	Black
)

// Other returns the opposing color.
func (c Color) Other() Color { return c ^ 1 }

// PieceType is a piece without its color.
type PieceType int

const (
	NoPiece PieceType = iota
	Pawn
	Knight
	Bishop
	Rook
	Queen
	King
)

// Piece is a colored piece. The zero value is an empty square.
type Piece uint8

const (
	Empty Piece = iota
	WhitePawn
	WhiteKnight
	WhiteBishop
	WhiteRook
	WhiteQueen
	WhiteKing
	BlackPawn
	BlackKnight
	BlackBishop
	BlackRook
	BlackQueen
	BlackKing
)

func makePiece(c Color, t PieceType) Piece {
	if c == White {
		return Piece(t)
	}
	return Piece(int(t) + 6)
}

// Color reports the piece's owner. It is only valid for non-empty pieces.
func (p Piece) Color() Color { return Color((p - 1) / 6) }

// Type reports the piece type. It is only valid for non-empty pieces.
func (p Piece) Type() PieceType { return PieceType((p-1)%6 + 1) }

// FENChar returns the piece's FEN character.
func (p Piece) FENChar() byte { return " PNBRQKpnbrqk"[p] }

func pieceFromFEN(ch byte) (Piece, bool) {
	i := strings.IndexByte("PNBRQKpnbrqk", ch)
	if i < 0 {
		return Empty, false
	}
	return Piece(i + 1), true
}

// Castling rights, as a bitset.
const (
	CastleWhiteKing uint8 = 1 << iota
	CastleWhiteQueen
	CastleBlackKing
	CastleBlackQueen
)

// Move is a from/to pair with an optional promotion.
type Move struct {
	From, To uint8
	Promo    PieceType
}

// String renders a move in UCI notation, e.g. "e2e4" or "a7a8q".
func (m Move) String() string {
	if m.Promo == NoPiece {
		return SquareName(int(m.From)) + SquareName(int(m.To))
	}
	return SquareName(int(m.From)) + SquareName(int(m.To)) + string(" pnbrqk"[m.Promo])
}

// SquareName renders a square as "e4".
func SquareName(sq int) string {
	return string([]byte{byte('a' + sq%8), byte('1' + sq/8)})
}

// ParseSquare reads a square name such as "e4".
func ParseSquare(s string) (int, bool) {
	if len(s) < 2 {
		return 0, false
	}
	f := int(s[0] - 'a')
	r := int(s[1] - '1')
	if f < 0 || f > 7 || r < 0 || r > 7 {
		return 0, false
	}
	return r*8 + f, true
}

// Position is a complete chess position. The slice-free layout makes it cheap
// to copy, which the UCI layer does before handing it to a search goroutine.
type Position struct {
	Board    [64]Piece
	Side     Color
	Castle   uint8
	Ep       int // en passant target square, or -1
	Halfmove int
	Fullmove int
	Kings    [2]int
	// Key is the Zobrist fingerprint of the position. MakeMove keeps it up to
	// date so the search can index the transposition table without hashing
	// the whole board at every node.
	Key uint64
}

// StartPosition returns the initial position.
func StartPosition() *Position {
	p, err := ParseFEN(StartFEN)
	if err != nil {
		panic(err)
	}
	return p
}

// ParseFEN builds a position from a FEN string. The halfmove and fullmove
// fields are optional.
func ParseFEN(fen string) (*Position, error) {
	fields := strings.Fields(fen)
	if len(fields) < 4 {
		return nil, errors.New("fen: need at least 4 fields")
	}
	p := &Position{Ep: -1, Kings: [2]int{-1, -1}}

	ranks := strings.Split(fields[0], "/")
	if len(ranks) != 8 {
		return nil, fmt.Errorf("fen: board must have 8 ranks, got %d", len(ranks))
	}
	for row, rankStr := range ranks {
		r := 7 - row
		f := 0
		for i := 0; i < len(rankStr); i++ {
			ch := rankStr[i]
			if ch >= '1' && ch <= '8' {
				f += int(ch - '0')
				continue
			}
			pc, ok := pieceFromFEN(ch)
			if !ok {
				return nil, fmt.Errorf("fen: bad piece %q", ch)
			}
			if f > 7 {
				return nil, fmt.Errorf("fen: rank %d overflows", 8-row)
			}
			sq := r*8 + f
			p.Board[sq] = pc
			if pc.Type() == King {
				p.Kings[pc.Color()] = sq
			}
			f++
		}
		if f != 8 {
			return nil, fmt.Errorf("fen: rank %d has %d files", 8-row, f)
		}
	}

	switch fields[1] {
	case "w":
		p.Side = White
	case "b":
		p.Side = Black
	default:
		return nil, fmt.Errorf("fen: bad side to move %q", fields[1])
	}

	for _, ch := range fields[2] {
		switch ch {
		case 'K', 'H':
			p.Castle |= CastleWhiteKing
		case 'Q', 'A':
			p.Castle |= CastleWhiteQueen
		case 'k', 'h':
			p.Castle |= CastleBlackKing
		case 'q', 'a':
			p.Castle |= CastleBlackQueen
		case '-':
		default:
			return nil, fmt.Errorf("fen: bad castling field %q", fields[2])
		}
	}

	if fields[3] != "-" {
		sq, ok := ParseSquare(fields[3])
		if !ok {
			return nil, fmt.Errorf("fen: bad en passant square %q", fields[3])
		}
		p.Ep = sq
	}
	if len(fields) > 4 {
		p.Halfmove = atoi(fields[4])
	}
	if len(fields) > 5 {
		p.Fullmove = atoi(fields[5])
	}
	if p.Fullmove < 1 {
		p.Fullmove = 1
	}
	if p.Kings[White] < 0 || p.Kings[Black] < 0 {
		return nil, errors.New("fen: missing a king")
	}
	p.Key = p.computeKey()
	return p, nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// FEN renders the position in Forsyth-Edwards Notation.
func (p *Position) FEN() string {
	var b strings.Builder
	for r := 7; r >= 0; r-- {
		empty := 0
		for f := 0; f < 8; f++ {
			pc := p.Board[r*8+f]
			if pc == Empty {
				empty++
				continue
			}
			if empty > 0 {
				b.WriteByte(byte('0' + empty))
				empty = 0
			}
			b.WriteByte(pc.FENChar())
		}
		if empty > 0 {
			b.WriteByte(byte('0' + empty))
		}
		if r > 0 {
			b.WriteByte('/')
		}
	}

	b.WriteByte(' ')
	if p.Side == White {
		b.WriteByte('w')
	} else {
		b.WriteByte('b')
	}

	b.WriteByte(' ')
	if p.Castle == 0 {
		b.WriteByte('-')
	} else {
		if p.Castle&CastleWhiteKing != 0 {
			b.WriteByte('K')
		}
		if p.Castle&CastleWhiteQueen != 0 {
			b.WriteByte('Q')
		}
		if p.Castle&CastleBlackKing != 0 {
			b.WriteByte('k')
		}
		if p.Castle&CastleBlackQueen != 0 {
			b.WriteByte('q')
		}
	}

	b.WriteByte(' ')
	if p.Ep < 0 {
		b.WriteByte('-')
	} else {
		b.WriteString(SquareName(p.Ep))
	}

	fmt.Fprintf(&b, " %d %d", p.Halfmove, p.Fullmove)
	return b.String()
}

// String draws the board, then the FEN and the side to move.
func (p *Position) String() string {
	var b strings.Builder
	for r := 7; r >= 0; r-- {
		fmt.Fprintf(&b, "%d ", r+1)
		for f := 0; f < 8; f++ {
			pc := p.Board[r*8+f]
			if pc == Empty {
				b.WriteString(". ")
			} else {
				b.WriteByte(pc.FENChar())
				b.WriteByte(' ')
			}
		}
		b.WriteByte('\n')
	}
	b.WriteString("  a b c d e f g h\n")
	side := "white"
	if p.Side == Black {
		side = "black"
	}
	fmt.Fprintf(&b, "fen: %s\nturn: %s\n", p.FEN(), side)
	return b.String()
}

// undo holds everything MakeMove changed. It is intentionally small: one is
// created for every node in the search tree.
type undo struct {
	move       Move
	captured   Piece
	capturedSq int8 // -1 when nothing was captured
	castle     uint8
	ep         int
	halfmove   int
	fullmove   int
	kings      [2]int
	key        uint64
}

// MakeMove applies m and returns the state needed by UnmakeMove.
func (p *Position) MakeMove(m Move) undo {
	u := undo{
		move:       m,
		capturedSq: -1,
		castle:     p.Castle,
		ep:         p.Ep,
		halfmove:   p.Halfmove,
		fullmove:   p.Fullmove,
		kings:      p.Kings,
		key:        p.Key,
	}

	moving := p.Board[m.From]
	us := moving.Color()
	dir := 8
	if us == Black {
		dir = -8
	}

	// Hash out the state that is about to change.
	k := p.Key
	if p.Ep >= 0 {
		k ^= zobrist.ep[p.Ep]
	}
	k ^= zobrist.castle[p.Castle]
	k ^= zobrist.piece[us][moving.Type()][int(m.From)]
	k ^= zobrist.side

	// Captures, including en passant (where the captured pawn is not on To).
	if p.Board[m.To] != Empty {
		u.captured = p.Board[m.To]
		u.capturedSq = int8(m.To)
		k ^= zobrist.piece[u.captured.Color()][u.captured.Type()][int(m.To)]
	} else if moving.Type() == Pawn && int(m.To) == p.Ep {
		capSq := int(m.To) - dir
		u.captured = p.Board[capSq]
		u.capturedSq = int8(capSq)
		p.Board[capSq] = Empty
		k ^= zobrist.piece[u.captured.Color()][u.captured.Type()][capSq]
	}

	p.Board[m.From] = Empty
	p.Board[m.To] = moving
	if moving.Type() == Pawn && (int(m.To)>>3 == 0 || int(m.To)>>3 == 7) {
		p.Board[m.To] = makePiece(us, m.Promo)
	}
	k ^= zobrist.piece[us][p.Board[m.To].Type()][int(m.To)]

	// Move the rook when the king castles.
	if moving.Type() == King {
		df := int(m.To) - int(m.From)
		if df == 2 || df == -2 {
			rank := 0
			if us == Black {
				rank = 7
			}
			from, to := 7+rank*8, 5+rank*8
			if df == -2 {
				from, to = 0+rank*8, 3+rank*8
			}
			p.Board[to] = p.Board[from]
			p.Board[from] = Empty
			k ^= zobrist.piece[us][Rook][from]
			k ^= zobrist.piece[us][Rook][to]
		}
		p.Kings[us] = int(m.To)
	}

	// Castling rights vanish when the king or a home rook moves, or when a
	// home rook is captured.
	clearRights := func(sq int) {
		switch sq {
		case 4:
			p.Castle &^= CastleWhiteKing | CastleWhiteQueen
		case 0:
			p.Castle &^= CastleWhiteQueen
		case 7:
			p.Castle &^= CastleWhiteKing
		case 60:
			p.Castle &^= CastleBlackKing | CastleBlackQueen
		case 56:
			p.Castle &^= CastleBlackQueen
		case 63:
			p.Castle &^= CastleBlackKing
		}
	}
	clearRights(int(m.From))
	clearRights(int(m.To))
	k ^= zobrist.castle[p.Castle]

	p.Ep = -1
	if moving.Type() == Pawn {
		if diff := int(m.To) - int(m.From); diff == 16 || diff == -16 {
			p.Ep = (int(m.To) + int(m.From)) / 2
		}
	}
	if p.Ep >= 0 {
		k ^= zobrist.ep[p.Ep]
	}

	if moving.Type() == Pawn || u.captured != Empty {
		p.Halfmove = 0
	} else {
		p.Halfmove++
	}
	if us == Black {
		p.Fullmove++
	}
	p.Side = p.Side.Other()
	p.Key = k
	return u
}

// UnmakeMove reverts a move made by MakeMove.
func (p *Position) UnmakeMove(u undo) {
	m := u.move
	p.Side = p.Side.Other()
	p.Castle = u.castle
	p.Ep = u.ep
	p.Halfmove = u.halfmove
	p.Fullmove = u.fullmove
	p.Kings = u.kings
	p.Key = u.key

	p.Board[m.From] = p.Board[m.To]
	if m.Promo != NoPiece {
		p.Board[m.From] = makePiece(p.Side, Pawn)
	}
	p.Board[m.To] = Empty

	if p.Board[m.From].Type() == King {
		df := int(m.To) - int(m.From)
		if df == 2 || df == -2 {
			rank := 0
			if p.Side == Black {
				rank = 7
			}
			from, to := 7+rank*8, 5+rank*8
			if df == -2 {
				from, to = 0+rank*8, 3+rank*8
			}
			p.Board[from] = p.Board[to]
			p.Board[to] = Empty
		}
	}

	if u.capturedSq >= 0 {
		p.Board[u.capturedSq] = u.captured
	}
}
