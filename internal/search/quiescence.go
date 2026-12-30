package search

import (
	"ranga/internal/board"
)

// performs a quiescence search to evaluate quiet positions and avoid horizon effect
func (s *Searcher) Quiescence(b *board.Board, alpha, beta int) int {
	s.Seldepth = max(b.Ply, s.Seldepth)

	// guard against out-of-bounds at maximum search ply
	if b.Ply > MAX_PLY-1 {
		return s.Evaluate(b)
	}

	// record node so deeper nodes can detect repetitions against it
	s.stack[b.Ply].key = b.Key

	// node limit is checked on every node so it is exact
	if s.HardNodeLimit > 0 && s.Nodes >= s.HardNodeLimit {
		s.Stop.Store(true)
		return 0
	}

	// check timeout or cancel
	if s.Nodes&2047 == 0 && s.Stop.Load() {
		return 0
	}

	s.Nodes++

	// evaluate repetition or 50 move rule
	if (s.IsRepetition(b) || b.FiftyMove >= 100) && b.Ply != 0 {
		return 0
	}

	// check if current side king is in check
	var inCheck bool
	switch b.Side {
	case board.White:
		inCheck = b.IsSquareAttacked(board.Square(b.PieceBitBoards[board.WK].GetLSB()), board.Black)
	case board.Black:
		inCheck = b.IsSquareAttacked(board.Square(b.PieceBitBoards[board.BK].GetLSB()), board.White)
	}

	var standPat int
	bestScore := -INFINITY

	if !inCheck {
		standPat = s.Evaluate(b)
		bestScore = standPat

		if standPat >= beta {
			return standPat
		}

		if standPat > alpha {
			alpha = standPat
		}
	}

	ml := board.NewMoveList()

	// generate escape moves when in check, otherwise search captures only
	if inCheck {
		ml.GenerateMoves(b)
	} else {
		ml.GenerateCaptures(b)
	}

	s.sortMove(b, ml, board.NOMOVE)

	legalMoves := 0

	for count := range ml.Count {

		// when in check every legal move must be searched
		if !inCheck && s.SeeCapture(b, ml.Moves[count]) < 0 {
			continue
		}

		// delta pruning skip captures that can't possibly raise alpha
		if s.deltaPruning(alpha, standPat, inCheck, b, ml.Moves[count]) {
			continue
		}

		state := b.Preserve()

		s.stack[b.Ply].currMove = ml.Moves[count]
		s.stack[b.Ply].currPiece = b.Mailbox[ml.Moves[count].Source()]

		b.Ply++

		if !b.MakeMove(ml.Moves[count], false) {
			b.Ply--
			b.Restore(&state)
			continue
		}

		if s.NN != nil {
			s.NN.Update(&state, ml.Moves[count])
		}

		legalMoves++

		score := -s.Quiescence(b, -beta, -alpha)

		b.Ply--

		b.Restore(&state)

		if s.NN != nil {
			s.NN.Pop()
		}

		if s.Stop.Load() {
			return 0
		}

		if score > bestScore {
			bestScore = score
		}

		if score > alpha {
			if score >= beta {
				return score
			}
			alpha = score
		}
	}

	// checkmate detection
	if inCheck && legalMoves == 0 {
		return -ISMATE + b.Ply
	}

	return bestScore
}

// helper function for delta pruning
func (s *Searcher) deltaPruning(alpha, evaluation int, inCheck bool, b *board.Board, move board.Move) bool {

	if inCheck || !move.IsCapture() {
		return false
	}

	// don't prune near mate scores
	if alpha >= MATESCORE-MAX_PLY || alpha <= -MATESCORE+MAX_PLY {
		return false
	}

	captured := b.Mailbox[move.Target()]

	// en passant captures the pawn behind the target square
	if move.IsEnpass() {
		if b.Side == board.White {
			captured = board.BP
		} else {
			captured = board.WP
		}
	}

	gain := abs(board.PieceValue[captured])

	// actual promoted piece value
	if move.IsPromotion() {
		gain += abs(board.PieceValue[move.Promoted(b.Side)]) - abs(board.PieceValue[board.WP])
	}

	return evaluation+gain+BIG_DELTA < alpha
}
