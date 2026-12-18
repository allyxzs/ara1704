package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func reportJSON(r Report) map[string]any {
	values := []string{}
	labels := []string{}
	for _, s := range r.Splits {
		values = append(values, FormatClock(s.Cumulative))
		labels = append(labels, fmt.Sprintf("%d km", s.Km))
	}
	return map[string]any{
		"metrics": []map[string]string{
			{"k": "pace", "v": FormatClock(r.PaceSecPerKm)},
			{"k": "speed", "v": fmt.Sprintf("%.2f", r.SpeedKmh)},
			{"k": "pace_mile", "v": FormatClock(r.PaceSecPerMi)},
			{"k": "total", "v": FormatClock(r.TotalSec)},
		},
		"rows": []map[string]string{
			{"k": "5k", "v": FormatClock(r.Predictions["5k"])},
			{"k": "10k", "v": FormatClock(r.Predictions["10k"])},
			{"k": "half", "v": FormatClock(r.Predictions["half"])},
			{"k": "marathon", "v": FormatClock(r.Predictions["marathon"])},
			{"k": "first_half", "v": FormatClock(r.FirstHalfPace)},
			{"k": "second_half", "v": FormatClock(r.SecondHalf)},
		},
		"hero": map[string]any{"values": values, "labels": labels},
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara1704","porta":17040}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, reportJSON(Analyze(DemoInput())))
	})
	mux.HandleFunc("/api/pace", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		writeJSON(w, reportJSON(Analyze(in)))
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1704 Running Pace Calculator at http://127.0.0.1:17040")
	return http.ListenAndServe("127.0.0.1:17040", handler())
}
