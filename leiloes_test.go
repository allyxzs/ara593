package main

import (
	"os"
	"strings"
	"testing"
)

func TestAnalisarDemo(t *testing.T) {
	r, err := Analisar(CatalogoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalPecas != 3 || r.TotalLances != 5 || r.PecasAcimaDoTeto != 1 {
		t.Fatalf("totais inesperados: %+v", r)
	}
	relogio := r.Pecas[0]
	if relogio.MaiorLance != 1300 || relogio.PlaquetaLider != "07" || relogio.ProximoLanceSugerido != 1400 {
		t.Fatalf("relógio: %+v", relogio)
	}
	if relogio.ElosProcedencia != 3 || relogio.AnosCobertos != 87 {
		t.Fatalf("procedência: %+v", relogio)
	}
	if relogio.ComissaoEstimada != 130 || relogio.TotalSeArrematar != 1430 {
		t.Fatalf("arremate: %+v", relogio)
	}
	vaso := r.Pecas[1]
	if !vaso.AcimaDoTeto || len(vaso.Alertas) == 0 {
		t.Fatalf("vaso deveria alertar acima do teto: %+v", vaso)
	}
	mapa := r.Pecas[2]
	if mapa.NumLances != 0 || mapa.ProximoLanceSugerido != 450 {
		t.Fatalf("mapa sem lances usa lance inicial: %+v", mapa)
	}
	if r.TotalArrematesEst != 1430+715 {
		t.Fatalf("total arremates: %v", r.TotalArrematesEst)
	}
	if !strings.Contains(r.Ressalva, "não avalia autenticidade nem valor") {
		t.Fatal("ressalva ausente")
	}
}

func TestProximoPassariaDoTeto(t *testing.T) {
	c := Catalogo{Pecas: []Peca{{ID: 1, Nome: "X", Incremento: 100, Teto: 1000, LanceInicial: 500}},
		Lances: []Lance{{PecaID: 1, Plaqueta: "01", Valor: 950}}}
	r, err := Analisar(c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Pecas[0].AcimaDoTeto || !r.Pecas[0].ProximoPassariaDoTeto {
		t.Fatalf("esperava alerta de próximo lance: %+v", r.Pecas[0])
	}
}

func TestProcedenciaOrdenada(t *testing.T) {
	c := Catalogo{Pecas: []Peca{{ID: 1, Nome: "X", Incremento: 10, Procedencia: []EventoProcedencia{
		{Ano: 2000, Dono: "B", Evento: "compra"}, {Ano: 1950, Dono: "A", Evento: "origem"}}}}}
	r, _ := Analisar(c)
	if r.Pecas[0].Procedencia[0].Ano != 1950 || r.Pecas[0].AnosCobertos != 50 {
		t.Fatalf("ordenação: %+v", r.Pecas[0].Procedencia)
	}
}

func TestValidacao(t *testing.T) {
	casos := []Catalogo{
		{},
		{Pecas: []Peca{{ID: 1, Nome: "X", Incremento: 0}}},
		{Pecas: []Peca{{ID: 1, Nome: "X", Incremento: 10, ComissaoPct: 101}}},
		{Pecas: []Peca{{ID: 1, Nome: "X", Incremento: 10}}, Lances: []Lance{{PecaID: 9, Plaqueta: "1", Valor: 10}}},
		{Pecas: []Peca{{ID: 1, Nome: "X", Incremento: 10}}, Lances: []Lance{{PecaID: 1, Plaqueta: "1", Valor: 0}}},
		{Pecas: []Peca{{ID: 1, Nome: "X", Incremento: 10, Procedencia: []EventoProcedencia{{Ano: 0, Dono: "A"}}}}},
	}
	for i, c := range casos {
		if _, err := Analisar(c); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}

func TestTotalComComissaoEReais(t *testing.T) {
	comissao, total, err := TotalComComissao(650, 10)
	if err != nil || comissao != 65 || total != 715 {
		t.Fatalf("%v %v %v", comissao, total, err)
	}
	if _, _, err := TotalComComissao(-1, 10); err == nil {
		t.Fatal("valor negativo deveria falhar")
	}
	if Reais(1234567.89) != "R$ 1.234.567,89" || Reais(-50) != "-R$ 50,00" {
		t.Fatalf("formato: %s %s", Reais(1234567.89), Reais(-50))
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := RodarDemo(), RodarDemo()
	if a != b || !strings.Contains(a, "ALERTA") || !strings.Contains(a, "não avalia autenticidade") {
		t.Fatal("demo não determinística ou sem alerta/ressalva")
	}
}

func TestGraficoDeterministicoEArquivo(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	arquivo, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(arquivo) != GraficoSVG() {
		t.Fatal("assets/grafico.svg difere do comando grafico")
	}
}

func TestExemploJSON(t *testing.T) {
	dados, err := os.ReadFile("exemplo/catalogo.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := LerCatalogo(dados)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Analisar(c)
	if err != nil || r.TotalPecas != 3 {
		t.Fatalf("%v %+v", err, r)
	}
}
