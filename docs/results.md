# Results

## Contents
- [Ratings](#ratings)
- [SPRT](#sequential-probability-ratio-test)
- [Progression Test](#progression-test)

## Ratings

### COPE
- [ranga-1.20](https://cope-chess.live/engines/ranga/versions/1-20)
- [ranga-1.22](https://cope-chess.live/engines/ranga/versions/1-22)

## Sequential Probability Ratio Test

### STC: 8+0.08

**RC Engine:** ranga-1.25 | **Base Engine:** ranga-1.24

**Rounds:** 10000 (games=2) | **Book:** `UHO_Lichess_4852_v1.epd`

**SPRT:** elo0=0, elo1=10, $\alpha$=0.05, $\beta$=0.05


| Metric        | Value                                |
| :------------ | -----------------------------------: |
| Result        | **H1 accepted** (pass)               |
| Elo           | 122.33 +/- 32.33                     |
| nElo          | 170.14 +/- 41.29                     |
| LOS           | 100.0%                               |
| Games         | 272 (W: 140, L: 48, D: 84)           |
| Score         | 182 / 272 (66.91%)                   |
| Draw ratio    | 36.03%                               |
| LLR           | 2.96 (100.7%) — bounds (-2.94, 2.94) |
| Ptnml(0-2)    | [2, 11, 49, 41, 33]                  |

Total Time: 00:14:18 (h:m:s)


### LTC: 40+0.04

**RC Engine:** ranga-1.25 | **Base Engine:** ranga-1.24

**Rounds:** 10000 (games=2) | **Book:** `UHO_Lichess_4852_v1.epd`

**SPRT:** elo0=0, elo1=10, $\alpha$=0.05, $\beta$=0.05


| Metric        | Value                                |
| :------------ | -----------------------------------: |
| Result        | **H1 accepted** (pass)               |
| Elo           | 112.67 +/- 30.56                     |
| nElo          | 160.18 +/- 40.41                     |
| LOS           | 100.0%                               |
| Games         | 284 (W: 133, L: 44, D: 107)          |
| Score         | 186.5 / 284 (65.67%)                 |
| Draw ratio    | 27.46%                               | 
| LLR           | 2.95 (100.2%) — bounds (-2.94, 2.94) |
| Ptnml(0-2)    | [2, 17, 39, 58, 26]                  |

Total time: 00:22:23 (h:m:s)

## Progression Test vs *ranga-1.22*
**Rounds:** 500 (games=2) | **Book:** `UHO_Lichess_4852_v1.epd`

**TC:** 60+0.6 | **Threads:** 1 | **Hash:** 16 MB

| Version   | Elo               | nElo              | Wins | Losses | Draws | Score  |
|-----------|-------------------|-------------------|------|--------|-------|--------|
| *v1.26*   | 302.70 +/- 21.31  | 487.42 +/- 21.53  | 751  |  49    |  200  |  851.0 |
| v1.25     | 208.93 +/- 19.28  | 294.40 +/- 21.53  | 631  |  93    |  276  |  769.0 |
| v1.24     | 177.22 +/- 17.24  | 262.09 +/- 21.53  | 586  |  116   |  298  |  735.0 |
| v1.23     | 87.26 +/- 16.30   | 120.28 +/- 21.53  | 449  |  203   |  348  |  623.0 |
