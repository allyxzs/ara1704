package main

import (
	"math"
	"testing"
)

func TestDemoMath(t *testing.T) {
	r := Analyze(DemoInput())
	if r.PaceSecPerKm != 270 || FormatClock(r.PaceSecPerKm) != "4:30" {
		t.Fatalf("pace %v", r.PaceSecPerKm)
	}
	if math.Abs(r.SpeedKmh-13.3333) > 0.001 {
		t.Fatalf("speed %v", r.SpeedKmh)
	}
	if len(r.Splits) != 10 {
		t.Fatalf("splits %d", len(r.Splits))
	}
	if !(r.SecondHalf < r.FirstHalfPace) {
		t.Fatal("negative split should speed up")
	}
	if math.Abs(r.Predictions["10k"]-2700) > 0.01 {
		t.Fatalf("10k prediction %v", r.Predictions["10k"])
	}
	if !(r.Predictions["marathon"] > r.Predictions["half"] && r.Predictions["half"] > r.Predictions["10k"]) {
		t.Fatal("predictions must grow with distance")
	}
}

func TestClockAndRiegel(t *testing.T) {
	if FormatClock(3661) != "1:01:01" || FormatClock(59.6) != "1:00" {
		t.Fatal("clock format")
	}
	// Doubling distance with exponent 1.06 costs more than double time.
	if Predict(10, 2700, 20) <= 5400 {
		t.Fatal("riegel exponent")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
