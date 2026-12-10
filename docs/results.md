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
| Elo           | 37.57 +/- 18.64                      |
| nElo          | 46.61 +/- 22.93                      |
| LOS           | 100.0%                               |
| Games         | 882 (W: 340, L: 245, D: 297)         |
| Score         | 488.5 / 882 (55.39%)                 |
| Draw ratio    | 31.75%                               |
| LLR           | 2.96 (100.7%) — bounds (-2.94, 2.94) |
| Ptnml(0-2)    | [36, 79, 140, 126, 60]               |

Total Time: 00:21:47 (h:m:s)


### LTC: 40+0.04

**RC Engine:** ranga-1.25 | **Base Engine:** ranga-1.24

**Rounds:** 10000 (games=2) | **Book:** `UHO_Lichess_4852_v1.epd`

**SPRT:** elo0=0, elo1=10, $\alpha$=0.05, $\beta$=0.05


| Metric        | Value                                |
| :------------ | -----------------------------------: |
| Result        | **H1 accepted** (pass)               |
| Elo           | 113.17 +/- 28.71                     |
| nElo          | 170.68 +/- 40.27                     |
| LOS           | 100.0%                               |
| Games         | 286 (W: 134, L: 44, D: 108)          |
| Score         | 188 / 286 (65.73%)                   |
| Draw ratio    | 30.77%                               | 
| LLR           | 2.94 (100.0%) — bounds (-2.94, 2.94) |
| Ptnml(0-2)    | [3, 11, 44, 63, 22]                  |

Total time: 00:49:10 (h:m:s)

## Progression Test vs *ranga-1.22*
**Rounds:** 500 (games=2) | **Book:** `UHO_Lichess_4852_v1.epd`

**TC:** 60+0.6 | **Threads:** 1 | **Hash:** 16 MB

| Version   | Elo               | nElo              | Wins | Losses | Draws | Score  |
|-----------|-------------------|-------------------|------|--------|-------|--------|
| *v1.24*   | 177.22 +/- 17.24  | 262.09 +/- 21.53  | 586  |  116   |  298  |  735.0 |
| v1.23     | 87.26 +/- 16.30   | 120.28 +/- 21.53  | 449  |  203   |  348  |  623.0 |
