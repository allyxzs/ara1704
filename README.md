# ARA 1704 — Running Pace Calculator

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1704 logo">

> Every split on one ribbon, from first kilometre to finish line.

## What it does

Converts distance and time into pace and speed, builds kilometre-by-kilometre splits (even or negative-split), and predicts 5K, 10K, half-marathon and marathon times with the Riegel formula.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, deterministic)

```console
$ ./bin/ara1704 demo
pace 4:30/km | 13.33 km/h | 7:15/mile | total 45:00
km  1  pace 4:33  cumulative 4:33
km  2  pace 4:33  cumulative 9:05
km  3  pace 4:33  cumulative 13:38
km  4  pace 4:33  cumulative 18:11
km  5  pace 4:33  cumulative 22:44
km  6  pace 4:27  cumulative 27:11
km  7  pace 4:27  cumulative 31:38
km  8  pace 4:27  cumulative 36:05
km  9  pace 4:27  cumulative 40:33
km 10  pace 4:27  cumulative 45:00
predictions: 5K 21:35 | 10K 45:00 | half 1:39:17 | marathon 3:27:01
```

## Run it

```console
./bin/ara1704 serve        # http://127.0.0.1:17040
./bin/ara1704 pace exemplo/corrida.json
./bin/ara1704 grafico assets/grafico.svg
make check
```

Local only: the server binds to `127.0.0.1:17040`. No network calls, no telemetry, no dependencies — standard library only. The web UI is fully trilingual (EN/PT/ES selector, preference saved in your browser, English by default).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1704","porta":17040}` · `GET /api/demo` · `POST /api/pace` with the example JSON.

## Tests

`make check` runs the test suite (including trilingual UI/README coverage), regenerates the chart and diffs it byte-for-byte, and runs the demo plus the main command on the bundled example.

## Privacy

Everything runs on your machine. Your data never leaves `127.0.0.1`; the only stored preference is the UI language in localStorage.

## Honest limits

Deterministic demo data is fictional. Formulas are documented in the code and intentionally simple; treat outputs as planning estimates.

⚠️ Predictions are estimates from a single performance; weather, course and fitness change real results.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
