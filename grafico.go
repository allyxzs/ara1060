package main

import (
	"fmt"
	"strings"
)

// graficoSVG renders speed vs target per corridor (demo), deterministically.
func graficoSVG(r MonitorResult) string {
	const w, rowH, top = 880, 64, 96
	h := top + rowH*len(r.Corridors) + 56
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" font-family=\"system-ui,sans-serif\">\n", w, h)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#070b12\"/>\n", w, h)
	b.WriteString("<text x=\"40\" y=\"48\" fill=\"#eef4f8\" font-size=\"26\" font-weight=\"700\">Corridor speed vs target (km/h)</text>\n")
	b.WriteString("<text x=\"40\" y=\"76\" fill=\"#9db0bd\" font-size=\"15\">ARA 1060 Urban Mobility Monitor · demo snapshot</text>\n")
	colors := map[string]string{"ok": "#c6f542", "warn": "#ffb020", "alert": "#ff5c5c"}
	for i, c := range r.Corridors {
		y := top + i*rowH
		bw := int(c.Ratio * 520)
		if bw > 520 {
			bw = 520
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" fill=\"#eef4f8\" font-size=\"16\">%s</text>\n", y+16, c.Name)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"520\" height=\"14\" rx=\"7\" fill=\"#ffffff\" opacity=\"0.09\"/>\n", y+26)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"%d\" height=\"14\" rx=\"7\" fill=\"%s\"/>\n", y+26, bw, colors[c.Status])
		fmt.Fprintf(&b, "<text x=\"580\" y=\"%d\" fill=\"%s\" font-size=\"16\" font-weight=\"700\">%.0f / %.0f km/h · %s</text>\n",
			y+38, colors[c.Status], c.SpeedKmh, c.TargetKmh, c.Status)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func demoGrafico() string {
	r, _ := monitor(demoInput())
	return graficoSVG(r)
}
