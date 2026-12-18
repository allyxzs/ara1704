# ARA 1704 — Running Pace Calculator

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1704 logo">

> Cada parcial en una sola cinta, del primer kilómetro a la meta.

## Qué hace

Convierte distancia y tiempo en ritmo y velocidad, arma parciales kilómetro a kilómetro (ritmo constante o progresivo) y predice tiempos de 5 km, 10 km, media y maratón con la fórmula de Riegel.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (sin conexión, determinista)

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

## Cómo ejecutarlo

```console
./bin/ara1704 serve        # http://127.0.0.1:17040
./bin/ara1704 pace exemplo/corrida.json
./bin/ara1704 grafico assets/grafico.svg
make check
```

Solo local: el servidor escucha en `127.0.0.1:17040`. Sin red externa, sin telemetría, sin dependencias — solo biblioteca estándar. La interfaz web es trilingüe completa (selector EN/PT/ES, preferencia guardada en el navegador, inglés por defecto).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1704","porta":17040}` · `GET /api/demo` · `POST /api/pace` con el JSON de ejemplo.

## Pruebas

`make check` ejecuta la suite de pruebas (incluida la cobertura trilingüe de UI/READMEs), regenera el gráfico y lo compara byte a byte, y corre la demo y el comando principal con el ejemplo incluido.

## Privacidad

Todo corre en tu máquina. Tus datos nunca salen de `127.0.0.1`; la única preferencia guardada es el idioma de la interfaz en localStorage.

## Límites honestos

Los datos de la demo son ficticios y deterministas. Las fórmulas están documentadas en el código y son intencionalmente simples; trata las salidas como estimaciones de planificación.

⚠️ Las predicciones son estimaciones desde una sola actuación; clima, recorrido y condición cambian el resultado real.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
