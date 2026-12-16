// ARA 988 · Arqueologia Digital — sítio fictício simulado e rotulado:
// camadas, fragmentos numerados, reconstrução 2D procedural e incerteza
// por célula. Nenhum sítio real, nenhuma escavação de verdade.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const avisoSimulacao = "SIMULAÇÃO rotulada: sítio, camadas e fragmentos são fictícios; reconstrução procedural não substitui trabalho arqueológico real nem autorização de escavação."

type Fragmento struct {
	ID        string  `json:"id"`
	Tipo      string  `json:"tipo"`
	X         int     `json:"x"`
	Y         int     `json:"y"`
	Confianca float64 `json:"confianca"`
	Periodo   string  `json:"periodo"`
}

type Camada struct {
	Nome           string      `json:"nome"`
	ProfundidadeCm int         `json:"profundidade_cm"`
	Fragmentos     []Fragmento `json:"fragmentos"`
}

type Sitio struct {
	Nome    string   `json:"nome"`
	Largura int      `json:"largura"`
	Altura  int      `json:"altura"`
	Camadas []Camada `json:"camadas"`
}

type Celula struct {
	X             int     `json:"x"`
	Y             int     `json:"y"`
	Fragmentos    int     `json:"fragmentos"`
	TipoDominante string  `json:"tipo_dominante"`
	Incerteza     float64 `json:"incerteza"`
}

type ResumoCamada struct {
	Nome           string  `json:"nome"`
	ProfundidadeCm int     `json:"profundidade_cm"`
	Fragmentos     int     `json:"fragmentos"`
	ConfiancaMedia float64 `json:"confianca_media"`
}

type Resultado struct {
	Simulacao       bool           `json:"simulacao"`
	Aviso           string         `json:"aviso"`
	Sitio           string         `json:"sitio"`
	Largura         int            `json:"largura"`
	Altura          int            `json:"altura"`
	TotalFragmentos int            `json:"total_fragmentos"`
	Camadas         []ResumoCamada `json:"camadas"`
	PorTipo         map[string]int `json:"por_tipo"`
	PorPeriodo      map[string]int `json:"por_periodo"`
	Celulas         []Celula       `json:"celulas"`
	CelulaMaisDensa Celula         `json:"celula_mais_densa"`
	IncertezaMedia  float64        `json:"incerteza_media"`
	Preservacao     float64        `json:"preservacao"`
	Leitura         string         `json:"leitura"`
}

func validar(s Sitio) error {
	if strings.TrimSpace(s.Nome) == "" {
		return fmt.Errorf("sítio sem nome")
	}
	if s.Largura < 1 || s.Largura > 40 || s.Altura < 1 || s.Altura > 40 {
		return fmt.Errorf("grade deve ter entre 1 e 40 em cada lado")
	}
	if len(s.Camadas) == 0 {
		return fmt.Errorf("sítio sem camadas")
	}
	ids := map[string]bool{}
	profAnterior := -1
	for _, c := range s.Camadas {
		if c.ProfundidadeCm < profAnterior {
			return fmt.Errorf("camadas fora de ordem de profundidade em %s", c.Nome)
		}
		profAnterior = c.ProfundidadeCm
		for _, f := range c.Fragmentos {
			if f.ID == "" || f.Tipo == "" {
				return fmt.Errorf("fragmento sem id ou tipo na camada %s", c.Nome)
			}
			if ids[f.ID] {
				return fmt.Errorf("fragmento duplicado: %s", f.ID)
			}
			ids[f.ID] = true
			if f.X < 0 || f.X >= s.Largura || f.Y < 0 || f.Y >= s.Altura {
				return fmt.Errorf("fragmento %s fora da grade (%d,%d)", f.ID, f.X, f.Y)
			}
			if f.Confianca < 0 || f.Confianca > 1 {
				return fmt.Errorf("confiança fora de 0..1 em %s", f.ID)
			}
		}
	}
	return nil
}

// incertezaCelula: célula vazia é quase tudo incerteza (0,92); cada
// fragmento e a confiança média reduzem a incerteza, com piso de 0,08.
func incertezaCelula(n int, confiancaMedia float64) float64 {
	if n == 0 {
		return 0.92
	}
	u := 0.75 - 0.12*float64(n-1) - 0.45*confiancaMedia
	if u < 0.08 {
		u = 0.08
	}
	return math.Round(u*1000) / 1000
}

func Escavar(s Sitio) (Resultado, error) {
	if err := validar(s); err != nil {
		return Resultado{}, err
	}
	r := Resultado{
		Simulacao: true, Aviso: avisoSimulacao, Sitio: s.Nome,
		Largura: s.Largura, Altura: s.Altura,
		PorTipo: map[string]int{}, PorPeriodo: map[string]int{},
	}
	type acum struct {
		n     int
		conf  float64
		tipos map[string]int
	}
	grade := make([][]*acum, s.Altura)
	for y := range grade {
		grade[y] = make([]*acum, s.Largura)
		for x := range grade[y] {
			grade[y][x] = &acum{tipos: map[string]int{}}
		}
	}
	somaConf := 0.0
	for _, c := range s.Camadas {
		resumo := ResumoCamada{Nome: c.Nome, ProfundidadeCm: c.ProfundidadeCm, Fragmentos: len(c.Fragmentos)}
		somaCamada := 0.0
		for _, f := range c.Fragmentos {
			r.TotalFragmentos++
			r.PorTipo[f.Tipo]++
			if f.Periodo != "" {
				r.PorPeriodo[f.Periodo]++
			}
			somaConf += f.Confianca
			somaCamada += f.Confianca
			a := grade[f.Y][f.X]
			a.n++
			a.conf += f.Confianca
			a.tipos[f.Tipo]++
		}
		if len(c.Fragmentos) > 0 {
			resumo.ConfiancaMedia = math.Round(somaCamada/float64(len(c.Fragmentos))*1000) / 1000
		}
		r.Camadas = append(r.Camadas, resumo)
	}
	if r.TotalFragmentos == 0 {
		return Resultado{}, fmt.Errorf("nenhum fragmento nas camadas")
	}
	somaIncerteza := 0.0
	for y := 0; y < s.Altura; y++ {
		for x := 0; x < s.Largura; x++ {
			a := grade[y][x]
			cel := Celula{X: x, Y: y, Fragmentos: a.n, TipoDominante: "—"}
			media := 0.0
			if a.n > 0 {
				media = a.conf / float64(a.n)
				melhor, melhorN := "", -1
				tipos := make([]string, 0, len(a.tipos))
				for t := range a.tipos {
					tipos = append(tipos, t)
				}
				sort.Strings(tipos) // desempate determinístico
				for _, t := range tipos {
					if a.tipos[t] > melhorN {
						melhor, melhorN = t, a.tipos[t]
					}
				}
				cel.TipoDominante = melhor
			}
			cel.Incerteza = incertezaCelula(a.n, media)
			somaIncerteza += cel.Incerteza
			r.Celulas = append(r.Celulas, cel)
			if cel.Fragmentos > r.CelulaMaisDensa.Fragmentos {
				r.CelulaMaisDensa = cel
			}
		}
	}
	r.IncertezaMedia = math.Round(somaIncerteza/float64(len(r.Celulas))*1000) / 1000
	r.Preservacao = math.Round(somaConf/float64(r.TotalFragmentos)*1000) / 1000
	r.Leitura = fmt.Sprintf(
		"Reconstrução procedural (simulada): %d fragmentos em %d camadas; célula mais densa (%d,%d) com %d fragmentos de %s; incerteza média %.3f — células vazias continuam hipótese, não ausência comprovada.",
		r.TotalFragmentos, len(s.Camadas), r.CelulaMaisDensa.X, r.CelulaMaisDensa.Y,
		r.CelulaMaisDensa.Fragmentos, r.CelulaMaisDensa.TipoDominante, r.IncertezaMedia)
	return r, nil
}

func SitioDemo() Sitio {
	return Sitio{
		Nome: "Sítio Fictício da Colina (simulado)", Largura: 8, Altura: 6,
		Camadas: []Camada{
			{Nome: "Superfície", ProfundidadeCm: 10, Fragmentos: []Fragmento{
				{ID: "F01", Tipo: "vidro", X: 1, Y: 0, Confianca: 0.90, Periodo: "recente fictício"},
				{ID: "F02", Tipo: "cerâmica", X: 3, Y: 1, Confianca: 0.72, Periodo: "recente fictício"},
				{ID: "F03", Tipo: "metal", X: 6, Y: 0, Confianca: 0.64, Periodo: "recente fictício"},
			}},
			{Nome: "Ocupação", ProfundidadeCm: 45, Fragmentos: []Fragmento{
				{ID: "F04", Tipo: "cerâmica", X: 3, Y: 2, Confianca: 0.88, Periodo: "ocupação fictícia"},
				{ID: "F05", Tipo: "cerâmica", X: 3, Y: 2, Confianca: 0.81, Periodo: "ocupação fictícia"},
				{ID: "F06", Tipo: "osso", X: 4, Y: 2, Confianca: 0.77, Periodo: "ocupação fictícia"},
				{ID: "F07", Tipo: "cerâmica", X: 4, Y: 3, Confianca: 0.84, Periodo: "ocupação fictícia"},
				{ID: "F08", Tipo: "pedra lascada", X: 2, Y: 3, Confianca: 0.69, Periodo: "ocupação fictícia"},
				{ID: "F09", Tipo: "osso", X: 5, Y: 3, Confianca: 0.58, Periodo: "ocupação fictícia"},
				{ID: "F10", Tipo: "cerâmica", X: 3, Y: 2, Confianca: 0.93, Periodo: "ocupação fictícia"},
			}},
			{Nome: "Fundação", ProfundidadeCm: 95, Fragmentos: []Fragmento{
				{ID: "F11", Tipo: "pedra lascada", X: 2, Y: 4, Confianca: 0.61, Periodo: "fundação fictícia"},
				{ID: "F12", Tipo: "pedra lascada", X: 3, Y: 4, Confianca: 0.66, Periodo: "fundação fictícia"},
				{ID: "F13", Tipo: "carvão", X: 3, Y: 4, Confianca: 0.74, Periodo: "fundação fictícia"},
				{ID: "F14", Tipo: "osso", X: 6, Y: 5, Confianca: 0.49, Periodo: "fundação fictícia"},
				{ID: "F15", Tipo: "cerâmica", X: 5, Y: 4, Confianca: 0.55, Periodo: "fundação fictícia"},
			}},
		},
	}
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 988 · Arqueologia Digital — escavação simulada")
	fmt.Println(avisoSimulacao)
	fmt.Printf("\nSítio: %s · grade %dx%d · referência fixa 2026-12-16\n", r.Sitio, r.Largura, r.Altura)
	fmt.Printf("Fragmentos numerados: %d · preservação média %.3f · incerteza média %.3f\n\n",
		r.TotalFragmentos, r.Preservacao, r.IncertezaMedia)
	fmt.Println("Camadas (da superfície ao fundo):")
	for _, c := range r.Camadas {
		fmt.Printf("  %-12s %3d cm · %d fragmentos · confiança média %.3f\n",
			c.Nome, c.ProfundidadeCm, c.Fragmentos, c.ConfiancaMedia)
	}
	fmt.Println("\nPor tipo:")
	tipos := make([]string, 0, len(r.PorTipo))
	for t := range r.PorTipo {
		tipos = append(tipos, t)
	}
	sort.Strings(tipos)
	for _, t := range tipos {
		fmt.Printf("  %-14s %d\n", t, r.PorTipo[t])
	}
	fmt.Printf("\nCélula mais densa: (%d,%d) · %d fragmentos · dominante %s · incerteza %.3f\n",
		r.CelulaMaisDensa.X, r.CelulaMaisDensa.Y, r.CelulaMaisDensa.Fragmentos,
		r.CelulaMaisDensa.TipoDominante, r.CelulaMaisDensa.Incerteza)
	fmt.Println("\nMapa de incerteza (0 = certo, 9 = quase tudo hipótese):")
	for y := 0; y < r.Altura; y++ {
		linha := "  "
		for x := 0; x < r.Largura; x++ {
			cel := r.Celulas[y*r.Largura+x]
			linha += fmt.Sprintf("%d ", int(cel.Incerteza*10))
		}
		fmt.Println(linha)
	}
	fmt.Println("\n" + r.Leitura)
}
