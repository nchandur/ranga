# Changelog

All notable changes to this project will be documented in this file.

## [v1.27] - *TBD*

## [v1.26] - 2026-12-30

### Added
* feat(search): make alphaBeta, quiescence and tt probe fail-soft [[#132](https://github.com/nchandur/ranga/pull/132)]
* feat(search): add continuation history [[#134](https://github.com/nchandur/ranga/pull/134)]

### Fixed
* fix(search): add SEE pruning to main search and handle promotions in SEE [[#133](https://github.com/nchandur/ranga/pull/133)]

## [v1.25] - 2026-12-11

### Added
* feat(evaluate): add finny tables for king-bucket refreshes [[#127](https://github.com/nchandur/ranga/pull/127)]
* feat(build): fetch the net at build time [[#128](https://github.com/nchandur/ranga/pull/128)]
* feat(search): add late move pruning [[#129](https://github.com/nchandur/ranga/pull/129)]

## [v1.24] - 2026-11-30

### Added
* refactor(evaluate): replace snapshot/restore with per-ply accumulator stack [[#122](https://github.com/nchandur/ranga/pull/122)]
* refactor(board): deduplicate move generation [[#123](https://github.com/nchandur/ranga/pull/123)]
* feat(search): add internal iterative reduction [[#124](https://github.com/nchandur/ranga/pull/124)]

## [v1.23] - 2026-11-24

### Added
* feat(search): replace flat LMR with log-based reduction table [[#117](https://github.com/nchandur/ranga/pull/117)]
* feat(uci): report seldepth, nps, hashfull and time in info lines [[#118](https://github.com/nchandur/ranga/pull/118)]
* feat(search): add zugzwang check and pv node check to null move pruning [[#119](https://github.com/nchandur/ranga/pull/119)]
* feat(evaluate): increased hidden layer size to $128$ [[#120](https://github.com/nchandur/ranga/pull/120)]

## [v1.22] - 2026-11-18

### Added
* feat(evaluate): increased input buckets to 4 [[#103](https://github.com/nchandur/ranga/pull/103)] 
* feat(uci): add `genfens` command to uci [[#105](https://github.com/nchandur/ranga/pull/105)]
* feat(search): add countermove heuristic [[#114](https://github.com/nchandur/ranga/pull/114)]

### Fixed
* fix(search): SEE prune also checks evasions [[#108](https://github.com/nchandur/ranga/pull/108)]
* fix(search): retain TT between moves [[#109](https://github.com/nchandur/ranga/pull/109)]
* fix(search): implement root PVS and prevent leakage [[#110](https://github.com/nchandur/ranga/pull/110)]
* fix(search): preserve TT moves on fail-low and restrict PV cutoffs [[#111](https://github.com/nchandur/ranga/pull/111)]
* fix(search): correctness bugs in TT probing, extensions, null move and move ordering [[#112](https://github.com/nchandur/ranga/pull/112)]

## [v1.21] - 2026-11-06

### Added
* feat(evaluate): add lazy accumulator updates [[#95](https://github.com/nchandur/ranga/pull/95)]
* feat(evaluate): add single input bucket [[#96](https://github.com/nchandur/ranga/pull/96)]
* feat(search): add improving heuristic to RFP and LMR [[#98](https://github.com/nchandur/ranga/pull/98)]

## [v1.20] - 2026-10-28

### Added
* feat(evaluate): increase hidden layer size to 64 [[#88](https://github.com/nchandur/ranga/pull/88)]
* feat(evaluate): implement fused accumulator updates [[#89](https://github.com/nchandur/ranga/pull/89)]
* feat(evaluate): add horizontal king-file mirroring to input features [[#90](https://github.com/nchandur/ranga/pull/90)]

## [v1.19] - 2026-10-24

### Added
* feat(evaluate): implement piece-count output buckets [[#86](https://github.com/nchandur/ranga/pull/86)]

## [v1.18] - 2026-10-18

### Added
* feat(evaluate): change activation to Lizard SCReLU [[#79](https://github.com/nchandur/ranga/pull/79)]
* refactor(board): enchance move packing [[#81](https://github.com/nchandur/ranga/pull/81)]
* refactor(search): enhance TT entry storage [[#82](https://github.com/nchandur/ranga/pull/82)]
* refactor(search): move repetition detection off Board into Searcher [[#83](https://github.com/nchandur/ranga/pull/83)]
* feat(search): add singular extension [[#84](https://github.com/nchandur/ranga/pull/84)]

## [v1.17] - 2026-10-10

### Added 
* feat(search): add static exchange evaluation to quiescence search [[#74](https://github.com/nchandur/ranga/pull/74)]

## [v1.16] - 2026-10-08

### Added
* feat(search): added aspiration windows to search [[#71](https://github.com/nchandur/ranga/pull/71)]

### Fixed
* fix(uci): prevent clear and resize during seach [[#69](https://github.com/nchandur/ranga/pull/69)]

## [v1.15] - 2026-10-05

### Added
* feat(search): add reverse futility pruning [[#66](https://github.com/nchandur/ranga/pull/66)]
* feat(search): option enabled to resize transposition table [[#65](https://github.com/nchandur/ranga/pull/65)]

## [v1.14] - 2026-10-04

### Added
* feat(uci): add `setoption` command [[#57](https://github.com/nchandur/ranga/pull/57)]
* feat(search): add futility pruning [[#56](https://github.com/nchandur/ranga/pull/56)]
* feat(uci): add `perft` command to `go` [[#51](https://github.com/nchandur/ranga/pull/51)]

## [v1.13] - 2026-09-29

### Added
* feat(evaluate): add single-layer dual perspective NNUE with 768 piece square input layer [[#48](https://github.com/nchandur/ranga/pull/48)]

### Fixed
* fix(perft): enhance perft testing [[#47](https://github.com/nchandur/ranga/pull/47)]
* fix(pgn): remove PGN parser [[#46](https://github.com/nchandur/ranga/pull/46)]

## [v1.12] - 2026-09-19

### Added
* feat(search): add delta pruning [[#44](https://github.com/nchandur/ranga/pull/44)]
* feat(pgn): add scripts to parse PGN files and generate FEN slices for NNUE training [[#40](https://github.com/nchandur/ranga/pull/40)]
* feat(pgn): filter out bad positions [[#41](https://github.com/nchandur/ranga/pull/41)]

### Fixed
* fix(pgn): handle absolute pins [[#41](https://github.com/nchandur/ranga/pull/41)]

## [v1.11] - 2026-09-03

### Added
* feat(uci): support `go nodes <n>` to limit search by node count [[#36](https://github.com/nchandur/ranga/pull/36)]
* feat(time-control): soft/hard limits for move allocation [[#37](https://github.com/nchandur/ranga/pull/37)]

## [v1.10] - 2026-09-02

### Added
* feat(evaluate): add tapered evaluation [[#34](https://github.com/nchandur/ranga/pull/34)]

## [v1.9] - 2026-09-02 

### Added
* feat(evaluate): add piece-square tables, mobility bonuses/penalties and king safety [[#32](https://github.com/nchandur/ranga/pull/32)]

## [v1.8] - 2026-09-02

### Added
* feat(search): add null move pruning [[#30](https://github.com/nchandur/ranga/pull/30)]

### Fixed
* fix(search): no LMR on first move [[#29](https://github.com/nchandur/ranga/pull/29)]
* fix(search): correct transposition table replacement scheme [[#29](https://github.com/nchandur/ranga/pull/29)]
* fix(search): store checkmate/stalemate scores in transposition table [[#29](https://github.com/nchandur/ranga/pull/29)]

## [v1.7] - 2026-09-01

### Added
* feat(search): add late move reduction (LMR) with PVS re-search [[#26](https://github.com/nchandur/ranga/pull/26)]

## [v1.6] - 2026-08-27 

### Added
* feat(search): add killer moves and history heuristics [[#20](https://github.com/nchandur/ranga/pull/20)]

### Fixed
* fix(search): add pv root node corruption [[#21](https://github.com/nchandur/ranga/pull/21)]
* fix(search): add history heuristic on strictly legal quiet moves [[#21](https://github.com/nchandur/ranga/pull/21)]
* fix(time-management): time crash vulnerability [[#21](https://github.com/nchandur/ranga/pull/21)]

## [v1.5] - 2026-08-25

### Added
* feat(search): transposition table for storing previously searched positions [[#17](https://github.com/nchandur/ranga/pull/17)]

### Fixed
* fix(search): enforce minimum 1MB transposition table size [[#18](https://github.com/nchandur/ranga/pull/18)]
* fix(search): root node now probes TT for move ordering instead of using no move [[#18](https://github.com/nchandur/ranga/pull/18)]
* fix(search): TT replacement scheme now protects same-key entries from shallower overwrites [[#18](https://github.com/nchandur/ranga/pull/18)]

## [v1.4] - 2026-08-25

### Added
* feat(search): repetition detection and 50-move rule [[#15](https://github.com/nchandur/ranga/pull/15)]

### Fixed
* fix(search): correct ply count tracking during search traversal [[#15](https://github.com/nchandur/ranga/pull/15)]

## [v1.3] - 2026-08-23

### Added
* feat(search): principal variation table [[#12](https://github.com/nchandur/ranga/pull/12)]

### Fixed
* fix(board): correct side-to-move in log [[#12](https://github.com/nchandur/ranga/pull/12)]

## [v1.2] - 2026-08-23

### Added
* feat(move-order): MVVLVA [[#10](https://github.com/nchandur/ranga/pull/10)]

## [v1.1] - 2026-08-23

### Added
* feat(search): quiescence search [[#8](https://github.com/nchandur/ranga/pull/8)]

### Fixed
* fix(uci): correctly parse version number in UCI handshake

## [v1.0] - 2026-08-20

### Added

* feat(time-control): basic time control [[#4](https://github.com/nchandur/ranga/pull/4)]
* feat(uci): basic uci commands [[#4](https://github.com/nchandur/ranga/pull/4)]
* feat(uci): search info reporting (depth, score, nodes) [[#4](https://github.com/nchandur/ranga/pull/4)]
* feat(search): iterative deepening [[#4](https://github.com/nchandur/ranga/pull/4)]
* feat(evaluate): static piece value evaluation [[#3](https://github.com/nchandur/ranga/pull/3)]
* feat(search): basic alpha-beta search [[#3](https://github.com/nchandur/ranga/pull/3)]
* feat(board): move generation [[#2](https://github.com/nchandur/ranga/pull/2)]
* feat(board): FEN parsing, utilities, and Zobrist hashing for position signatures [[#1](https://github.com/nchandur/ranga/pull/1)]
* feat(board): pre-computed attack tables, including 1D arrays for leapers and magic bitboards for sliders [[#1](https://github.com/nchandur/ranga/pull/1)]
* feat(board): hybrid board architecture combining parallel bitboards with a 64-square mailbox [[#1](https://github.com/nchandur/ranga/pull/1)]
