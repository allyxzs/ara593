// ARA 593 — Antiguidades & Leilões: peças, procedência registrada,
// lances com teto definido pelo usuário e arremates com comissão informada.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

const Versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 593 — Antiguidades & Leilões (local e privado)
Uso:
  ara593 demo                     demonstração determinística offline
  ara593 analisar arquivo.json    resume um catálogo JSON (exemplo/catalogo.json)
  ara593 arremate <valor> <comissaoPct>
                                  total do arremate com a comissão informada
  ara593 grafico [arquivo.svg]    gera o gráfico SVG (padrão: stdout)
  ara593 serve                    interface web em http://127.0.0.1:5930
  ara593 --version | --help
Ressalva: não avalia autenticidade nem valor; só organiza registros do usuário.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara593", Versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(RodarDemo())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "arremate":
		if len(args) != 3 {
			falhar(fmt.Errorf("uso: ara593 arremate <valor> <comissaoPct>"))
		}
		valor, err1 := strconv.ParseFloat(args[1], 64)
		pct, err2 := strconv.ParseFloat(args[2], 64)
		if err1 != nil || err2 != nil {
			falhar(fmt.Errorf("valor e comissão precisam ser números (ex.: 1300 10)"))
		}
		comissao, total, err := TotalComComissao(valor, pct)
		if err != nil {
			falhar(err)
		}
		fmt.Printf("arremate %s + comissão %s (%.2f%%) = total %s\n", Reais(valor), Reais(comissao), pct, Reais(total))
	case "analisar":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara593 analisar arquivo.json"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		c, err := LerCatalogo(dados)
		if err != nil {
			falhar(err)
		}
		resumo, err := Analisar(c)
		if err != nil {
			falhar(err)
		}
		saida, _ := json.MarshalIndent(resumo, "", "  ")
		fmt.Println(string(saida))
	case "serve":
		endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
		fmt.Println("ARA 593 em http://" + endereco + " (só localhost; Ctrl+C para parar)")
		if err := http.ListenAndServe(endereco, NovoServidor()); err != nil {
			falhar(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
