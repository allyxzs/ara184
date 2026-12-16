package main

import (
	"fmt"
	"net/http"
	"os"
)

const versao = "1.0.0"

func uso() {
	fmt.Fprintln(os.Stderr, `ARA 184 · Carro sem Mistério — manutenção básica e sinais de alerta

Uso:
  ara184 demo                       análise fictícia determinística
  ara184 analisar <arquivo.json>    analisa seu carro (veja exemplo/)
  ara184 grafico [saida.svg]        gráfico de uso dos intervalos
  ara184 serve                      painel em http://127.0.0.1:1840
  ara184 --version`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		os.Exit(2)
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Println("ara184 " + versao)
	case "demo":
		fmt.Print(RelatorioDemo().Texto())
	case "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara184 analisar <arquivo.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		rel, err := AnalisarJSON(dados)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Print(rel.Texto())
	case "grafico":
		saida := "assets/grafico.svg"
		if len(args) > 1 {
			saida = args[1]
		}
		if err := os.WriteFile(saida, []byte(GraficoSVG(RelatorioDemo())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", saida)
	case "serve":
		fmt.Println("ARA 184 · Carro sem Mistério em http://127.0.0.1:1840 (Ctrl+C para parar)")
		if err := http.ListenAndServe("127.0.0.1:1840", novoMux()); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		uso()
		os.Exit(2)
	}
}
