package main

// demo.go — demonstração determinística e offline do ARA 132:
// o mapa da fotossíntese, sempre o mesmo.

const dataReferencia = "2026-12-16"

func mapaDemo() *No {
	return &No{Titulo: "Fotossíntese", Filhos: []*No{
		{Titulo: "Luz", Filhos: []*No{{Titulo: "Clorofila"}, {Titulo: "Fase clara"}}},
		{Titulo: "Água", Filhos: []*No{{Titulo: "Raízes"}, {Titulo: "Transpiração"}}},
		{Titulo: "CO₂", Filhos: []*No{{Titulo: "Estômatos"}, {Titulo: "Ciclo de Calvin"}}},
		{Titulo: "Produtos", Filhos: []*No{{Titulo: "Glicose"}, {Titulo: "Oxigênio"}}},
	}}
}

func textoDemo() string {
	mapa := mapaDemo()
	return "ARA 132 · Mapas Mentais — demonstração (dados fictícios, offline)\n" +
		"Data de referência: " + dataReferencia + "\n\n" +
		formatarMetricas(CalcularMetricas(mapa)) + "\n\n" +
		"Esboço do mapa:\n" + EsbocoMarkdown(mapa)
}
