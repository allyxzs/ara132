package main

// mapa.go — núcleo do ARA 132 Mapas Mentais: árvore de ideias com
// validação, métricas, esboço em Markdown e layout radial
// determinístico (ângulo de cada ramo proporcional às suas folhas).

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	profundidadeMaxima = 6
	nosMaximos         = 500
)

// No é um nó do mapa mental.
type No struct {
	Titulo string `json:"titulo"`
	Filhos []*No  `json:"filhos,omitempty"`
}

// Metricas resume a forma do mapa.
type Metricas struct {
	TotalNos        int    `json:"totalNos"`
	Profundidade    int    `json:"profundidade"`
	Folhas          int    `json:"folhas"`
	RamosPrincipais int    `json:"ramosPrincipais"`
	MaiorRamo       string `json:"maiorRamo"`
	MaiorRamoNos    int    `json:"maiorRamoNos"`
}

// Posicao é um nó já posicionado pelo layout radial.
type Posicao struct {
	Titulo       string  `json:"titulo"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
	Profundidade int     `json:"profundidade"`
	Pai          int     `json:"pai"` // índice do pai em Posicoes, -1 na raiz
}

// Validar confere títulos, irmãos duplicados e limites de tamanho.
func Validar(raiz *No) error {
	if raiz == nil {
		return fmt.Errorf("mapa vazio")
	}
	total := 0
	var andar func(n *No, profundidade int) error
	andar = func(n *No, profundidade int) error {
		if strings.TrimSpace(n.Titulo) == "" {
			return fmt.Errorf("nó sem título na profundidade %d", profundidade)
		}
		if profundidade > profundidadeMaxima {
			return fmt.Errorf("mapa fundo demais (máximo %d níveis)", profundidadeMaxima)
		}
		total++
		if total > nosMaximos {
			return fmt.Errorf("mapa grande demais (máximo %d nós)", nosMaximos)
		}
		vistos := map[string]bool{}
		for _, filho := range n.Filhos {
			chave := strings.ToLower(strings.TrimSpace(filho.Titulo))
			if vistos[chave] {
				return fmt.Errorf("ramos irmãos duplicados em %q: %q", n.Titulo, filho.Titulo)
			}
			vistos[chave] = true
			if err := andar(filho, profundidade+1); err != nil {
				return err
			}
		}
		return nil
	}
	return andar(raiz, 0)
}

func contar(n *No) int {
	total := 1
	for _, f := range n.Filhos {
		total += contar(f)
	}
	return total
}

func profundidade(n *No) int {
	maior := 0
	for _, f := range n.Filhos {
		if p := profundidade(f) + 1; p > maior {
			maior = p
		}
	}
	return maior
}

func folhas(n *No) int {
	if len(n.Filhos) == 0 {
		return 1
	}
	total := 0
	for _, f := range n.Filhos {
		total += folhas(f)
	}
	return total
}

// CalcularMetricas resume o mapa já validado.
func CalcularMetricas(raiz *No) Metricas {
	m := Metricas{
		TotalNos:        contar(raiz),
		Profundidade:    profundidade(raiz),
		Folhas:          folhas(raiz),
		RamosPrincipais: len(raiz.Filhos),
	}
	for _, ramo := range raiz.Filhos {
		if n := contar(ramo); n > m.MaiorRamoNos {
			m.MaiorRamo, m.MaiorRamoNos = ramo.Titulo, n
		}
	}
	return m
}

// EsbocoMarkdown devolve o mapa como lista indentada em Markdown.
func EsbocoMarkdown(raiz *No) string {
	var b strings.Builder
	var andar func(n *No, nivel int)
	andar = func(n *No, nivel int) {
		b.WriteString(strings.Repeat("  ", nivel) + "- " + n.Titulo + "\n")
		for _, f := range n.Filhos {
			andar(f, nivel+1)
		}
	}
	andar(raiz, 0)
	return b.String()
}

// LayoutRadial posiciona os nós em volta do centro (cx, cy): cada
// folha ocupa uma fatia igual do círculo e o ângulo de um ramo é a
// média dos ângulos das suas folhas; o raio cresce com a profundidade.
func LayoutRadial(raiz *No, cx, cy, passo float64) []Posicao {
	totalFolhas := folhas(raiz)
	posicoes := []Posicao{}
	folhaAtual := 0
	var andar func(n *No, profundidade, pai int) float64 // devolve o ângulo
	andar = func(n *No, profundidade, pai int) float64 {
		indice := len(posicoes)
		posicoes = append(posicoes, Posicao{
			Titulo: n.Titulo, Profundidade: profundidade, Pai: pai,
		})
		var angulo float64
		if len(n.Filhos) == 0 && profundidade > 0 {
			angulo = -math.Pi/2 + 2*math.Pi*(float64(folhaAtual)+0.5)/float64(totalFolhas)
			folhaAtual++
		} else {
			soma := 0.0
			for _, f := range n.Filhos {
				soma += andar(f, profundidade+1, indice)
			}
			if len(n.Filhos) > 0 {
				angulo = soma / float64(len(n.Filhos))
			}
		}
		raio := passo * float64(profundidade)
		posicoes[indice].X = arredondar(cx + raio*math.Cos(angulo))
		posicoes[indice].Y = arredondar(cy + raio*math.Sin(angulo))
		return angulo
	}
	andar(raiz, 0, -1)
	return posicoes
}

func arredondar(v float64) float64 {
	return math.Round(v*10) / 10
}

// RamosPrincipais lista os títulos dos ramos de primeiro nível,
// ordenados como aparecem no mapa.
func RamosPrincipais(raiz *No) []string {
	nomes := make([]string, 0, len(raiz.Filhos))
	for _, f := range raiz.Filhos {
		nomes = append(nomes, f.Titulo)
	}
	return nomes
}

// OrdenarFilhos ordena os filhos de cada nó por título (útil para
// comparar mapas); a demo não usa, para manter a ordem do autor.
func OrdenarFilhos(n *No) {
	sort.SliceStable(n.Filhos, func(i, j int) bool {
		return n.Filhos[i].Titulo < n.Filhos[j].Titulo
	})
	for _, f := range n.Filhos {
		OrdenarFilhos(f)
	}
}

func formatarMetricas(m Metricas) string {
	linhas := []string{
		fmt.Sprintf("Nós: %d · profundidade: %d · folhas: %d · ramos principais: %d",
			m.TotalNos, m.Profundidade, m.Folhas, m.RamosPrincipais),
	}
	if m.MaiorRamo != "" {
		linhas = append(linhas,
			fmt.Sprintf("Maior ramo: %s (%d nós)", m.MaiorRamo, m.MaiorRamoNos))
	}
	return strings.Join(linhas, "\n")
}
