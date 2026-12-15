package main

import "fmt"

// CatalogoDemo: dados fictícios fixos, offline e determinísticos.
func CatalogoDemo() Catalogo {
	return Catalogo{
		Pecas: []Peca{
			{ID: 1, Nome: "Relógio de bolso de prata", Categoria: "Relojoaria",
				Descricao: "Caixa com monograma gravado (registro do usuário).",
				Procedencia: []EventoProcedencia{
					{Ano: 1924, Dono: "Família Almeida (fictícia)", Evento: "compra registrada em inventário"},
					{Ano: 1968, Dono: "Coleção B. Prado (fictícia)", Evento: "herança registrada"},
					{Ano: 2011, Dono: "Antiquário Central (fictício)", Evento: "consignação para leilão"},
				},
				LanceInicial: 800, Teto: 1500, Incremento: 100, ComissaoPct: 10},
			{ID: 2, Nome: "Vaso de cerâmica azul", Categoria: "Cerâmica",
				Procedencia: []EventoProcedencia{
					{Ano: 1955, Dono: "Ateliê Serra (fictício)", Evento: "peça de ateliê registrada"},
					{Ano: 1999, Dono: "M. Duarte (fictícia)", Evento: "compra em feira registrada"},
				},
				LanceInicial: 300, Teto: 600, Incremento: 50, ComissaoPct: 10},
			{ID: 3, Nome: "Mapa antigo emoldurado", Categoria: "Cartografia",
				Procedencia:  []EventoProcedencia{},
				LanceInicial: 450, Teto: 900, Incremento: 50, ComissaoPct: 12},
		},
		Lances: []Lance{
			{PecaID: 1, Plaqueta: "07", Valor: 900},
			{PecaID: 1, Plaqueta: "13", Valor: 1100},
			{PecaID: 1, Plaqueta: "07", Valor: 1300},
			{PecaID: 2, Plaqueta: "21", Valor: 350},
			{PecaID: 2, Plaqueta: "13", Valor: 650},
		},
	}
}

func RodarDemo() string {
	resumo, _ := Analisar(CatalogoDemo())
	s := "ARA 593 — Antiguidades & Leilões (demo offline, dados fictícios)\n"
	s += Ressalva + "\n\n"
	for _, p := range resumo.Pecas {
		s += fmt.Sprintf("Lote %d · %s (%s)\n", p.ID, p.Nome, p.Categoria)
		if p.ElosProcedencia == 0 {
			s += "  procedência registrada: nenhuma\n"
		} else {
			s += fmt.Sprintf("  procedência registrada: %d elos, %d anos cobertos\n", p.ElosProcedencia, p.AnosCobertos)
			for _, e := range p.Procedencia {
				s += fmt.Sprintf("    %d — %s: %s\n", e.Ano, e.Dono, e.Evento)
			}
		}
		if p.NumLances == 0 {
			s += fmt.Sprintf("  sem lances · próximo lance sugerido %s · teto definido %s\n",
				Reais(p.ProximoLanceSugerido), Reais(p.Teto))
		} else {
			s += fmt.Sprintf("  %d lances · maior %s (plaqueta %s) · próximo sugerido %s · teto definido %s\n",
				p.NumLances, Reais(p.MaiorLance), p.PlaquetaLider, Reais(p.ProximoLanceSugerido), Reais(p.Teto))
			s += fmt.Sprintf("  se arrematar agora: %s + comissão %s = %s\n",
				Reais(p.MaiorLance), Reais(p.ComissaoEstimada), Reais(p.TotalSeArrematar))
		}
		for _, a := range p.Alertas {
			s += "  ⚠ ALERTA: " + a + "\n"
		}
	}
	s += fmt.Sprintf("\nResumo: %d peças · %d lances · %d acima do teto · total estimado dos arremates %s\n",
		resumo.TotalPecas, resumo.TotalLances, resumo.PecasAcimaDoTeto, Reais(resumo.TotalArrematesEst))
	return s
}
