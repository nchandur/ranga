package search

const (
	MAX_DEPTH        int = 64      // defines maximum search depth in plies
	MAX_PLY          int = 256     // defines the maximum distance from the root node
	MAX_HISTORY      int = 1 << 14 // cap for history bonus
	ISMATE           int = 1000000 // base score used to identify mate condition
	MATESCORE        int = 900000  // threshold above which scores represent guaranteed checkmate sequences within x plies
	INFINITY         int = 1200000 // upper numeric boundary
	FULL_DEPTH_MOVES int = 4       // number of moves evaluated at full depth before LMR
	REDUCTION_LIMIT  int = 3       // minimum remaining search depth required to trigger LMR
	BIG_DELTA        int = 200
	DEFAULT_TT_SIZE  int = 16
)

const (
	aspirationMinDepth = 5
	aspirationDelta    = 20
	aspirationMaxDelta = 800 // beyond this, window fully open on that side
)

const (
	lmrBase float64 = 0.75
	lmrDiv  float64 = 3.00
)

const (
	lmp_max_depth int = 5
)

const (
	iir_min_depth int = 7 // minimum depth to apply IIR
	iir_reduction int = 1 // plies to reduce by
)

const (
	singular_min_depth   int = 8
	singular_tt_depth    int = 3 // tt entry must be within this many plies of current depth
	singular_margin_mult int = 2
)

var lmrTable [MAX_DEPTH][MAX_DEPTH]int
var lmpTable [2][lmp_max_depth + 1]int

// assigns higher priorities to captures where lower-value piece captures higher-value piece,
var MVVLVA = [12][12]int{
	{105, 205, 305, 405, 505, 605, 105, 205, 305, 405, 505, 605},
	{104, 204, 304, 404, 504, 604, 104, 204, 304, 404, 504, 604},
	{103, 203, 303, 403, 503, 603, 103, 203, 303, 403, 503, 603},
	{102, 202, 302, 402, 502, 602, 102, 202, 302, 402, 502, 602},
	{101, 201, 301, 401, 501, 601, 101, 201, 301, 401, 501, 601},
	{100, 200, 300, 400, 500, 600, 100, 200, 300, 400, 500, 600},

	{105, 205, 305, 405, 505, 605, 105, 205, 305, 405, 505, 605},
	{104, 204, 304, 404, 504, 604, 104, 204, 304, 404, 504, 604},
	{103, 203, 303, 403, 503, 603, 103, 203, 303, 403, 503, 603},
	{102, 202, 302, 402, 502, 602, 102, 202, 302, 402, 502, 602},
	{101, 201, 301, 401, 501, 601, 101, 201, 301, 401, 501, 601},
	{100, 200, 300, 400, 500, 600, 100, 200, 300, 400, 500, 600},
}

// futility margin
var FutilityMargin [4]int = [4]int{0, 100, 300, 500}

// continuation history
const maxContHist int = 16384
