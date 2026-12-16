package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoTotaisECamadas(t *testing.T) {
	r, err := Escavar(SitioDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalFragmentos != 15 || len(r.Camadas) != 3 {
		t.Fatalf("total=%d camadas=%d", r.TotalFragmentos, len(r.Camadas))
	}
	if r.PorTipo["cerâmica"] != 6 || r.PorTipo["osso"] != 3 {
		t.Fatalf("por tipo: %v", r.PorTipo)
	}
	if !r.Simulacao || !strings.Contains(r.Aviso, "SIMULAÇÃO") {
		t.Fatal("resultado precisa ser rotulado como simulação")
	}
}

func TestCelulaMaisDensaEIncerteza(t *testing.T) {
	r, _ := Escavar(SitioDemo())
	if r.CelulaMaisDensa.X != 3 || r.CelulaMaisDensa.Y != 2 || r.CelulaMaisDensa.Fragmentos != 3 {
		t.Fatalf("densa: %+v", r.CelulaMaisDensa)
	}
	if r.CelulaMaisDensa.TipoDominante != "cerâmica" {
		t.Fatalf("dominante: %s", r.CelulaMaisDensa.TipoDominante)
	}
	// célula vazia (0,0) tem incerteza 0,92; a densa bem menos
	if r.Celulas[0].Incerteza != 0.92 {
		t.Fatalf("vazia: %v", r.Celulas[0].Incerteza)
	}
	if r.CelulaMaisDensa.Incerteza >= 0.3 {
		t.Fatalf("densa incerta demais: %v", r.CelulaMaisDensa.Incerteza)
	}
	if len(r.Celulas) != 48 || r.IncertezaMedia <= 0 || r.IncertezaMedia >= 1 {
		t.Fatalf("células=%d incerteza média=%v", len(r.Celulas), r.IncertezaMedia)
	}
}

func TestValidacao(t *testing.T) {
	s := SitioDemo()
	s.Camadas[0].Fragmentos[0].X = 99
	if _, err := Escavar(s); err == nil {
		t.Fatal("fragmento fora da grade deveria falhar")
	}
	s = SitioDemo()
	s.Camadas[1].Fragmentos[0].ID = "F01"
	if _, err := Escavar(s); err == nil {
		t.Fatal("id duplicado deveria falhar")
	}
	s = SitioDemo()
	s.Camadas[0].Fragmentos[0].Confianca = 2
	if _, err := Escavar(s); err == nil {
		t.Fatal("confiança >1 deveria falhar")
	}
	if _, err := Escavar(Sitio{Nome: "x", Largura: 2, Altura: 2}); err == nil {
		t.Fatal("sem camadas deveria falhar")
	}
}

func TestExemploJSON(t *testing.T) {
	dados, err := os.ReadFile("exemplo/sitio.json")
	if err != nil {
		t.Fatal(err)
	}
	var s Sitio
	if err := json.Unmarshal(dados, &s); err != nil {
		t.Fatal(err)
	}
	r, err := Escavar(s)
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalFragmentos != 15 {
		t.Fatalf("exemplo com %d fragmentos", r.TotalFragmentos)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, err := GraficoSVG()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := GraficoSVG()
	if a != b {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(a, "simulada") || !strings.Contains(a, "cerâmica") {
		t.Fatal("gráfico sem rótulo/tipo")
	}
}
