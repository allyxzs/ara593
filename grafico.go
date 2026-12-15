package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, de forma determinística, maior lance × teto definido
// por lote da demo. Gerado pelo próprio código (comando `grafico`).
func GraficoSVG() string {
	resumo, _ := Analisar(CatalogoDemo())
	const largura, altura = 720, 380
	maximo := 1.0
	for _, p := range resumo.Pecas {
		if p.MaiorLance > maximo {
			maximo = p.MaiorLance
		}
		if p.Teto > maximo {
			maximo = p.Teto
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="720" height="380" fill="#2b1a10"/>` + "\n")
	b.WriteString(`<text x="36" y="44" font-family="Georgia,serif" font-size="24" fill="#f3e2c2">Maior lance × teto definido (demo)</text>` + "\n")
	b.WriteString(`<rect x="36" y="58" width="18" height="12" fill="#c9973f"/><text x="60" y="69" font-family="Georgia,serif" font-size="14" fill="#f3e2c2">maior lance</text>` + "\n")
	b.WriteString(`<rect x="176" y="58" width="18" height="12" fill="#7a4a21"/><text x="200" y="69" font-family="Georgia,serif" font-size="14" fill="#f3e2c2">teto definido</text>` + "\n")
	esc := func(s string) string {
		r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
		return r.Replace(s)
	}
	y := 96
	for _, p := range resumo.Pecas {
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="Georgia,serif" font-size="16" fill="#f3e2c2">Lote %d · %s</text>`+"\n", y, p.ID, esc(p.Nome))
		larguraLance := int(p.MaiorLance / maximo * 560)
		larguraTeto := int(p.Teto / maximo * 560)
		cor := "#c9973f"
		if p.AcimaDoTeto {
			cor = "#b3402a"
		}
		fmt.Fprintf(&b, `<rect x="36" y="%d" width="%d" height="16" fill="%s"/><text x="%d" y="%d" font-family="Georgia,serif" font-size="13" fill="#f3e2c2">%s</text>`+"\n",
			y+8, larguraLance, cor, 44+larguraLance, y+21, esc(Reais(p.MaiorLance)))
		fmt.Fprintf(&b, `<rect x="36" y="%d" width="%d" height="16" fill="#7a4a21"/><text x="%d" y="%d" font-family="Georgia,serif" font-size="13" fill="#f3e2c2">%s</text>`+"\n",
			y+28, larguraTeto, 44+larguraTeto, y+41, esc(Reais(p.Teto)))
		y += 84
	}
	b.WriteString(`<text x="36" y="360" font-family="Georgia,serif" font-size="12" fill="#cdb894">Não avalia autenticidade nem valor — só organiza registros do usuário.</text>` + "\n</svg>\n")
	return b.String()
}
