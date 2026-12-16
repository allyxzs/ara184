package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ItemManutencao é um serviço recorrente do carro, controlado por km.
type ItemManutencao struct {
	Nome          string  `json:"nome"`
	UltimoKm      int     `json:"ultimo_km"`
	IntervaloKm   int     `json:"intervalo_km"`
	CustoEstimado float64 `json:"custo_estimado"`
}

// Entrada é o JSON de entrada: veículo, odômetro, itens e sinais observados.
type Entrada struct {
	Veiculo    string           `json:"veiculo"`
	KmAtual    int              `json:"km_atual"`
	Referencia string           `json:"referencia"`
	Itens      []ItemManutencao `json:"itens"`
	Sinais     []string         `json:"sinais"`
}

// ItemAvaliado traz o diagnóstico de um item: vencimento, folga e status.
type ItemAvaliado struct {
	Nome          string  `json:"nome"`
	VenceKm       int     `json:"vence_km"`
	FaltamKm      int     `json:"faltam_km"` // negativo = já passou
	UsoPct        float64 `json:"uso_pct"`   // % do intervalo já rodado
	Status        string  `json:"status"`    // vencido | proximo | ok
	CustoEstimado float64 `json:"custo_estimado"`
}

// Alerta traduz um sinal observado em gravidade e ação recomendada.
type Alerta struct {
	Sinal     string `json:"sinal"`
	Sistema   string `json:"sistema"`
	Gravidade string `json:"gravidade"` // pare | urgente | agendar | observar
	Acao      string `json:"acao"`
}

// Relatorio é o resultado completo da análise.
type Relatorio struct {
	Veiculo      string         `json:"veiculo"`
	KmAtual      int            `json:"km_atual"`
	Referencia   string         `json:"referencia"`
	Saude        int            `json:"saude"` // 0–100
	Itens        []ItemAvaliado `json:"itens"`
	Alertas      []Alerta       `json:"alertas"`
	Vencidos     int            `json:"vencidos"`
	Proximos     int            `json:"proximos"`
	CustoUrgente float64        `json:"custo_urgente"` // vencidos + próximos
	ProximaParada string        `json:"proxima_parada"`
}

// LimiarProximoKm: abaixo disso o item entra em "próximo".
const LimiarProximoKm = 1500

func AvaliarItem(kmAtual int, it ItemManutencao) ItemAvaliado {
	vence := it.UltimoKm + it.IntervaloKm
	faltam := vence - kmAtual
	uso := 0.0
	if it.IntervaloKm > 0 {
		uso = float64(kmAtual-it.UltimoKm) / float64(it.IntervaloKm) * 100
	}
	status := "ok"
	switch {
	case faltam <= 0:
		status = "vencido"
	case faltam <= LimiarProximoKm:
		status = "proximo"
	}
	return ItemAvaliado{Nome: it.Nome, VenceKm: vence, FaltamKm: faltam,
		UsoPct: arred1(uso), Status: status, CustoEstimado: it.CustoEstimado}
}

func arred1(v float64) float64 { return float64(int(v*10+0.5)) / 10 }

// catalogoSinais: palavra-chave → sistema, gravidade, ação. Ordem = prioridade.
var catalogoSinais = []struct {
	chaves    []string
	sistema   string
	gravidade string
	acao      string
}{
	{[]string{"freio macio", "pedal de freio", "freio falhando", "sem freio"}, "Freios", "pare",
		"Não rode: pedal macio pode ser ar ou vazamento no circuito hidráulico. Guincho/reboque e oficina antes de qualquer trajeto."},
	{[]string{"temperatura", "superaquec", "fervendo", "vapor do capô"}, "Arrefecimento", "pare",
		"Pare em local seguro, desligue o motor e não abra a tampa do reservatório quente. Superaquecimento funde o motor em minutos."},
	{[]string{"luz do óleo", "pressão do óleo", "óleo acesa"}, "Lubrificação", "pare",
		"Desligue o motor já: sem pressão de óleo, o motor se destrói rodando. Confira o nível só depois de parado e frio."},
	{[]string{"fumaça azul", "fumaca azul"}, "Motor", "urgente",
		"Fumaça azul = queimando óleo (anéis/retentores). Agende diagnóstico de compressão e monitore o nível a cada abastecimento."},
	{[]string{"fumaça branca", "fumaca branca"}, "Motor", "urgente",
		"Fumaça branca densa e contínua sugere líquido de arrefecimento na combustão (junta do cabeçote). Oficina nesta semana."},
	{[]string{"fumaça preta", "fumaca preta"}, "Injeção", "agendar",
		"Fumaça preta = mistura rica (bico, sensor ou filtro). Consome mais e suja catalisador; agende revisão da injeção."},
	{[]string{"partida lenta", "não pega", "nao pega", "bateria"}, "Elétrica/partida", "agendar",
		"Teste bateria (12,4–12,7 V em repouso) e alternador (13,8–14,4 V ligado). Terminais sulfatados imitam bateria morta."},
	{[]string{"vibração no volante", "vibracao", "trepidação", "trepidacao"}, "Rodas/suspensão", "agendar",
		"Vibração que cresce com a velocidade: balanceamento/pneu deformado. Em frenagem: disco empenado. Confira torque das porcas."},
	{[]string{"barulho ao virar", "estalo ao virar", "homocinética", "homocinetica"}, "Transmissão", "agendar",
		"Estalos em curva fechada apontam junta homocinética; coifa rasgada acelera o fim. Troque antes de travar a roda."},
	{[]string{"puxando para", "puxa para"}, "Alinhamento/freios", "agendar",
		"Carro puxando: pressão dos pneus primeiro, depois alinhamento e pinça de freio travando (roda esquenta mais que as outras)."},
	{[]string{"cheiro de gasolina", "cheiro de combustível", "vazamento"}, "Combustível", "urgente",
		"Cheiro forte de combustível é risco de incêndio: não fume, ventile e procure vazamento em mangueiras/bicos hoje."},
	{[]string{"luz da injeção", "check engine", "luz amarela do motor"}, "Injeção/eletrônica", "agendar",
		"Leia os códigos com scanner OBD2 antes de trocar peças; anote o código (ex.: P0300) e se a luz pisca — piscando, reduza o ritmo."},
	{[]string{"ar-condicionado fraco", "ar fraco"}, "Climatização", "observar",
		"Ar fraco costuma ser filtro de cabine sujo ou carga baixa por microvazamento. Comece pelo filtro, que é barato."},
	{[]string{"pneu careca", "sulco", "twi"}, "Pneus", "urgente",
		"Sulco abaixo de 1,6 mm (marca TWI) é ilegal e perigoso na chuva. Troque o par do mesmo eixo e faça alinhamento."},
}

func DiagnosticarSinal(sinal string) Alerta {
	baixo := strings.ToLower(sinal)
	for _, c := range catalogoSinais {
		for _, k := range c.chaves {
			if strings.Contains(baixo, k) {
				return Alerta{Sinal: sinal, Sistema: c.sistema, Gravidade: c.gravidade, Acao: c.acao}
			}
		}
	}
	return Alerta{Sinal: sinal, Sistema: "Não catalogado", Gravidade: "observar",
		Acao: "Sinal fora do catálogo: anote quando acontece (frio/quente, velocidade, curva) e leve a anotação à oficina — padrão ajuda mais que palpite."}
}

var pesoGravidade = map[string]int{"pare": 25, "urgente": 12, "agendar": 5, "observar": 2}

func Analisar(e Entrada) (Relatorio, error) {
	if e.KmAtual < 0 {
		return Relatorio{}, fmt.Errorf("km_atual não pode ser negativo")
	}
	if len(e.Itens) == 0 {
		return Relatorio{}, fmt.Errorf("informe ao menos um item de manutenção")
	}
	r := Relatorio{Veiculo: e.Veiculo, KmAtual: e.KmAtual, Referencia: e.Referencia}
	if r.Veiculo == "" {
		r.Veiculo = "Veículo sem nome"
	}
	saude := 100
	for _, it := range e.Itens {
		if it.IntervaloKm <= 0 {
			return Relatorio{}, fmt.Errorf("item %q: intervalo_km deve ser positivo", it.Nome)
		}
		if it.UltimoKm > e.KmAtual {
			return Relatorio{}, fmt.Errorf("item %q: ultimo_km (%d) maior que km_atual (%d)", it.Nome, it.UltimoKm, e.KmAtual)
		}
		av := AvaliarItem(e.KmAtual, it)
		switch av.Status {
		case "vencido":
			r.Vencidos++
			r.CustoUrgente += av.CustoEstimado
			excesso := -av.FaltamKm
			pen := 10 + excesso/1000
			if pen > 22 {
				pen = 22
			}
			saude -= pen
		case "proximo":
			r.Proximos++
			r.CustoUrgente += av.CustoEstimado
			saude -= 4
		}
		r.Itens = append(r.Itens, av)
	}
	// Mais urgente primeiro: menor folga no topo.
	sort.SliceStable(r.Itens, func(i, j int) bool { return r.Itens[i].FaltamKm < r.Itens[j].FaltamKm })
	for _, s := range e.Sinais {
		if strings.TrimSpace(s) == "" {
			continue
		}
		a := DiagnosticarSinal(s)
		saude -= pesoGravidade[a.Gravidade]
		r.Alertas = append(r.Alertas, a)
	}
	if r.Alertas == nil {
		r.Alertas = []Alerta{}
	}
	if saude < 0 {
		saude = 0
	}
	r.Saude = saude
	if len(r.Itens) > 0 {
		p := r.Itens[0]
		if p.FaltamKm <= 0 {
			r.ProximaParada = fmt.Sprintf("%s já venceu há %d km — é a primeira parada.", p.Nome, -p.FaltamKm)
		} else {
			r.ProximaParada = fmt.Sprintf("%s vence em %d km (aos %d km).", p.Nome, p.FaltamKm, p.VenceKm)
		}
	}
	return r, nil
}

func AnalisarJSON(dados []byte) (Relatorio, error) {
	var e Entrada
	if err := json.Unmarshal(dados, &e); err != nil {
		return Relatorio{}, fmt.Errorf("JSON inválido: %w", err)
	}
	return Analisar(e)
}

func moeda(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	partes := strings.Split(s, ".")
	inteiro := partes[0]
	var grupos []string
	for len(inteiro) > 3 {
		grupos = append([]string{inteiro[len(inteiro)-3:]}, grupos...)
		inteiro = inteiro[:len(inteiro)-3]
	}
	grupos = append([]string{inteiro}, grupos...)
	return "R$ " + strings.Join(grupos, ".") + "," + partes[1]
}

func rotuloStatus(s string) string {
	switch s {
	case "vencido":
		return "VENCIDO"
	case "proximo":
		return "PRÓXIMO"
	default:
		return "OK"
	}
}

func (r Relatorio) Texto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 184 · Carro sem Mistério — %s\n", r.Veiculo)
	fmt.Fprintf(&b, "Odômetro: %d km · referência %s · saúde do carro: %d/100\n\n", r.KmAtual, r.Referencia, r.Saude)
	b.WriteString("Manutenção (mais urgente primeiro):\n")
	for _, it := range r.Itens {
		folga := fmt.Sprintf("faltam %d km", it.FaltamKm)
		if it.FaltamKm <= 0 {
			folga = fmt.Sprintf("venceu há %d km", -it.FaltamKm)
		}
		fmt.Fprintf(&b, "  [%-7s] %-22s vence aos %6d km · %-18s · uso %.1f%% · ~%s\n",
			rotuloStatus(it.Status), it.Nome, it.VenceKm, folga, it.UsoPct, moeda(it.CustoEstimado))
	}
	if len(r.Alertas) > 0 {
		b.WriteString("\nSinais de alerta:\n")
		for _, a := range r.Alertas {
			fmt.Fprintf(&b, "  (%s · %s) %s\n      → %s\n", strings.ToUpper(a.Gravidade), a.Sistema, a.Sinal, a.Acao)
		}
	}
	fmt.Fprintf(&b, "\nResumo: %d vencido(s), %d próximo(s) · custo estimado do urgente: %s\n",
		r.Vencidos, r.Proximos, moeda(r.CustoUrgente))
	fmt.Fprintf(&b, "Próxima parada: %s\n", r.ProximaParada)
	b.WriteString("Nota: intervalos e custos são estimativas de planejamento — confira o manual do seu carro; sinal \"pare\" é pare de verdade.\n")
	return b.String()
}
