package main

import (
	"fmt"
	"math"
)

// Pace core: pace/speed conversion, kilometre splits (even or negative
// split) and Riegel race-time predictions. All local, stdlib only.

type Input struct {
	DistanceKm float64 `json:"distance_km"`
	TimeSec    float64 `json:"time_sec"`
	TimeMin    float64 `json:"time_min"`
	SplitBias  float64 `json:"split_bias"` // % faster second half
}

type Split struct {
	Km         int     `json:"km"`
	PaceSec    float64 `json:"pace_sec"`
	Cumulative float64 `json:"cumulative_sec"`
}

type Report struct {
	PaceSecPerKm  float64
	SpeedKmh      float64
	PaceSecPerMi  float64
	TotalSec      float64
	FirstHalfPace float64
	SecondHalf    float64
	Splits        []Split
	Predictions   map[string]float64
}

func FormatClock(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	t := int(math.Round(sec))
	if t >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", t/3600, (t%3600)/60, t%60)
	}
	return fmt.Sprintf("%d:%02d", t/60, t%60)
}

// Riegel: T2 = T1 * (D2/D1)^1.06
func Predict(distanceKm, timeSec, targetKm float64) float64 {
	return timeSec * math.Pow(targetKm/distanceKm, 1.06)
}

func Analyze(in Input) Report {
	total := in.TimeSec
	if total <= 0 {
		total = in.TimeMin * 60
	}
	if in.DistanceKm <= 0 {
		in.DistanceKm = 10
	}
	if total <= 0 {
		total = 2700
	}
	pace := total / in.DistanceKm
	bias := in.SplitBias / 100
	// Solve first/second half paces so the average stays `pace`.
	first := pace * (1 + bias/2)
	second := pace * (1 - bias/2)
	whole := int(math.Floor(in.DistanceKm))
	splits := make([]Split, 0, whole)
	cum := 0.0
	for km := 1; km <= whole; km++ {
		p := first
		if float64(km) > in.DistanceKm/2 {
			p = second
		}
		cum += p
		splits = append(splits, Split{Km: km, PaceSec: p, Cumulative: cum})
	}
	return Report{
		PaceSecPerKm: pace, SpeedKmh: in.DistanceKm / (total / 3600),
		PaceSecPerMi: pace * 1.609344, TotalSec: total,
		FirstHalfPace: first, SecondHalf: second, Splits: splits,
		Predictions: map[string]float64{
			"5k": Predict(in.DistanceKm, total, 5), "10k": Predict(in.DistanceKm, total, 10),
			"half": Predict(in.DistanceKm, total, 21.0975), "marathon": Predict(in.DistanceKm, total, 42.195),
		},
	}
}

func DemoInput() Input { return Input{DistanceKm: 10, TimeSec: 2700, SplitBias: 2} }
