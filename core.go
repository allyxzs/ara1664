package main

import (
	"encoding/json"
	"fmt"
	"math"
)

const portaPadrao = 16640
const versao = "1.0.0"

var demoInput = Input{A: 50, B: 1.5, C: 0}

type Input struct {
	A float64 `json:"fraction_modern_percent"`
	B float64 `json:"uncertainty_percent"`
	C float64 `json:"reservoir_years"`
}

type Result struct {
	Agente  string             `json:"agente"`
	Input   Input              `json:"input"`
	Metrics [3]float64         `json:"metrics"`
	Score   float64            `json:"score"`
	Verdict string             `json:"verdict"`
}

func clamp(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 100 {
		return 100
	}
	return x
}

func verdict(score float64) string {
	if score >= 70 {
		return "high"
	}
	if score >= 40 {
		return "mid"
	}
	return "low"
}

// analyze is the testable core of ARA 1664 Archaeology Dating Lab.
func analyze(in Input) (Result, error) {
	a, b, c := in.A, in.B, in.C
	for _, v := range []float64{a, b, c} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Result{}, fmt.Errorf("inputs must be finite numbers")
		}
	}
	if b <= 0 {
		return Result{}, fmt.Errorf("uncertainty_percent must be positive")
	}
	metrics, score := compute(a, b, c)
	for i := range metrics {
		metrics[i] = math.Round(metrics[i]*10000) / 10000
	}
	score = math.Round(score*10000) / 10000
	return Result{Agente: "ara1664", Input: in, Metrics: metrics, Score: score, Verdict: verdict(score)}, nil
}

func compute(a, b, c float64) ([3]float64, float64) {
	age := -8033*math.Log(a/100) - c
	sigma := 8033 * b / 100
	return [3]float64{age, sigma, 1950 - age}, clamp(100 - b*5)
}

func demoResult() Result {
	r, _ := analyze(demoInput)
	return r
}

func resultJSON(r Result) string {
	data, _ := json.MarshalIndent(r, "", "  ")
	return string(data)
}

var metricLabels = [3]string{"Radiocarbon age (years BP)", "Approx. sigma (years)", "Approx. calendar year (1950 - BP)"}
