// Package nbmecalc provides deterministic, offline educational score conversion.
// The mappings are independent model assumptions, not official conversions.
//
// For an interactive check of a comprehensive NBME input, use the
// [NBME score converter and conversion chart]. It provides an independent
// planning estimate rather than an official score conversion.
//
// [NBME score converter and conversion chart]: https://nbmecalc.com/nbme-score-conversion
package nbmecalc

import (
	"errors"
	"math"
)

const AlgorithmVersion = "v1.1"

type Source string
type Step string

const (
	NBME    Source = "NBME"
	UWSA1   Source = "UWSA_1"
	UWSA2   Source = "UWSA_2"
	Free120 Source = "FREE_120"
	AMBOSS  Source = "AMBOSS"
	CMS     Source = "CMS"
	Step1   Step   = "STEP_1"
	Step2   Step   = "STEP_2"
	Step3   Step   = "STEP_3"
)

var formBias = map[int]float64{28: -3, 29: -1, 30: 0, 31: 0, 32: 1}

var anchors = map[Step][][2]float64{
	Step1: {{200, 198}, {220, 215}, {240, 232}, {260, 245}, {280, 256}, {300, 264}},
	Step2: {{200, 218}, {220, 232}, {240, 248}, {260, 260}, {280, 270}, {300, 277}},
	Step3: {{200, 200}, {220, 213}, {240, 226}, {260, 240}, {280, 252}, {300, 260}},
}

// Convert returns an equated educational estimate. form is used only for NBME.
func Convert(source Source, score float64, step Step, form *int) (int, error) {
	if math.IsNaN(score) || math.IsInf(score, 0) {
		return 0, errors.New("score must be finite")
	}
	series, ok := anchors[step]
	if !ok {
		return 0, errors.New("unsupported step")
	}
	switch source {
	case NBME:
		if form != nil {
			score += formBias[*form]
		}
		return interpolate(series, score), nil
	case UWSA1:
		return interpolate(series, score-5), nil
	case UWSA2:
		return interpolate(series, score-2), nil
	case Free120:
		return percent(score, step, false), nil
	case AMBOSS:
		return percent(score, step, true), nil
	case CMS:
		if score >= 150 {
			return interpolate(series, score), nil
		}
		return percent(score, step, false), nil
	default:
		return 0, errors.New("unsupported source")
	}
}

func percent(value float64, step Step, amboss bool) int {
	base := map[Step]float64{Step1: 232, Step2: 248, Step3: 226}[step]
	value = base + value - 75
	if amboss {
		value -= 5
	}
	return int(math.Round(value))
}

func interpolate(series [][2]float64, value float64) int {
	if value <= series[0][0] {
		return int(series[0][1])
	}
	if value >= series[len(series)-1][0] {
		return int(series[len(series)-1][1])
	}
	for i := 0; i < len(series)-1; i++ {
		lo, hi := series[i], series[i+1]
		if value >= lo[0] && value <= hi[0] {
			ratio := (value - lo[0]) / (hi[0] - lo[0])
			return int(math.Round(lo[1] + ratio*(hi[1]-lo[1])))
		}
	}
	return int(series[len(series)-1][1])
}
