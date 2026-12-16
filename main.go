package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	args := os.Args[1:]
	cmd := "ajuda"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara227 1.0.0")
	case "demo":
		fmt.Print(demoTexto())
	case "grafico":
		svg := graficoSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "auditar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara227 auditar <arquivo.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		saida, _ := json.MarshalIndent(auditar(entrada), "", "  ")
		fmt.Println(string(saida))
	case "serve":
		fmt.Printf("ARA 227 em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), manipulador()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("ARA 227 — Acessibilidade na Comunicação\nUso:\n  ara227 demo\n  ara227 auditar <arquivo.json>\n  ara227 grafico [saida.svg]\n  ara227 serve   (127.0.0.1:2270)\n  ara227 --version")
	}
}
