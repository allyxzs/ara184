package main

import (
	"strings"
	"testing"
)

func TestItemVencido(t *testing.T) {
	av := AvaliarItem(68450, ItemManutencao{"Correia dentada", 0, 60000, 1400})
	if av.Status != "vencido" || av.FaltamKm != -8450 || av.VenceKm != 60000 {
		t.Fatalf("inesperado: %+v", av)
	}
	if av.UsoPct < 114 || av.UsoPct > 114.2 {
		t.Fatalf("uso %% inesperado: %v", av.UsoPct)
	}
}

func TestItemProximoEOk(t *testing.T) {
	p := AvaliarItem(68450, ItemManutencao{"Óleo", 61200, 7500, 320})
	if p.Status != "proximo" || p.FaltamKm != 250 {
		t.Fatalf("próximo inesperado: %+v", p)
	}
	ok := AvaliarItem(68450, ItemManutencao{"Fluido", 50000, 40000, 220})
	if ok.Status != "ok" {
		t.Fatalf("ok inesperado: %+v", ok)
	}
}

func TestLimiarExato(t *testing.T) {
	av := AvaliarItem(10000, ItemManutencao{"X", 0, 11500, 0})
	if av.Status != "proximo" {
		t.Fatalf("no limiar deveria ser proximo: %+v", av)
	}
	av = AvaliarItem(10000, ItemManutencao{"X", 0, 11501, 0})
	if av.Status != "ok" {
		t.Fatalf("acima do limiar deveria ser ok: %+v", av)
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := RelatorioDemo(), RelatorioDemo()
	if a.Texto() != b.Texto() || GraficoSVG(a) != GraficoSVG(b) {
		t.Fatal("demo/gráfico não determinísticos")
	}
	if a.Vencidos != 1 || a.Proximos != 1 {
		t.Fatalf("demo: vencidos=%d próximos=%d", a.Vencidos, a.Proximos)
	}
	if a.Itens[0].Nome != "Correia dentada" {
		t.Fatalf("mais urgente primeiro falhou: %s", a.Itens[0].Nome)
	}
}

func TestSinalPare(t *testing.T) {
	a := DiagnosticarSinal("Pedal de freio macio descendo")
	if a.Gravidade != "pare" || a.Sistema != "Freios" {
		t.Fatalf("inesperado: %+v", a)
	}
}

func TestSinalDesconhecido(t *testing.T) {
	a := DiagnosticarSinal("um assobio esquisito às terças")
	if a.Gravidade != "observar" || a.Sistema != "Não catalogado" {
		t.Fatalf("inesperado: %+v", a)
	}
}

func TestSaudeCaiComAlertaPare(t *testing.T) {
	base := Entrada{KmAtual: 10000, Itens: []ItemManutencao{{"Óleo", 9000, 7500, 100}}}
	sem, _ := Analisar(base)
	base.Sinais = []string{"luz do óleo acesa"}
	com, _ := Analisar(base)
	if sem.Saude != 100 || com.Saude != 75 {
		t.Fatalf("saúde sem=%d com=%d", sem.Saude, com.Saude)
	}
}

func TestCustoUrgente(t *testing.T) {
	r := RelatorioDemo()
	// vencido: correia 1400; próximo: óleo 320
	if r.CustoUrgente != 1720 {
		t.Fatalf("custo urgente: %v", r.CustoUrgente)
	}
}

func TestErrosDeEntrada(t *testing.T) {
	if _, err := Analisar(Entrada{KmAtual: -1, Itens: []ItemManutencao{{"X", 0, 10, 0}}}); err == nil {
		t.Fatal("km negativo deveria falhar")
	}
	if _, err := Analisar(Entrada{KmAtual: 10}); err == nil {
		t.Fatal("sem itens deveria falhar")
	}
	if _, err := Analisar(Entrada{KmAtual: 10, Itens: []ItemManutencao{{"X", 20, 10, 0}}}); err == nil {
		t.Fatal("ultimo_km > km_atual deveria falhar")
	}
	if _, err := AnalisarJSON([]byte("{quebrado")); err == nil {
		t.Fatal("JSON quebrado deveria falhar")
	}
}

func TestMoeda(t *testing.T) {
	if moeda(2170) != "R$ 2.170,00" || moeda(80) != "R$ 80,00" {
		t.Fatalf("moeda: %s %s", moeda(2170), moeda(80))
	}
}

func TestGraficoContemItens(t *testing.T) {
	svg := GraficoSVG(RelatorioDemo())
	for _, nome := range []string{"Correia dentada", "Óleo do motor", "#ff2d3f"} {
		if !strings.Contains(svg, nome) {
			t.Fatalf("gráfico sem %q", nome)
		}
	}
}
