package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha o "painel" de uso de cada item: barra de uso do
// intervalo com zona vermelha além de 100%. Determinístico byte a byte.
func GraficoSVG(r Relatorio) string {
	const largura, margem, alturaLinha = 880, 230, 46
	altura := 120 + len(r.Itens)*alturaLinha + 30
	area := largura - margem - 90
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#0b0d12"/>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="48" font-family="sans-serif" font-size="26" font-weight="bold" fill="#f5f6f8">Carro sem Mistério · uso do intervalo</text>`+"\n")
	fmt.Fprintf(&b, `<text x="36" y="76" font-family="sans-serif" font-size="15" fill="#9aa3b2">%s · %d km · saúde %d/100</text>`+"\n",
		html.EscapeString(r.Veiculo), r.KmAtual, r.Saude)
	cor := map[string]string{"vencido": "#ff2d3f", "proximo": "#ffb02e", "ok": "#37e08b"}
	for i, it := range r.Itens {
		y := 110 + i*alturaLinha
		uso := it.UsoPct
		if uso > 130 {
			uso = 130
		}
		w := int(uso / 130 * float64(area))
		marca100 := margem + int(100.0/130*float64(area))
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="sans-serif" font-size="15" fill="#e8ebf0">%s</text>`+"\n", y+17, html.EscapeString(it.Nome))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="18" rx="9" fill="#1b1f29"/>`+"\n", margem, y, area)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="18" rx="9" fill="%s"/>`+"\n", margem, y, w, cor[it.Status])
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#f5f6f8" stroke-width="2"/>`+"\n", marca100, y-3, marca100, y+21)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="sans-serif" font-size="15" font-weight="bold" fill="%s">%.0f%%</text>`+"\n",
			margem+area+12, y+15, cor[it.Status], it.UsoPct)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
