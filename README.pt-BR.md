<p align="center"><img src="assets/demo.gif" alt="ARA 1664 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1664 logo" width="120"></p>

# ARA 1664 — Laboratório de Datação Arqueológica

**Metade do carbono, 5.568 anos de história.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1664/actions/workflows/ci.yml/badge.svg)

## O que faz

Converte fração de carbono moderno em idade convencional de radiocarbono com a vida média de Libby, sigma aproximado e correção de reservatório.

- **Idade radiocarbono (anos AP)**
- **Sigma aproximado (anos)**
- **Ano civil aproximado (1950 - AP)**
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 1664](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Só biblioteca padrão, zero dependências. (Go)

```bash
./bin/ara1664 demo
./bin/ara1664 analyze exemplo/input.json
./bin/ara1664 grafico assets/grafico.svg
./bin/ara1664 serve   # http://127.0.0.1:16640
make check
```

## Demo determinística (dados fictícios, 2026-12-18)

```json
{
  "agente": "ara1664",
  "input": {
    "fraction_modern_percent": 50,
    "uncertainty_percent": 1.5,
    "reservoir_years": 0
  },
  "metrics": [
    5568.0513,
    120.495,
    -3618.0513
  ],
  "score": 92.5,
  "verdict": "high"
}
```

## Entrada de exemplo

Veja [`exemplo/input.json`](exemplo/input.json) — dados fictícios e fixos, totalmente offline.

| Field | Meaning | Demo value |
|---|---|---|
| `fraction_modern_percent` | Fração de carbono moderno (%) | 50 |
| `uncertainty_percent` | Incerteza de medição (% relativa) | 1.5 |
| `reservoir_years` | Correção de reservatório (anos) | 0 |

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1664","porta":16640}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/analyze` | analisa sua entrada JSON |

## Como funciona

Idade AP = -8033 x ln(fração) - reservatório; sigma aprox. 8033 x incerteza relativa. Sem curva de calibração.

## Testes

```bash
make check
```

Fórmulas do núcleo, dicionários trilíngues da página (mesmas chaves EN/PT/ES), os três READMEs e seus links, gráfico determinístico, endpoints health/demo/analyze.

## Privacidade

Roda só em `127.0.0.1`, não envia nada para lugar nenhum, sem telemetria, sem contas. Seus números nunca saem desta máquina.

## Limites honestos

> Aproximação educativa: datação real exige medição laboratorial e curvas de calibração (IntCal), não esta régua.

## Licença

MIT — veja [LICENSE](LICENSE).
