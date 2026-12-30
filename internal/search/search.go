package search

import (
	"ranga/internal/board"
	"ranga/internal/evaluate"
	"ranga/internal/evaluate/nnue"
	"sync/atomic"
)

// coordinates search tree execution
type Searcher struct {
	evaluate.Evaluator // static evaluation to score positions at leaf nodes
	NN                 *nnue.NNUE
	PV                 PVTable               // stores and tracks the pv line found during search
	TT                 *TranspositionTable   // caches position evaluations and cutoffs
	History            [12][64]int           // maintains history heuristic scores [piece][targetSq]
	CounterMoves       [12][64]board.Move    // [prevPiece][prevTarget] -> refutation
	ContHist           [12][64][12][64]int16 // [prevPiece][prevTarget][piece][target]
	Nodes              int                   // nodes visited that search
	SoftNodeLimit      int
	HardNodeLimit      int          // max number of nodes to visit
	Stop               *atomic.Bool // shared stop flag across all threads
	Seldepth           int
	game               []uint64 // positions before the root that can still repeat
	stack              NodeStack
}

// instantiates new searcher
func NewSearcher(eval evaluate.Evaluator, tt *TranspositionTable, stop *atomic.Bool) *Searcher {
	s := Searcher{
		Evaluator:     eval,
		PV:            PVTable{},
		TT:            tt,
		History:       [12][64]int{},
		Nodes:         0,
		SoftNodeLimit: 0,
		HardNodeLimit: 0,
		Stop:          stop,
	}

	// only evaluator is NNUE
	if nn, ok := eval.(*nnue.NNUE); ok {
		s.NN = nn
	}

	return &s
}

// clears searcher state
func (s *Searcher) Reset() {
	s.PV.Clear()
	s.stack.reset()
	s.History = [12][64]int{}
	s.ContHist = [12][64][12][64]int16{}

	for p := range s.CounterMoves {
		for sq := range s.CounterMoves[p] {
			s.CounterMoves[p][sq] = board.NOMOVE
		}
	}
}

// clears everything, including transposition table
func (s *Searcher) NewGame() {
	s.Reset()
	s.TT.Clear()
}

// executes main alpha-beta minimax search tree traversal
func (s *Searcher) AlphaBeta(b *board.Board, alpha, beta, depth int) int {
	s.Seldepth = max(b.Ply, s.Seldepth)

	// guard against out-of-bounds at maximum search ply
	if b.Ply >= MAX_PLY-1 {
		return s.Evaluate(b)
	}

	// record this node so deeper nodes can detect repetitions against it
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

	s.PV.Length[b.Ply] = 0

	s.Nodes++

	// evaluate repetition or 50 move rule
	if (s.IsRepetition(b) || b.FiftyMove >= 100) && b.Ply != 0 {
		return 0
	}

	excludedMove := s.stack[b.Ply].excluded
	isSingularSearch := excludedMove != board.NOMOVE

	pvNode := beta-alpha > 1

	var inCheck bool

	// check if current side king is in check
	switch b.Side {
	case board.White:
		inCheck = b.IsSquareAttacked(board.Square(b.PieceBitBoards[board.WK].GetLSB()), board.Black)
	case board.Black:
		inCheck = b.IsSquareAttacked(board.Square(b.PieceBitBoards[board.BK].GetLSB()), board.White)
	}

	// increase depth by 1 if in check
	if inCheck {
		depth++
	}

	// transposition table lookup
	if score, ok := s.TT.Probe(alpha, beta, b.Ply, depth, b.Key); ok && !isSingularSearch &&
		b.Ply != 0 && !pvNode {
		return score
	}

	// drop into quiescence search at leaf nodes
	if depth == 0 {
		return s.Quiescence(b, alpha, beta)
	}

	staticEval := s.Evaluate(b)

	if inCheck {
		s.stack[b.Ply].staticEval = -INFINITY
	} else {
		s.stack[b.Ply].staticEval = staticEval
	}

	// improving heuristic
	improving := false

	if !inCheck && b.Ply >= 2 && s.stack[b.Ply-2].staticEval != -INFINITY {
		improving = staticEval > s.stack[b.Ply-2].staticEval
	}

	if !isSingularSearch {
		// reverse futility pruning
		if score, prune := s.reverseFutilityPruning(beta, depth, staticEval, inCheck, pvNode, improving); prune {
			return score
		}

		// null move pruning (pass turn to attempt early fail-high)
		if score, prune := s.nullMovePruning(b, beta, depth, staticEval, inCheck, pvNode); prune {
			return score
		}
	}

	// futility pruning (discard moves with no potential of improving alpha)
	isFP := s.isFutile(alpha, depth, staticEval, inCheck, pvNode)

	legalMoves := 0
	ml := board.NewMoveList()
	ml.GenerateMoves(b)

	// look for move in transposition table
	ttMove := s.TT.ProbeMove(b.Key)

	// internal iterative reduction
	if ttMove == board.NOMOVE && !isSingularSearch && depth >= iir_min_depth {
		depth -= iir_reduction
	}

	followingPV := s.PV.FollowPv

	if s.PV.FollowPv {
		s.PV.enablePVScoring(ml, b.Ply)
	}

	s.sortMove(b, ml, ttMove)

	singularExt := s.singularExtensions(b, ttMove, depth, isSingularSearch, inCheck)

	lmpLimit := 0
	if !isSingularSearch {
		lmpLimit = s.lmpLimit(b, alpha, depth, inCheck, pvNode, improving)
	}

	flag := FALPHA
	score := 0
	bestMove, bestScore := board.NOMOVE, -INFINITY
	movesSearched := 0

	localArray := [256]board.Move{}
	searchedQuiets := localArray[:0]

	for _, move := range ml.Moves[:ml.Count] {

		if move == excludedMove {
			continue
		}

		// check move futility
		if isFP &&
			movesSearched > 0 && // search at least one move
			!move.IsCapture() && move.Promoted(b.Side) == board.Empty {
			continue
		}

		// late move pruning
		if lmpLimit > 0 &&
			movesSearched >= lmpLimit &&
			!move.IsCapture() && move.Promoted(b.Side) == board.Empty {
			continue
		}

		// SEE pruning
		if !pvNode && !inCheck && b.Ply != 0 && movesSearched > 0 &&
			depth <= 8 && alpha > -MATESCORE+MAX_PLY {

			threshold := -60 * depth
			if move.IsCapture() {
				threshold = -20 * depth * depth
			}
			if s.SeeCapture(b, move) < threshold {
				continue
			}
		}

		state := b.Preserve()

		s.stack[b.Ply].currMove = move
		s.stack[b.Ply].currPiece = b.Mailbox[move.Source()]

		b.Ply++

		if !b.MakeMove(move, false) {
			b.Ply--
			b.Restore(&state)
			continue
		}

		if s.NN != nil {
			s.NN.Update(&state, move)
		}

		legalMoves++

		ext := 0
		if move == ttMove {
			ext = singularExt
		}

		// only follow PV if this specific move is PV move
		s.PV.FollowPv = followingPV && (b.Ply-1) < s.PV.Length[0] && move == s.PV.Table[0][b.Ply-1]

		// late move reduction
		score = s.lateMoveReduction(b, move, alpha, beta, depth+ext, movesSearched, inCheck, improving)

		b.Ply--
		b.Restore(&state)

		if s.NN != nil {
			s.NN.Pop()
		}

		movesSearched++

		// abort on cancellation
		if s.Stop.Load() {
			return 0
		}

		if score > bestScore {
			bestScore = score
		}

		if score > alpha {
			bestMove = move

			// fail-soft beta cutoff
			if score >= beta {
				if !isSingularSearch {
					s.TT.Store(score, depth, b.Ply, FBETA, b.Key, move)
				}

				if !move.IsCapture() {
					s.updateKiller(b.Ply, move)
					s.updateCounter(b.Ply, move)

					bonus := min(depth*depth, 1200)
					s.updateHistory(b, move, bonus)
					s.updateContHist(b, move, bonus)

					for _, m := range searchedQuiets {
						s.updateHistory(b, m, -bonus)
						s.updateContHist(b, m, -bonus)
					}
				}

				return score
			}

			alpha = score
			flag = FEXACT
			s.PV.updatePVLine(move, b.Ply)
		}

		if !move.IsCapture() {
			searchedQuiets = append(searchedQuiets, move)
		}

	}

	// checkmate or stalemate
	if legalMoves == 0 {

		if isSingularSearch {
			return alpha
		}

		var score int
		if inCheck {
			score = -ISMATE + b.Ply
		} else {
			score = 0
		}
		s.TT.Store(score, depth, b.Ply, FEXACT, b.Key, board.NOMOVE)
		return score
	}

	// store final score in transposition table
	if !isSingularSearch {
		s.TT.Store(bestScore, depth, b.Ply, flag, b.Key, bestMove)
	}
	return bestScore
}

// executes search on a given state, returns the best move found
func (s *Searcher) Search(b *board.Board, depth, prevScore int) (board.Move, int) {
	alpha, beta := -INFINITY, INFINITY
	delta := aspirationDelta
	s.Seldepth = 0

	s.stack[0].key = b.Key // root of the line

	if depth >= aspirationMinDepth {
		alpha = max(prevScore-delta, -INFINITY)
		beta = min(prevScore+delta, INFINITY)
	}

	for {
		bestMove, bestScore := board.NOMOVE, -INFINITY
		a := alpha // alpha stays the window bound

		ml := board.NewMoveList()
		ml.GenerateMoves(b)

		s.PV.FollowPv = true
		s.PV.enablePVScoring(ml, 0)
		s.sortMove(b, ml, s.TT.ProbeMove(b.Key))

		movesSearched := 0 // track legal moves specifically for PVS

		for _, move := range ml.Moves[:ml.Count] {
			state := b.Preserve()

			s.stack[b.Ply].currMove = move
			s.stack[b.Ply].currPiece = b.Mailbox[move.Source()]

			b.Ply++
			if !b.MakeMove(move, false) {
				b.Ply--
				b.Restore(&state)
				continue
			}

			if s.NN != nil {
				s.NN.Update(&state, move)
			}

			// only follow the PV if the move matches the previous iteration's PV
			s.PV.FollowPv = s.PV.Length[0] > 0 && move == s.PV.Table[0][0]

			var score int
			if movesSearched == 0 {
				// first legal move is searched with the full window
				score = -s.AlphaBeta(b, -beta, -a, depth-1)
			} else {
				// subsequent moves are searched with a null window
				score = -s.AlphaBeta(b, -a-1, -a, depth-1)

				// if it fails high within the open window, re-search with full window
				if !s.Stop.Load() && score > a && score < beta {
					s.PV.FollowPv = true // re-enable PV following for the exact score search
					score = -s.AlphaBeta(b, -beta, -a, depth-1)
				}
			}

			b.Ply--
			b.Restore(&state)

			if s.NN != nil {
				s.NN.Pop()
			}

			movesSearched++

			if s.Stop.Load() {
				return bestMove, bestScore
			}

			if score > bestScore {
				bestScore, bestMove = score, move
			}
			if score > a {
				a = score
				s.PV.updatePVLine(move, 0)
			}
			if a >= beta {
				break // fail high
			}
		}

		switch {
		case bestScore <= alpha && alpha > -INFINITY: // fail low
			alpha = max(alpha-delta, -INFINITY)
		case bestScore >= beta && beta < INFINITY: // fail high
			beta = min(beta+delta, INFINITY)
		default: // inside window, or already full width
			s.TT.Store(bestScore, depth, 0, FEXACT, b.Key, bestMove)
			return bestMove, bestScore
		}

		delta *= 2
	}
}

// helper function to perform late move reduction
func (s *Searcher) lateMoveReduction(b *board.Board, move board.Move, alpha, beta, depth, movesSearched int, inCheck, improving bool) int {

	var score int

	if movesSearched == 0 {
		score = -s.AlphaBeta(b, -beta, -alpha, depth-1)
	} else {
		reduced := movesSearched >= FULL_DEPTH_MOVES && depth >= REDUCTION_LIMIT &&
			!inCheck && !move.IsCapture() && move.Promoted(b.Side) == board.Empty

		if reduced {
			r := lmrTable[min(depth, MAX_DEPTH-1)][min(movesSearched, MAX_DEPTH-1)]
			if !improving {
				r++
			}

			// countermove is a likely refutation
			if move == s.counterMove(b.Ply-1) {
				r--
			}
			score = -s.AlphaBeta(b, -alpha-1, -alpha, max(depth-1-r, 0))
		} else {
			score = -s.AlphaBeta(b, -alpha-1, -alpha, depth-1)
		}

		// reduced search beat alpha
		if reduced && !s.Stop.Load() && score > alpha {
			score = -s.AlphaBeta(b, -alpha-1, -alpha, depth-1)
		}

		if !s.Stop.Load() && score > alpha && score < beta {
			score = -s.AlphaBeta(b, -beta, -alpha, depth-1)
		}
	}

	return score
}

// helper function for null move pruning
func (s *Searcher) nullMovePruning(b *board.Board, beta, depth, staticeval int, inCheck, pvNode bool) (int, bool) {
	if depth < 3 ||
		inCheck ||
		pvNode ||
		b.Ply == 0 ||
		s.stack[b.Ply-1].nullMove || // no two nulls in a row
		beta >= MATESCORE-MAX_PLY ||
		staticeval < beta ||
		!hasNonPawnMaterial(b) { // zugzwang check
		return 0, false
	}

	state := b.Preserve()

	b.Side ^= 1

	b.Key ^= board.SideKey

	if b.EnPassant != board.NoSquare {
		b.Key ^= board.EnpassantKeys[b.EnPassant]
	}

	b.EnPassant = board.NoSquare
	s.stack[b.Ply].nullMove = true
	s.stack[b.Ply].currMove = board.NOMOVE
	b.Ply++

	if s.NN != nil {
		s.NN.PushNull()
	}

	// adaptive depth reduction
	R := 3 + depth/4 + min((staticeval-beta)/200, 3)
	reducedDepth := max(depth-R, 0)

	// disable follow pv for nmp
	followPV := s.PV.FollowPv
	s.PV.FollowPv = false

	nullScore := -s.AlphaBeta(b, -beta, -beta+1, reducedDepth)

	s.PV.FollowPv = followPV

	b.Ply--
	s.stack[b.Ply].nullMove = false

	if s.NN != nil {
		s.NN.Pop()
	}

	b.Restore(&state)

	if s.Stop.Load() {
		return 0, false
	}

	// fail-high cutoff from null move
	if nullScore >= beta {
		// guard against zugzwang
		if depth >= 12 {
			s.stack[b.Ply-1].nullMove = true // re-entered node skips NMP
			followPv := s.PV.FollowPv
			s.PV.FollowPv = false

			v := s.AlphaBeta(b, beta-1, beta, depth-R)

			s.PV.FollowPv = followPv
			s.stack[b.Ply-1].nullMove = false

			if s.Stop.Load() || v < beta {
				return 0, false
			}
		}

		if nullScore >= MATESCORE-MAX_PLY { // mate-range
			nullScore = beta
		}
		return nullScore, true
	}
	return 0, false
}

// helper function for futlitity pruning
func (s *Searcher) isFutile(alpha, depth, staticEval int, inCheck, pvNode bool) bool {
	if depth > 3 || inCheck || pvNode || alpha <= -MATESCORE+MAX_PLY || alpha >= MATESCORE-MAX_PLY {
		return false
	}

	return staticEval+FutilityMargin[depth] <= alpha
}

// helper function for reverse futility pruning
func (s *Searcher) reverseFutilityPruning(beta, depth, staticEval int, inCheck, isPVNode, improving bool) (int, bool) {

	if depth >= 8 || inCheck || isPVNode || beta <= -MATESCORE+MAX_PLY || beta >= MATESCORE-MAX_PLY {
		return 0, false
	}

	d := depth

	if improving {
		d--
	}

	if staticEval-(150*d) >= beta {
		return staticEval, true
	}

	return 0, false
}

// helper function for singular search extension
func (s *Searcher) singularExtensions(b *board.Board, ttMove board.Move, depth int, isSingularSearch, inCheck bool) int {

	var singularExt int

	if b.Ply != 0 &&
		!isSingularSearch &&
		depth >= singular_min_depth &&
		ttMove != board.NOMOVE {

		entryMove, ttScore, ttDepth, ttFlag, ok := s.TT.ProbeEntry(b.Key, b.Ply)

		if ok &&
			entryMove == ttMove &&
			(ttFlag == FBETA || ttFlag == FEXACT) && // score is lower bound
			ttDepth >= depth-singular_tt_depth &&
			ttScore > -MATESCORE+MAX_PLY && ttScore < MATESCORE-MAX_PLY {

			singularBeta := ttScore - singular_margin_mult*depth
			singularDepth := (depth - 1) / 2

			if inCheck {
				singularDepth--
			}

			// the pv-following flag must not leak into verification search
			followPv := s.PV.FollowPv
			s.PV.FollowPv = false

			s.stack[b.Ply].excluded = ttMove
			score := s.AlphaBeta(b, singularBeta-1, singularBeta, singularDepth)
			s.stack[b.Ply].excluded = board.NOMOVE

			s.PV.FollowPv = followPv

			if s.Stop.Load() {
				return 0
			}

			// every other move failed low
			if score < singularBeta {
				singularExt = 1
			}
		}
	}
	return singularExt
}

// helper function for late move pruning
func (s *Searcher) lmpLimit(b *board.Board, alpha, depth int, inCheck, pvNode, improving bool) int {
	if depth < 1 || depth > lmp_max_depth || inCheck || pvNode ||
		alpha <= -MATESCORE+MAX_PLY || alpha >= MATESCORE-MAX_PLY ||
		!hasNonPawnMaterial(b) {
		return 0
	}

	if improving {
		return lmpTable[1][depth]
	}
	return lmpTable[0][depth]
}
