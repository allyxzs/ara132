package main

// main.go — CLI do ARA 132 Mapas Mentais.

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 132 · Mapas Mentais — organizar ideias visualmente (local e privado)

Uso:
  ara132 demo                      demonstração determinística offline
  ara132 analisar <mapa.json>      métricas e esboço em Markdown
  ara132 grafico [saida.svg]       mapa radial SVG da demonstração
  ara132 serve                     UI + API em http://127.0.0.1:1320
  ara132 --version                 versão
`

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "demo":
		fmt.Println(textoDemo())
	case "analisar":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara132 analisar <mapa.json>")
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var mapa No
		if err := json.Unmarshal(conteudo, &mapa); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		if err := Validar(&mapa); err != nil {
			return err
		}
		fmt.Println(formatarMetricas(CalcularMetricas(&mapa)))
		fmt.Println()
		fmt.Println("Esboço do mapa:")
		fmt.Print(EsbocoMarkdown(&mapa))
	case "grafico":
		saida := "assets/grafico.svg"
		if len(args) >= 2 {
			saida = args[1]
		}
		if err := os.WriteFile(saida, []byte(graficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", saida)
	case "serve":
		return servir()
	case "--version", "version":
		fmt.Println("ara132", versao)
	case "--help", "-h":
		fmt.Print(ajuda)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", args[0], ajuda)
	}
	return nil
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
