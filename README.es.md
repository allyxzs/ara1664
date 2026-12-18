<p align="center"><img src="assets/demo.gif" alt="ARA 1664 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1664 logo" width="120"></p>

# ARA 1664 — Laboratorio de Datación Arqueológica

**Mitad del carbono, 5.568 años de historia.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1664/actions/workflows/ci.yml/badge.svg)

## Qué hace

Convierte fracción de carbono moderno en edad convencional de radiocarbono con la vida media de Libby, sigma aproximado y corrección de reservorio.

- **Edad de radiocarbono (años AP)**
- **Sigma aproximado (años)**
- **Año civil aproximado (1950 - AP)**
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 1664](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Solo biblioteca estándar, cero dependencias. (Go)

```bash
./bin/ara1664 demo
./bin/ara1664 analyze exemplo/input.json
./bin/ara1664 grafico assets/grafico.svg
./bin/ara1664 serve   # http://127.0.0.1:16640
make check
```

## Demo determinista (datos ficticios, 2026-12-18)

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

## Entrada de ejemplo

Mira [`exemplo/input.json`](exemplo/input.json) — datos ficticios y fijos, totalmente sin conexión.

| Field | Meaning | Demo value |
|---|---|---|
| `fraction_modern_percent` | Fracción de carbono moderno (%) | 50 |
| `uncertainty_percent` | Incertidumbre de medición (% relativa) | 1.5 |
| `reservoir_years` | Corrección de reservorio (años) | 0 |

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1664","porta":16640}` — verificación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/analyze` | analiza tu entrada JSON |

## Cómo funciona

Edad AP = -8033 x ln(fracción) - reservorio; sigma aprox. 8033 x incertidumbre relativa. Sin curva de calibración.

## Pruebas

```bash
make check
```

Fórmulas del núcleo, diccionarios trilingües de la página (mismas claves EN/PT/ES), los tres README y sus enlaces, gráfico determinista, endpoints health/demo/analyze.

## Privacidad

Funciona solo en `127.0.0.1`, no envía nada a ningún sitio, sin telemetría, sin cuentas. Tus números nunca salen de esta máquina.

## Límites honestos

> Aproximación educativa: la datación real exige medición de laboratorio y curvas de calibración (IntCal), no esta regla.

## Licencia

MIT — mira [LICENSE](LICENSE).
