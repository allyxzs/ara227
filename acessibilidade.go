// ARA 227 — Acessibilidade na Comunicação.
// Legendas, descrição de imagem e linguagem simples: auditoria local de um
// comunicado (texto, legenda SRT/VTT, imagens, cores e títulos) com
// checklist inspirado nas WCAG e medidor de legibilidade em português.
package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Imagem struct {
	Src string `json:"src"`
	Alt string `json:"alt"`
}

type CorPar struct {
	Nome   string `json:"nome"`
	Frente string `json:"frente"`
	Fundo  string `json:"fundo"`
}

type Entrada struct {
	Texto   string   `json:"texto"`
	Legenda string   `json:"legenda_srt"`
	Imagens []Imagem `json:"imagens"`
	Cores   []CorPar `json:"cores"`
	Titulos []int    `json:"titulos"`
}

type ItemChecklist struct {
	Item    string `json:"item"`
	Estado  string `json:"estado"` // ok, atencao, falha
	Detalhe string `json:"detalhe"`
}

type Relatorio struct {
	Legibilidade   float64         `json:"legibilidade"`
	NivelLeitura   string          `json:"nivel_leitura"`
	Palavras       int             `json:"palavras"`
	Frases         int             `json:"frases"`
	PalavrasFrase  float64         `json:"palavras_por_frase"`
	FrasesLongas   int             `json:"frases_longas"`
	Jargoes        []string        `json:"jargoes"`
	Checklist      []ItemChecklist `json:"checklist"`
	LegendaCues    int             `json:"legenda_cues"`
	LegendaRapidas int             `json:"legenda_rapidas"`
	Contrastes     []Contraste     `json:"contrastes"`
	Score          int             `json:"score"`
	TextoMascarado string          `json:"texto_mascarado"`
}

type Contraste struct {
	Nome  string  `json:"nome"`
	Razao float64 `json:"razao"`
	AA    bool    `json:"aa_texto_normal"`
	AAA   bool    `json:"aaa_texto_normal"`
}

var jargoesConhecidos = map[string]string{
	"utilizar": "usar", "realizar": "fazer", "efetuar": "fazer",
	"mediante": "com/por", "outrossim": "também", "destarte": "assim",
	"hodiernamente": "hoje", "supracitado": "citado acima",
	"anteriormente": "antes", "posteriormente": "depois",
	"aproximadamente": "cerca de", "solicitar": "pedir",
	"informar": "avisar/contar", "verificar": "conferir",
	"encaminhar": "enviar", "procedimento": "passo a passo",
}

var segredoRe = regexp.MustCompile(`(?i)\b(senha|token|segredo|api[_-]?key)\s*[:=]\s*\S+`)

func mascarar(texto string) string {
	return segredoRe.ReplaceAllString(texto, "$1: ••••")
}

// silabas aproxima sílabas contando grupos de vogais (pt-BR).
func silabas(palavra string) int {
	vogais := "aeiouáéíóúâêôãõàü"
	grupos, dentro := 0, false
	for _, r := range strings.ToLower(palavra) {
		if strings.ContainsRune(vogais, r) {
			if !dentro {
				grupos++
			}
			dentro = true
		} else {
			dentro = false
		}
	}
	if grupos == 0 {
		return 1
	}
	return grupos
}

func legibilidade(texto string) (indice float64, palavras, frases, longas int) {
	campos := strings.Fields(texto)
	palavras = len(campos)
	if palavras == 0 {
		return 0, 0, 0, 0
	}
	totalSilabas := 0
	for _, p := range campos {
		totalSilabas += silabas(strings.Trim(p, ".,;:!?()\"'"))
	}
	partes := regexp.MustCompile(`[.!?]+`).Split(texto, -1)
	for _, parte := range partes {
		n := len(strings.Fields(parte))
		if n > 0 {
			frases++
			if n > 25 {
				longas++
			}
		}
	}
	if frases == 0 {
		frases = 1
	}
	// Flesch adaptado ao português (Martins et al.).
	indice = 248.835 - 1.015*float64(palavras)/float64(frases) - 84.6*float64(totalSilabas)/float64(palavras)
	if indice > 100 {
		indice = 100
	}
	if indice < 0 {
		indice = 0
	}
	return math.Round(indice*10) / 10, palavras, frases, longas
}

func nivelLeitura(indice float64) string {
	switch {
	case indice >= 75:
		return "muito fácil (ensino fundamental)"
	case indice >= 50:
		return "fácil (ensino médio)"
	case indice >= 25:
		return "difícil (ensino superior)"
	default:
		return "muito difícil (especialistas)"
	}
}

func luminancia(hex string) (float64, error) {
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return 0, fmt.Errorf("cor inválida: %s", hex)
	}
	canal := func(s string) float64 {
		v, _ := strconv.ParseInt(s, 16, 32)
		c := float64(v) / 255.0
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*canal(hex[0:2]) + 0.7152*canal(hex[2:4]) + 0.0722*canal(hex[4:6]), nil
}

func razaoContraste(frente, fundo string) (float64, error) {
	l1, err := luminancia(frente)
	if err != nil {
		return 0, err
	}
	l2, err := luminancia(fundo)
	if err != nil {
		return 0, err
	}
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return math.Round((l1+0.05)/(l2+0.05)*100) / 100, nil
}

var tempoRe = regexp.MustCompile(`(\d{2}):(\d{2}):(\d{2})[,.](\d{3})\s*-->\s*(\d{2}):(\d{2}):(\d{2})[,.](\d{3})`)

func segundos(h, m, s, ms string) float64 {
	hi, _ := strconv.Atoi(h)
	mi, _ := strconv.Atoi(m)
	si, _ := strconv.Atoi(s)
	msi, _ := strconv.Atoi(ms)
	return float64(hi*3600+mi*60+si) + float64(msi)/1000
}

// analisarLegenda conta cues e os rápidos demais (>20 caracteres/segundo).
func analisarLegenda(legenda string) (cues, rapidas int, linhasLongas int) {
	blocos := regexp.MustCompile(`\n\s*\n`).Split(strings.ReplaceAll(legenda, "\r\n", "\n"), -1)
	for _, bloco := range blocos {
		m := tempoRe.FindStringSubmatch(bloco)
		if m == nil {
			continue
		}
		cues++
		duracao := segundos(m[5], m[6], m[7], m[8]) - segundos(m[1], m[2], m[3], m[4])
		linhas := strings.Split(strings.TrimSpace(bloco), "\n")
		texto := ""
		for _, linha := range linhas {
			if tempoRe.MatchString(linha) || regexp.MustCompile(`^\d+$`).MatchString(strings.TrimSpace(linha)) {
				continue
			}
			if len([]rune(linha)) > 42 {
				linhasLongas++
			}
			texto += linha
		}
		if duracao > 0 && float64(len([]rune(texto)))/duracao > 20 {
			rapidas++
		}
	}
	return
}

func auditar(e Entrada) Relatorio {
	indice, palavras, frases, longas := legibilidade(e.Texto)
	rel := Relatorio{
		Legibilidade: indice, NivelLeitura: nivelLeitura(indice),
		Palavras: palavras, Frases: frases, FrasesLongas: longas,
		Jargoes: []string{}, Checklist: []ItemChecklist{}, Contrastes: []Contraste{},
		TextoMascarado: mascarar(e.Texto),
	}
	if frases > 0 {
		rel.PalavrasFrase = math.Round(float64(palavras)/float64(frases)*10) / 10
	}
	baixo := strings.ToLower(e.Texto)
	for jargao, simples := range jargoesConhecidos {
		if strings.Contains(baixo, jargao) {
			rel.Jargoes = append(rel.Jargoes, fmt.Sprintf("%s → %s", jargao, simples))
		}
	}
	sort.Strings(rel.Jargoes)

	add := func(item, estado, detalhe string) {
		rel.Checklist = append(rel.Checklist, ItemChecklist{item, estado, detalhe})
	}
	// Linguagem simples (WCAG 3.1 — legível)
	if indice >= 50 {
		add("Linguagem simples", "ok", fmt.Sprintf("legibilidade %.1f (%s)", indice, rel.NivelLeitura))
	} else {
		add("Linguagem simples", "falha", fmt.Sprintf("legibilidade %.1f (%s); encurte frases e troque jargões", indice, rel.NivelLeitura))
	}
	if longas == 0 {
		add("Frases curtas", "ok", "nenhuma frase acima de 25 palavras")
	} else {
		add("Frases curtas", "atencao", fmt.Sprintf("%d frase(s) acima de 25 palavras", longas))
	}
	if len(rel.Jargoes) == 0 {
		add("Sem jargão burocrático", "ok", "nenhum termo da lista encontrado")
	} else {
		add("Sem jargão burocrático", "atencao", strings.Join(rel.Jargoes, "; "))
	}
	// Links descritivos (WCAG 2.4.4)
	if strings.Contains(baixo, "clique aqui") || strings.Contains(baixo, "saiba mais") {
		add("Links descritivos", "falha", "evite \"clique aqui\"/\"saiba mais\"; descreva o destino")
	} else {
		add("Links descritivos", "ok", "nenhum \"clique aqui\" encontrado")
	}
	// Caixa alta (leitura por leitores de tela e dislexia)
	letras, maiusculas := 0, 0
	for _, r := range e.Texto {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			letras++
			if r >= 'A' && r <= 'Z' {
				maiusculas++
			}
		}
	}
	if letras > 40 && float64(maiusculas)/float64(letras) > 0.3 {
		add("Sem grito em caixa alta", "atencao", "trechos longos em CAIXA ALTA cansam e confundem leitores de tela")
	} else {
		add("Sem grito em caixa alta", "ok", "caixa alta só onde faz sentido")
	}
	// Texto alternativo (WCAG 1.1.1)
	semAlt := 0
	for _, img := range e.Imagens {
		if strings.TrimSpace(img.Alt) == "" {
			semAlt++
		}
	}
	switch {
	case len(e.Imagens) == 0:
		add("Descrição de imagens", "atencao", "nenhuma imagem informada para conferir")
	case semAlt == 0:
		add("Descrição de imagens", "ok", fmt.Sprintf("%d imagem(ns) com texto alternativo", len(e.Imagens)))
	default:
		add("Descrição de imagens", "falha", fmt.Sprintf("%d de %d imagem(ns) sem texto alternativo", semAlt, len(e.Imagens)))
	}
	// Legendas (WCAG 1.2.2)
	cues, rapidas, linhasLongas := analisarLegenda(e.Legenda)
	rel.LegendaCues, rel.LegendaRapidas = cues, rapidas
	switch {
	case cues == 0:
		add("Legendas do vídeo", "atencao", "nenhuma legenda SRT/VTT informada")
	case rapidas > 0 || linhasLongas > 0:
		add("Legendas do vídeo", "atencao", fmt.Sprintf("%d cues; %d rápido(s) demais (>20 car/s), %d linha(s) >42 caracteres", cues, rapidas, linhasLongas))
	default:
		add("Legendas do vídeo", "ok", fmt.Sprintf("%d cues em ritmo de leitura confortável", cues))
	}
	// Contraste (WCAG 1.4.3)
	piorContraste := math.Inf(1)
	for _, par := range e.Cores {
		razao, err := razaoContraste(par.Frente, par.Fundo)
		if err != nil {
			continue
		}
		rel.Contrastes = append(rel.Contrastes, Contraste{par.Nome, razao, razao >= 4.5, razao >= 7})
		if razao < piorContraste {
			piorContraste = razao
		}
	}
	switch {
	case len(rel.Contrastes) == 0:
		add("Contraste de cores", "atencao", "nenhum par frente/fundo informado")
	case piorContraste >= 4.5:
		add("Contraste de cores", "ok", fmt.Sprintf("pior razão %.2f:1 (AA pede 4.5:1)", piorContraste))
	default:
		add("Contraste de cores", "falha", fmt.Sprintf("pior razão %.2f:1, abaixo dos 4.5:1 do AA", piorContraste))
	}
	// Hierarquia de títulos (WCAG 1.3.1 / 2.4.6)
	pulo := false
	for i := 1; i < len(e.Titulos); i++ {
		if e.Titulos[i] > e.Titulos[i-1]+1 {
			pulo = true
		}
	}
	switch {
	case len(e.Titulos) == 0:
		add("Hierarquia de títulos", "atencao", "níveis de título não informados")
	case pulo:
		add("Hierarquia de títulos", "falha", "há salto de nível (ex.: H1 direto para H3)")
	default:
		add("Hierarquia de títulos", "ok", "níveis em ordem, sem saltos")
	}

	pontos := 0
	for _, item := range rel.Checklist {
		switch item.Estado {
		case "ok":
			pontos += 2
		case "atencao":
			pontos += 1
		}
	}
	rel.Score = pontos * 100 / (2 * len(rel.Checklist))
	return rel
}

func demoEntrada() Entrada {
	return Entrada{
		Texto: "A reunião do bairro será na terça, às 19h, no salão da escola. " +
			"Vamos utilizar o salão para realizar a votação do orçamento. " +
			"Clique aqui para ver a pauta completa e os documentos.",
		Legenda: "1\n00:00:01,000 --> 00:00:04,000\nBem-vindas e bem-vindos à reunião.\n\n" +
			"2\n00:00:04,500 --> 00:00:06,000\nHoje votamos o orçamento do bairro inteiro, sem exceção.\n\n" +
			"3\n00:00:06,500 --> 00:00:10,000\nTragam documento com foto.\n",
		Imagens: []Imagem{
			{Src: "salao.jpg", Alt: "Salão da escola com cadeiras em círculo"},
			{Src: "mapa.png", Alt: ""},
		},
		Cores: []CorPar{
			{Nome: "texto principal", Frente: "#ffffff", Fundo: "#000000"},
			{Nome: "aviso amarelo", Frente: "#facc15", Fundo: "#ffffff"},
		},
		Titulos: []int{1, 2, 2, 3},
	}
}

func demoTexto() string {
	rel := auditar(demoEntrada())
	linhas := []string{
		"ARA 227 — Acessibilidade na Comunicação · demo (dados fictícios, offline)",
		fmt.Sprintf("Legibilidade: %.1f/100 · %s · %d palavras em %d frases (%.1f por frase)",
			rel.Legibilidade, rel.NivelLeitura, rel.Palavras, rel.Frases, rel.PalavrasFrase),
		fmt.Sprintf("Legendas: %d cues, %d rápido(s) demais", rel.LegendaCues, rel.LegendaRapidas),
	}
	for _, c := range rel.Contrastes {
		linhas = append(linhas, fmt.Sprintf("Contraste %s: %.2f:1 · AA=%v AAA=%v", c.Nome, c.Razao, c.AA, c.AAA))
	}
	for _, item := range rel.Checklist {
		sinal := map[string]string{"ok": "✓", "atencao": "!", "falha": "✗"}[item.Estado]
		linhas = append(linhas, fmt.Sprintf("[%s] %s — %s", sinal, item.Item, item.Detalhe))
	}
	linhas = append(linhas, fmt.Sprintf("Score de acessibilidade da comunicação: %d/100", rel.Score))
	return strings.Join(linhas, "\n") + "\n"
}

func graficoSVG() string {
	rel := auditar(demoEntrada())
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"920\" height=\"430\" viewBox=\"0 0 920 430\">\n")
	b.WriteString("<rect width=\"920\" height=\"430\" fill=\"#000000\"/>\n")
	b.WriteString("<text x=\"36\" y=\"50\" font-family=\"sans-serif\" font-size=\"25\" font-weight=\"bold\" fill=\"#facc15\">Acessibilidade na Comunicação — checklist</text>\n")
	y := 92
	cores := map[string]string{"ok": "#4ade80", "atencao": "#facc15", "falha": "#f87171"}
	for _, item := range rel.Checklist {
		largura := map[string]float64{"ok": 420, "atencao": 260, "falha": 120}[item.Estado]
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" fill=\"#ffffff\">%s</text>\n", y+16, item.Item)
		fmt.Fprintf(&b, "<rect x=\"330\" y=\"%d\" width=\"%.0f\" height=\"18\" rx=\"9\" fill=\"%s\"/>\n", y, largura, cores[item.Estado])
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#facc15\">%s</text>\n", 342+largura, y+15, item.Estado)
		y += 34
	}
	fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#facc15\">Score %d/100 · legibilidade %.1f · legenda, descrição e linguagem simples.</text>\n</svg>\n",
		y+16, rel.Score, rel.Legibilidade)
	return b.String()
}
