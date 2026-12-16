package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLegibilidadeSimplesVsBurocratica(t *testing.T) {
	simples, _, _, _ := legibilidade("A reunião é terça. Traga documento. Chegue cedo.")
	burocratica, _, _, _ := legibilidade("Mediante o supracitado procedimento, outrossim, hodiernamente efetuar-se-á a realização da verificação documental anteriormente solicitada.")
	if simples <= burocratica {
		t.Fatalf("simples %.1f deveria superar burocrática %.1f", simples, burocratica)
	}
	if nivelLeitura(80) == nivelLeitura(10) {
		t.Fatal("níveis deveriam diferir")
	}
}

func TestContraste(t *testing.T) {
	razao, err := razaoContraste("#ffffff", "#000000")
	if err != nil || razao < 20.9 || razao > 21.1 {
		t.Fatalf("branco/preto = %.2f, err=%v", razao, err)
	}
	razao, _ = razaoContraste("#facc15", "#ffffff")
	if razao >= 4.5 {
		t.Fatalf("amarelo/branco %.2f deveria reprovar no AA", razao)
	}
	if _, err := razaoContraste("azul", "#fff"); err == nil {
		t.Fatal("cor inválida deveria errar")
	}
}

func TestLegendaRapida(t *testing.T) {
	cues, rapidas, _ := analisarLegenda(demoEntrada().Legenda)
	if cues != 3 || rapidas != 1 {
		t.Fatalf("cues=%d rapidas=%d, esperado 3/1", cues, rapidas)
	}
}

func TestAuditoriaDemo(t *testing.T) {
	rel := auditar(demoEntrada())
	if len(rel.Checklist) != 9 {
		t.Fatalf("checklist com %d itens, esperado 9", len(rel.Checklist))
	}
	estados := map[string]string{}
	for _, item := range rel.Checklist {
		estados[item.Item] = item.Estado
	}
	if estados["Links descritivos"] != "falha" {
		t.Error("clique aqui deveria falhar")
	}
	if estados["Descrição de imagens"] != "falha" {
		t.Error("imagem sem alt deveria falhar")
	}
	if estados["Contraste de cores"] != "falha" {
		t.Error("amarelo no branco deveria falhar")
	}
	if estados["Hierarquia de títulos"] != "ok" {
		t.Error("títulos 1,2,2,3 deveriam passar")
	}
	if rel.Score <= 0 || rel.Score >= 100 {
		t.Errorf("score %d fora do esperado para a demo", rel.Score)
	}
	if len(rel.Jargoes) == 0 {
		t.Error("jargões utilizar/realizar deveriam aparecer")
	}
}

func TestTitulosComSalto(t *testing.T) {
	rel := auditar(Entrada{Texto: "Oi.", Titulos: []int{1, 3}})
	for _, item := range rel.Checklist {
		if item.Item == "Hierarquia de títulos" && item.Estado != "falha" {
			t.Fatal("salto H1->H3 deveria falhar")
		}
	}
}

func TestMascaraSegredo(t *testing.T) {
	if strings.Contains(mascarar("token: abc123 público"), "abc123") {
		t.Fatal("segredo vazou")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if demoTexto() != demoTexto() || graficoSVG() != graficoSVG() {
		t.Fatal("demo/gráfico deveriam ser determinísticos")
	}
	if !strings.Contains(demoTexto(), "Score de acessibilidade") {
		t.Fatal("demo sem score")
	}
}

func TestServidor(t *testing.T) {
	servidor := httptest.NewServer(manipulador())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["agente"] != "ara227" || health["porta"] != float64(2270) {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, _ = http.Get(servidor.URL + "/")
	corpo := make([]byte, 65536)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	if !strings.Contains(string(corpo[:n]), "Checklist WCAG") {
		t.Fatal("página sem checklist")
	}

	resp, err = http.Post(servidor.URL+"/api/auditar", "application/json",
		strings.NewReader(`{"texto":"Clique aqui para utilizar o formulário."}`))
	if err != nil {
		t.Fatal(err)
	}
	var rel Relatorio
	json.NewDecoder(resp.Body).Decode(&rel)
	resp.Body.Close()
	if rel.Palavras == 0 || len(rel.Checklist) != 9 {
		t.Fatalf("POST inesperado: %+v", rel)
	}
}
