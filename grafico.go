package main

// grafico.go — deterministic SVG bar chart from analysis chart data.
import (
	"fmt"
	"strings"
)

func GraficoSVG(bars []ChartBar, title string) string {
	const W, rowH = 720, 44
	H := 70 + len(bars)*rowH
	peak := 1.0
	for _, b := range bars {
		if b.Value > peak {
			peak = b.Value
		}
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d">`, W, H)
	fmt.Fprintf(&sb, `<rect width="%d" height="%d" rx="18" fill="#0d1322"/>`, W, H)
	fmt.Fprintf(&sb, `<text x="24" y="34" fill="#eef3ff" font-size="19" font-weight="bold">%s</text>`, title)
	for i, b := range bars {
		y := 56 + i*rowH
		w := int(380 * b.Value / peak)
		fmt.Fprintf(&sb, `<text x="24" y="%d" fill="#c7d3ea" font-size="15">%s</text>`, y+16, b.Label)
		fmt.Fprintf(&sb, `<rect x="250" y="%d" width="380" height="20" rx="10" fill="#26324d"/>`, y)
		fmt.Fprintf(&sb, `<rect x="250" y="%d" width="%d" height="20" rx="10" fill="#f9a8d4"/>`, y, w)
		fmt.Fprintf(&sb, `<text x="642" y="%d" fill="#eef3ff" font-size="15" font-weight="bold">%g</text>`, y+16, b.Value)
	}
	sb.WriteString("</svg>\n")
	return sb.String()
}
