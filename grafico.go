package main

// Carta náutica SVG gerada pelo próprio código: pergaminho, grade
// lat/lon, boias amarelas com temperatura e setas de corrente.
// Determinística byte a byte.

import (
	"fmt"
	"math"
	"strings"
)

func graficoSVG() string {
	r, _ := monitorar(paramsDemo())
	const L, A = 820.0, 460.0
	const mx, my, gw, gh = 64.0, 62.0, 692.0, 320.0
	// janela fictícia: lon -56..-18, lat -36..6
	px := func(lon float64) float64 { return mx + (lon+56)/38*gw }
	py := func(lat float64) float64 { return my + (6-lat)/42*gh }

	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%.0f\" height=\"%.0f\" "+
		"viewBox=\"0 0 %.0f %.0f\" font-family=\"Georgia,serif\">\n", L, A, L, A)
	fmt.Fprintf(&b, "<rect width=\"%.0f\" height=\"%.0f\" fill=\"#e9dfc4\"/>\n", L, A)
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"34\" font-size=\"21\" fill=\"#43301f\">"+
		"ARA 968 · Oceanos Inteligentes — carta do mar fictício</text>\n", mx)
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"52\" font-size=\"12\" fill=\"#6b5a3e\">"+
		"boias simuladas e rotuladas · seta = corrente · seed %d</text>\n", mx, r.Params.Seed)
	// costa de brinquedo à esquerda
	b.WriteString("<path d=\"M64 62 Q150 120 128 200 Q108 290 168 382 L64 382 Z\" " +
		"fill=\"#d8c69c\" stroke=\"#a98f5f\"/>\n")
	b.WriteString("<text x=\"84\" y=\"230\" font-size=\"13\" fill=\"#8a6b42\" " +
		"font-style=\"italic\">terra firme (fictícia)</text>\n")
	// grade lat/lon
	for lon := -50.0; lon <= -20; lon += 10 {
		fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.0f\" x2=\"%.1f\" y2=\"%.0f\" "+
			"stroke=\"#b9c4a8\" stroke-dasharray=\"4 4\"/>\n", px(lon), my, px(lon), my+gh)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.0f\" font-size=\"11\" text-anchor=\"middle\" "+
			"fill=\"#6b5a3e\">%.0f°</text>\n", px(lon), my+gh+16, lon)
	}
	for lat := -30.0; lat <= 0; lat += 10 {
		fmt.Fprintf(&b, "<line x1=\"%.0f\" y1=\"%.1f\" x2=\"%.0f\" y2=\"%.1f\" "+
			"stroke=\"#b9c4a8\" stroke-dasharray=\"4 4\"/>\n", mx, py(lat), mx+gw, py(lat))
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.1f\" font-size=\"11\" text-anchor=\"end\" "+
			"fill=\"#6b5a3e\">%.0f°</text>\n", mx-6, py(lat)+4, lat)
	}
	fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" fill=\"none\" "+
		"stroke=\"#8a6b42\" stroke-width=\"2\"/>\n", mx, my, gw, gh)
	// rosa dos ventos
	cx, cy := 706.0, 112.0
	for k := 0; k < 8; k++ {
		ang := float64(k) * math.Pi / 4
		raio := 34.0
		if k%2 == 1 {
			raio = 20
		}
		fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" "+
			"stroke=\"#8a6b42\" stroke-width=\"2\"/>\n",
			cx, cy, cx+raio*math.Sin(ang), cy-raio*math.Cos(ang))
	}
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.0f\" font-size=\"15\" text-anchor=\"middle\" "+
		"fill=\"#43301f\">N</text>\n", cx, cy-42)
	// boias e correntes
	for _, boia := range r.Boias {
		x, y := px(boia.Lon), py(boia.Lat)
		ang := boia.CorrenteDir * math.Pi / 180
		comp := 18 + boia.CorrenteMS*26
		x2, y2 := x+comp*math.Sin(ang), y-comp*math.Cos(ang)
		fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" "+
			"stroke=\"#2c5f7c\" stroke-width=\"2.5\"/>\n", x, y, x2, y2)
		fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"3\" fill=\"#2c5f7c\"/>\n", x2, y2)
		cor := "#e8b64c"
		if boia.Alerta != "" {
			cor = "#b3542e"
		}
		fmt.Fprintf(&b, "<polygon points=\"%.1f,%.1f %.1f,%.1f %.1f,%.1f\" fill=\"%s\" "+
			"stroke=\"#8a6b42\" stroke-width=\"1.6\"/>\n",
			x, y-13, x-9, y+8, x+9, y+8, cor)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" font-size=\"11.5\" text-anchor=\"middle\" "+
			"fill=\"#43301f\">%s %.1f°C</text>\n", x, y+24, boia.Nome, boia.TempC)
	}
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.0f\" font-size=\"12.5\" fill=\"#43301f\">"+
		"temperatura média %.1f °C · anomalia média %+.2f °C · pH médio %.2f · "+
		"boia vermelha = alerta simulado</text>\n",
		mx, A-14, r.TempMediaC, r.AnomaliaMediaC, r.PHMedio)
	b.WriteString("</svg>\n")
	return b.String()
}
