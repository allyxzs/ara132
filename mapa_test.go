package main

import (
	"strings"
	"testing"
)

func TestMetricasDemo(t *testing.T) {
	m := CalcularMetricas(mapaDemo())
	if m.TotalNos != 13 || m.Profundidade != 2 || m.Folhas != 8 || m.RamosPrincipais != 4 {
		t.Fatalf("métricas inesperadas: %+v", m)
	}
	if m.MaiorRamoNos != 3 {
		t.Fatalf("maior ramo deveria ter 3 nós: %+v", m)
	}
}

func TestValidacao(t *testing.T) {
	if err := Validar(mapaDemo()); err != nil {
		t.Fatalf("demo deveria ser válida: %v", err)
	}
	duplicado := &No{Titulo: "X", Filhos: []*No{{Titulo: "A"}, {Titulo: "a"}}}
	if err := Validar(duplicado); err == nil {
		t.Fatal("irmãos duplicados deveriam falhar")
	}
	semTitulo := &No{Titulo: "  "}
	if err := Validar(semTitulo); err == nil {
		t.Fatal("título vazio deveria falhar")
	}
	fundo := &No{Titulo: "0"}
	atual := fundo
	for i := 1; i <= 7; i++ {
		filho := &No{Titulo: "nível"}
		atual.Filhos = []*No{filho}
		atual = filho
	}
	if err := Validar(fundo); err == nil {
		t.Fatal("mapa fundo demais deveria falhar")
	}
}

func TestLayoutRadial(t *testing.T) {
	posicoes := LayoutRadial(mapaDemo(), 500, 500, 150)
	if len(posicoes) != 13 {
		t.Fatalf("esperadas 13 posições, vieram %d", len(posicoes))
	}
	raiz := posicoes[0]
	if raiz.X != 500 || raiz.Y != 500 || raiz.Pai != -1 {
		t.Fatalf("raiz fora do centro: %+v", raiz)
	}
	for _, p := range posicoes[1:] {
		if p.Pai < 0 || p.Pai >= len(posicoes) {
			t.Fatalf("pai inválido: %+v", p)
		}
	}
	// Determinístico: mesmo mapa, mesmas posições.
	outras := LayoutRadial(mapaDemo(), 500, 500, 150)
	for i := range posicoes {
		if posicoes[i] != outras[i] {
			t.Fatalf("layout não determinístico no nó %d", i)
		}
	}
}

func TestEsbocoEDemo(t *testing.T) {
	esboco := EsbocoMarkdown(mapaDemo())
	if !strings.Contains(esboco, "- Fotossíntese\n  - Luz\n    - Clorofila\n") {
		t.Fatalf("esboço inesperado:\n%s", esboco)
	}
	if textoDemo() != textoDemo() {
		t.Fatal("demo não determinística")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	svg := graficoSVG()
	if svg != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(svg, "Fotossíntese") || !strings.Contains(svg, "#ec4899") {
		t.Fatal("gráfico sem o mapa ou sem o neon rosa")
	}
}
