package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoKnownValues(t *testing.T) {
	r := demoResult()
	want := [3]float64{5568.0513, 120.4950, -3618.0513}
	for i := range want {
		if math.Abs(r.Metrics[i]-want[i]) > 0.01 {
			t.Fatalf("metric %d = %v, want %v", i, r.Metrics[i], want[i])
		}
	}
	if math.Abs(r.Score-92.5000) > 0.01 {
		t.Fatalf("score = %v", r.Score)
	}
}

func TestVerdictBands(t *testing.T) {
	if verdict(90) != "high" || verdict(50) != "mid" || verdict(10) != "low" {
		t.Fatal("verdict bands wrong")
	}
}

func TestInvalidInput(t *testing.T) {
	if _, err := analyze(Input{A: 1, B: 0, C: 1}); err == nil {
		t.Fatal("expected error for non-positive uncertainty_percent")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "<svg") {
		t.Fatal("chart not deterministic")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, s := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
	for _, key := range []string{"title", "run", "disclaimer", "privacy", "m0", "in2"} {
		if strings.Count(paginaHTML, `"`+key+`":`) != 3 {
			t.Fatalf("i18n key %s not in all 3 dictionaries", key)
		}
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
