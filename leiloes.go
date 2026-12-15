// ARA 593 — Antiguidades & Leilões: organização local de peças,
// procedência registrada pelo usuário, lances, teto e arremates.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

const Ressalva = "Ressalva honesta: este agente não avalia autenticidade nem valor de nenhuma peça; ele só organiza os registros informados pelo usuário (procedência declarada, lances, teto e comissão)."

type EventoProcedencia struct {
	Ano    int    `json:"ano"`
	Dono   string `json:"dono"`
	Evento string `json:"evento"`
}

type Peca struct {
	ID           int                 `json:"id"`
	Nome         string              `json:"nome"`
	Categoria    string              `json:"categoria"`
	Descricao    string              `json:"descricao,omitempty"`
	Procedencia  []EventoProcedencia `json:"procedencia"`
	LanceInicial float64             `json:"lanceInicial"`
	Teto         float64             `json:"teto"` // teto definido pelo usuário; 0 = sem teto
	Incremento   float64             `json:"incremento"`
	ComissaoPct  float64             `json:"comissaoPct"`
}

type Lance struct {
	PecaID   int     `json:"pecaId"`
	Plaqueta string  `json:"plaqueta"`
	Valor    float64 `json:"valor"`
}

type Catalogo struct {
	Pecas  []Peca  `json:"pecas"`
	Lances []Lance `json:"lances"`
}

type ResumoPeca struct {
	ID                    int                 `json:"id"`
	Nome                  string              `json:"nome"`
	Categoria             string              `json:"categoria"`
	Procedencia           []EventoProcedencia `json:"procedencia"`
	ElosProcedencia       int                 `json:"elosProcedencia"`
	AnosCobertos          int                 `json:"anosCobertos"`
	NumLances             int                 `json:"numLances"`
	MaiorLance            float64             `json:"maiorLance"`
	PlaquetaLider         string              `json:"plaquetaLider,omitempty"`
	ProximoLanceSugerido  float64             `json:"proximoLanceSugerido"`
	Teto                  float64             `json:"teto"`
	AcimaDoTeto           bool                `json:"acimaDoTeto"`
	ProximoPassariaDoTeto bool                `json:"proximoPassariaDoTeto"`
	MargemAteOTeto        float64             `json:"margemAteOTeto"`
	ComissaoEstimada      float64             `json:"comissaoEstimada"`
	TotalSeArrematar      float64             `json:"totalSeArrematar"`
	Alertas               []string            `json:"alertas"`
}

type Resumo struct {
	Pecas             []ResumoPeca `json:"pecas"`
	TotalPecas        int          `json:"totalPecas"`
	TotalLances       int          `json:"totalLances"`
	PecasAcimaDoTeto  int          `json:"pecasAcimaDoTeto"`
	TotalArrematesEst float64      `json:"totalArrematesEstimado"`
	Ressalva          string       `json:"ressalva"`
}

func arredondar(v float64) float64 { return math.Round(v*100) / 100 }

// TotalComComissao devolve valor + comissão informada (em %).
func TotalComComissao(valor, comissaoPct float64) (float64, float64, error) {
	if valor < 0 {
		return 0, 0, fmt.Errorf("valor não pode ser negativo")
	}
	if comissaoPct < 0 || comissaoPct > 100 {
		return 0, 0, fmt.Errorf("comissão precisa estar entre 0 e 100%%")
	}
	comissao := arredondar(valor * comissaoPct / 100)
	return comissao, arredondar(valor + comissao), nil
}

// ProximoLanceSugerido: sem lances, o lance inicial informado; com lances,
// maior lance + incremento informado.
func ProximoLanceSugerido(p Peca, maior float64, temLance bool) float64 {
	if !temLance {
		if p.LanceInicial > 0 {
			return arredondar(p.LanceInicial)
		}
		return arredondar(p.Incremento)
	}
	return arredondar(maior + p.Incremento)
}

func validar(c Catalogo) error {
	if len(c.Pecas) == 0 {
		return fmt.Errorf("catálogo sem peças")
	}
	ids := map[int]bool{}
	for _, p := range c.Pecas {
		if p.ID <= 0 {
			return fmt.Errorf("peça %q com id inválido", p.Nome)
		}
		if ids[p.ID] {
			return fmt.Errorf("id de peça duplicado: %d", p.ID)
		}
		ids[p.ID] = true
		if strings.TrimSpace(p.Nome) == "" {
			return fmt.Errorf("peça %d sem nome", p.ID)
		}
		if p.LanceInicial < 0 || p.Teto < 0 {
			return fmt.Errorf("peça %d: lance inicial e teto não podem ser negativos", p.ID)
		}
		if p.Incremento <= 0 {
			return fmt.Errorf("peça %d: incremento precisa ser maior que zero", p.ID)
		}
		if p.ComissaoPct < 0 || p.ComissaoPct > 100 {
			return fmt.Errorf("peça %d: comissão precisa estar entre 0 e 100%%", p.ID)
		}
		for _, e := range p.Procedencia {
			if e.Ano <= 0 || strings.TrimSpace(e.Dono) == "" {
				return fmt.Errorf("peça %d: evento de procedência precisa de ano e dono informados", p.ID)
			}
		}
	}
	for _, l := range c.Lances {
		if !ids[l.PecaID] {
			return fmt.Errorf("lance para peça inexistente: %d", l.PecaID)
		}
		if l.Valor <= 0 {
			return fmt.Errorf("lance da plaqueta %q precisa ser maior que zero", l.Plaqueta)
		}
		if strings.TrimSpace(l.Plaqueta) == "" {
			return fmt.Errorf("lance sem plaqueta na peça %d", l.PecaID)
		}
	}
	return nil
}

func LerCatalogo(dados []byte) (Catalogo, error) {
	var c Catalogo
	if err := json.Unmarshal(dados, &c); err != nil {
		return c, fmt.Errorf("JSON inválido: %w", err)
	}
	if err := validar(c); err != nil {
		return c, err
	}
	return c, nil
}

// Analisar organiza o catálogo: cadeia de procedência ordenada por ano,
// maior lance, próximo lance sugerido, alertas de teto e total de arremate
// com a comissão informada. Não avalia autenticidade nem valor.
func Analisar(c Catalogo) (Resumo, error) {
	if err := validar(c); err != nil {
		return Resumo{}, err
	}
	r := Resumo{TotalPecas: len(c.Pecas), TotalLances: len(c.Lances), Ressalva: Ressalva}
	for _, p := range c.Pecas {
		proc := append([]EventoProcedencia(nil), p.Procedencia...)
		sort.SliceStable(proc, func(i, j int) bool { return proc[i].Ano < proc[j].Ano })
		rp := ResumoPeca{ID: p.ID, Nome: p.Nome, Categoria: p.Categoria, Procedencia: proc,
			ElosProcedencia: len(proc), Teto: arredondar(p.Teto), Alertas: []string{}}
		if len(proc) >= 2 {
			rp.AnosCobertos = proc[len(proc)-1].Ano - proc[0].Ano
		}
		tem := false
		for _, l := range c.Lances {
			if l.PecaID != p.ID {
				continue
			}
			rp.NumLances++
			if !tem || l.Valor > rp.MaiorLance {
				rp.MaiorLance = arredondar(l.Valor)
				rp.PlaquetaLider = l.Plaqueta
				tem = true
			}
		}
		rp.ProximoLanceSugerido = ProximoLanceSugerido(p, rp.MaiorLance, tem)
		if p.Teto > 0 {
			rp.MargemAteOTeto = arredondar(p.Teto - rp.MaiorLance)
			rp.AcimaDoTeto = tem && rp.MaiorLance > p.Teto
			rp.ProximoPassariaDoTeto = rp.ProximoLanceSugerido > p.Teto
			if rp.AcimaDoTeto {
				rp.Alertas = append(rp.Alertas, fmt.Sprintf("maior lance %s passou do teto definido %s", Reais(rp.MaiorLance), Reais(p.Teto)))
				r.PecasAcimaDoTeto++
			} else if rp.ProximoPassariaDoTeto {
				rp.Alertas = append(rp.Alertas, fmt.Sprintf("próximo lance sugerido %s passaria do teto definido %s", Reais(rp.ProximoLanceSugerido), Reais(p.Teto)))
			}
		}
		if len(proc) == 0 {
			rp.Alertas = append(rp.Alertas, "sem procedência registrada pelo usuário")
		}
		if tem {
			comissao, total, err := TotalComComissao(rp.MaiorLance, p.ComissaoPct)
			if err != nil {
				return Resumo{}, err
			}
			rp.ComissaoEstimada = comissao
			rp.TotalSeArrematar = total
			r.TotalArrematesEst = arredondar(r.TotalArrematesEst + total)
		}
		r.Pecas = append(r.Pecas, rp)
	}
	return r, nil
}

// Reais formata como R$ 1.250,00 (determinístico, sem locale do sistema).
func Reais(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	centavos := int64(math.Round(v * 100))
	inteiro := fmt.Sprintf("%d", centavos/100)
	var partes []string
	for len(inteiro) > 3 {
		partes = append([]string{inteiro[len(inteiro)-3:]}, partes...)
		inteiro = inteiro[:len(inteiro)-3]
	}
	partes = append([]string{inteiro}, partes...)
	s := "R$ " + strings.Join(partes, ".") + fmt.Sprintf(",%02d", centavos%100)
	if neg {
		return "-" + s
	}
	return s
}
