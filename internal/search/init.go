package search

import "math"

func initLMRTable() {
	for d := 1; d < 64; d++ {
		for m := 1; m < 64; m++ {
			lmrTable[d][m] = int(lmrBase + math.Log(float64(d))*math.Log(float64(m))/lmrDiv)
		}
	}
}

func initLMPTable() {
	for d := 1; d <= lmp_max_depth; d++ {
		n := 8 + d*d
		lmpTable[1][d] = n     // improving
		lmpTable[0][d] = n / 2 // not improving
	}
}

func init() {
	initLMRTable()
	initLMPTable()
}
