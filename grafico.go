package main

// grafico.go — SVG determinístico do mapa radial da demonstração,
// desenhado pelo próprio código (mesmo layout da UI).

import (
	"fmt"
	"html"
	"strings"
)

var coresProfundidade = []string{"#f472b6", "#ec4899", "#a78bfa", "#818cf8", "#60a5fa", "#2dd4bf", "#facc15"}

func graficoSVG() string {
	mapa := mapaDemo()
	const largura, altura = 880, 640
	posicoes := LayoutRadial(mapa, largura/2, altura/2, 118)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n",
		largura, altura, largura, altura)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" rx=\"24\" fill=\"#0d0621\"/>\n", largura, altura)
	b.WriteString("<text x=\"48\" y=\"52\" font-family=\"DejaVu Sans, sans-serif\" font-size=\"24\" font-weight=\"bold\" fill=\"#f5efff\">ARA 132 · Mapa mental radial</text>\n")
	for _, p := range posicoes {
		if p.Pai >= 0 {
			pai := posicoes[p.Pai]
			fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"%s\" stroke-width=\"2.5\" opacity=\"0.65\"/>\n",
				pai.X, pai.Y, p.X, p.Y, coresProfundidade[p.Profundidade%len(coresProfundidade)])
		}
	}
	for _, p := range posicoes {
		raio := 34.0
		if p.Profundidade == 1 {
			raio = 27
		} else if p.Profundidade >= 2 {
			raio = 20
		}
		cor := coresProfundidade[p.Profundidade%len(coresProfundidade)]
		fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"%.0f\" fill=\"#1b0f3d\" stroke=\"%s\" stroke-width=\"3\"/>\n",
			p.X, p.Y, raio, cor)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" text-anchor=\"middle\" font-family=\"DejaVu Sans, sans-serif\" font-size=\"13\" fill=\"#f5efff\">%s</text>\n",
			p.X, p.Y+raio+18, html.EscapeString(p.Titulo))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
