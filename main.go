package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 988 — Arqueologia Digital (escavação em grade)
Sítio fictício simulado e rotulado: camadas, fragmentos numerados,
reconstrução 2D procedural e incerteza por célula. Sem sítio real,
sem rede — tudo nesta máquina.

Uso:
  ./bin/ara988 demo                  escava o sítio fictício da demo
  ./bin/ara988 escavar exemplo/sitio.json
                                     escava o sítio do arquivo (JSON)
  ./bin/ara988 grafico [arquivo]     mapa SVG da demo (padrão: stdout)
  ./bin/ara988 serve [--porta N]     escavação web em 127.0.0.1:9880
  ./bin/ara988 --version             versão
  ./bin/ara988 --help                esta ajuda

Formato do sítio (veja exemplo/sitio.json):
  {"nome":"...","largura":8,"altura":6,"camadas":[
    {"nome":"Ocupação","profundidade_cm":45,"fragmentos":[
      {"id":"F04","tipo":"cerâmica","x":3,"y":2,"confianca":0.88,
       "periodo":"ocupação fictícia"}]}]}
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara988", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		r, err := Escavar(SitioDemo())
		if err != nil {
			return err
		}
		imprimirResultado(r)
		return nil
	case "escavar":
		if len(args) < 2 {
			return fmt.Errorf("uso: escavar arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var sitio Sitio
		if err := json.Unmarshal(dados, &sitio); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		r, err := Escavar(sitio)
		if err != nil {
			return err
		}
		imprimirResultado(r)
		return nil
	case "grafico":
		svg, err := GraficoSVG()
		if err != nil {
			return err
		}
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
