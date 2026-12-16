package main

// EntradaDemo: dados fictícios fixos — a demo é determinística e offline.
func EntradaDemo() Entrada {
	return Entrada{
		Veiculo: "Hatch 1.0 2019 (fictício)", KmAtual: 68450, Referencia: "2026-12-16",
		Itens: []ItemManutencao{
			{"Óleo do motor", 61200, 7500, 320},
			{"Filtro de ar", 60000, 15000, 90},
			{"Pastilhas de freio", 45000, 30000, 450},
			{"Pneus (rodízio)", 62000, 10000, 80},
			{"Correia dentada", 0, 60000, 1400},
			{"Fluido de freio", 50000, 40000, 220},
			{"Bateria 12V", 38000, 45000, 520},
			{"Velas de ignição", 40000, 40000, 260},
		},
		Sinais: []string{"pedal de freio macio", "partida lenta de manhã"},
	}
}

func RelatorioDemo() Relatorio {
	r, err := Analisar(EntradaDemo())
	if err != nil {
		panic(err)
	}
	return r
}
