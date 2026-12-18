package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printReport(r Report) {
	fmt.Printf("pace %s/km | %.2f km/h | %s/mile | total %s\n",
		FormatClock(r.PaceSecPerKm), r.SpeedKmh, FormatClock(r.PaceSecPerMi), FormatClock(r.TotalSec))
	for _, s := range r.Splits {
		fmt.Printf("km %2d  pace %s  cumulative %s\n", s.Km, FormatClock(s.PaceSec), FormatClock(s.Cumulative))
	}
	fmt.Printf("predictions: 5K %s | 10K %s | half %s | marathon %s\n",
		FormatClock(r.Predictions["5k"]), FormatClock(r.Predictions["10k"]),
		FormatClock(r.Predictions["half"]), FormatClock(r.Predictions["marathon"]))
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1704 <demo|pace <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1704 1.0.0")
	case "demo":
		printReport(Analyze(DemoInput()))
	case "pace":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1704 pace <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(Analyze(in))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1704 <demo|pace <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
}
