package main

import "fmt"

// Deterministic ribbon chart of the demo splits.
func GraficoSVG() string {
	r := Analyze(DemoInput())
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420"><rect width="760" height="420" rx="24" fill="#0b0f17"/><text x="36" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="#ebf0f8">ARA 1704 — Split ribbon (10 km in 45:00)</text>`
	s += fmt.Sprintf(`<text x="36" y="92" font-family="sans-serif" font-size="16" fill="#94a3b8">Pace %s/km · %.2f km/h · marathon prediction %s</text>`,
		FormatClock(r.PaceSecPerKm), r.SpeedKmh, FormatClock(r.Predictions["marathon"]))
	pts := ""
	for i := range r.Splits {
		y := 190
		if i%2 == 1 {
			y = 260
		}
		pts += fmt.Sprintf("%d,%d ", 70+i*68, y)
	}
	s += fmt.Sprintf(`<polyline fill="none" stroke="#a78bfa" stroke-width="26" stroke-linecap="round" stroke-linejoin="round" points="%s"/>`, pts)
	for i, sp := range r.Splits {
		y := 190
		if i%2 == 1 {
			y = 260
		}
		s += fmt.Sprintf(`<circle cx="%d" cy="%d" r="13" fill="#ffffff"/><text x="%d" y="%d" font-family="sans-serif" font-size="15" font-weight="700" fill="#ebf0f8" text-anchor="middle">%s</text><text x="%d" y="%d" font-family="sans-serif" font-size="14" fill="#94a3b8" text-anchor="middle">%d km</text>`,
			70+i*68, y, 70+i*68, y-30, FormatClock(sp.Cumulative), 70+i*68, y+44, sp.Km)
	}
	s += "</svg>\n"
	return s
}
