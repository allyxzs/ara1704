# ARA 1704 — Running Pace Calculator

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1704 logo">

> Cada parcial numa fita só, do primeiro quilômetro à linha de chegada.

## O que faz

Converte distância e tempo em ritmo e velocidade, monta parciais quilômetro a quilômetro (ritmo constante ou progressivo) e prevê tempos de 5 km, 10 km, meia e maratona pela fórmula de Riegel.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, determinística)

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

## Como rodar

```console
./bin/ara1704 serve        # http://127.0.0.1:17040
./bin/ara1704 pace exemplo/corrida.json
./bin/ara1704 grafico assets/grafico.svg
make check
```

Só local: o servidor escuta em `127.0.0.1:17040`. Sem rede externa, sem telemetria, sem dependências — só biblioteca padrão. A interface web é trilíngue completa (seletor EN/PT/ES, preferência salva no navegador, inglês por padrão).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1704","porta":17040}` · `GET /api/demo` · `POST /api/pace` com o JSON de exemplo.

## Testes

`make check` roda a suíte de testes (incluindo cobertura trilíngue de UI/READMEs), regenera o gráfico e confere byte a byte, e executa a demo e o comando principal no exemplo incluído.

## Privacidade

Tudo roda na sua máquina. Seus dados nunca saem de `127.0.0.1`; a única preferência guardada é o idioma da interface no localStorage.

## Limites honestos

Os dados da demo são fictícios e determinísticos. As fórmulas estão documentadas no código e são intencionalmente simples; trate as saídas como estimativas de planejamento.

⚠️ As previsões são estimativas a partir de uma única performance; clima, percurso e condicionamento mudam o resultado real.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
