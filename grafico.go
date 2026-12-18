package main

import (
	"fmt"
	"math"
	"strings"
)

// graficoSVG renders a deterministic bar chart from the demo result.
func graficoSVG() string {
	r := demoResult()
	vals := []float64{r.Metrics[0], r.Metrics[1], r.Metrics[2], r.Score}
	labels := []string{metricLabels[0], metricLabels[1], metricLabels[2], "Score"}
	max := 1.0
	for _, v := range vals {
		if math.Abs(v) > max {
			max = math.Abs(v)
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420" role="img">` + "\n")
	b.WriteString(`<rect width="760" height="420" rx="24" fill="#0b1120"/>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="52" font-family="sans-serif" font-size="28" font-weight="700" fill="#f1f5f9">ARA 1664 — Archaeology Dating Lab</text>`+"\n")
	for i, v := range vals {
		y := 96 + i*76
		w := math.Abs(v) / max * 430
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="sans-serif" font-size="17" fill="#cbd5e1">%s</text>`+"\n", y+22, labels[i])
		fmt.Fprintf(&b, `<rect x="36" y="%d" width="%.2f" height="26" rx="13" fill="#818cf8"/>`+"\n", y+30, w)
		fmt.Fprintf(&b, `<text x="%.2f" y="%d" font-family="sans-serif" font-size="17" font-weight="700" fill="#f1f5f9">%.2f</text>`+"\n", 48+w, y+49, v)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
