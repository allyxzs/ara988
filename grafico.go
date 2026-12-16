package main

import (
	"fmt"
	"strings"
)

var coresTipo = map[string]string{
	"cerâmica": "#b56545", "osso": "#e8dcc0", "pedra lascada": "#7d7466",
	"metal": "#5d6e7a", "vidro": "#5f8a7a", "carvão": "#33302c",
}

// GraficoSVG: grade da escavação — cor pelo tipo dominante, número de
// fragmentos na célula e hachura proporcional à incerteza (determinístico).
func GraficoSVG() (string, error) {
	r, err := Escavar(SitioDemo())
	if err != nil {
		return "", err
	}
	const cel = 72
	larg := 120 + r.Largura*cel
	alt := 170 + r.Altura*cel
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", larg, alt, larg, alt)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#efe3cb\"/>\n", larg, alt)
	b.WriteString("<text x=\"40\" y=\"46\" font-family=\"Georgia,serif\" font-size=\"25\" fill=\"#3a2c1c\">Escavação em grade — reconstrução simulada</text>\n")
	b.WriteString("<text x=\"40\" y=\"72\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#7a6440\">ARA 988 · Arqueologia Digital · sítio fictício · número = fragmentos · véu claro = incerteza</text>\n")
	for _, c := range r.Celulas {
		x, y := 60+c.X*cel, 100+c.Y*cel
		cor, ok := coresTipo[c.TipoDominante]
		if !ok {
			cor = "#cdb894"
		}
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" fill=\"%s\" stroke=\"#8a6f4d\" stroke-width=\"2\"/>\n", x, y, cel-4, cel-4, cor)
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" fill=\"#fff8e7\" opacity=\"%.2f\"/>\n", x, y, cel-4, cel-4, c.Incerteza*0.75)
		if c.Fragmentos > 0 {
			fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"%d\" r=\"15\" fill=\"#fff8e7\" stroke=\"#3a2c1c\" stroke-width=\"2\"/>\n", x+34, y+30)
			fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" text-anchor=\"middle\" font-size=\"16\" fill=\"#3a2c1c\">%d</text>\n", x+34, y+36, c.Fragmentos)
			fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" text-anchor=\"middle\" font-size=\"11\" fill=\"#3a2c1c\">%s</text>\n", x+34, y+60, c.TipoDominante)
		}
	}
	fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"13\" fill=\"#7a6440\">incerteza média %.3f · célula vazia é hipótese, não ausência comprovada</text>\n", alt-24, r.IncertezaMedia)
	b.WriteString("</svg>\n")
	return b.String(), nil
}
