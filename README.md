<p align="center"><img src="assets/demo.gif" alt="ARA 227 em ação" width="880"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo ARA 227" width="96"></p>

# ARA 227 — Acessibilidade na Comunicação

> **Se a mensagem não chega a todo mundo, ela não foi comunicada.**

Legendas, descrição de imagem e linguagem simples: audita um comunicado
antes de publicar, com checklist inspirado nas WCAG e medidor de
legibilidade em português. **Local e privado**, Go só com a biblioteca
padrão. A própria página pratica o que prega: preto de alto contraste com
amarelo, foco visível e texto grande.

![Print da interface](assets/print.png)

## O que confere (9 itens)

- **Linguagem simples**: índice de Flesch adaptado ao português, com nível
  de leitura; frases acima de 25 palavras sinalizadas.
- **Jargão burocrático** com troca simples sugerida ("utilizar → usar").
- **Links descritivos**: reprova "clique aqui" / "saiba mais".
- **Caixa alta** em excesso (cansa e confunde leitores de tela).
- **Descrição de imagens**: texto alternativo presente em cada imagem.
- **Legendas SRT/VTT**: ritmo de leitura (≤20 caracteres/segundo) e linhas
  de até 42 caracteres.
- **Contraste de cores**: razão WCAG de cada par frente/fundo (AA 4.5:1,
  AAA 7:1).
- **Hierarquia de títulos**: sem saltos de nível (H1 → H3 reprova).
- Segredos no texto (senha/token) são **mascarados** na saída.

## Demo (saída real, determinística e offline)

```
ARA 227 — Acessibilidade na Comunicação · demo (dados fictícios, offline)
Legibilidade: 78.7/100 · muito fácil (ensino fundamental) · 33 palavras em 3 frases (11.0 por frase)
Legendas: 3 cues, 1 rápido(s) demais
Contraste texto principal: 21.00:1 · AA=true AAA=true
Contraste aviso amarelo: 1.53:1 · AA=false AAA=false
[✓] Linguagem simples — legibilidade 78.7 (muito fácil (ensino fundamental))
[✓] Frases curtas — nenhuma frase acima de 25 palavras
[!] Sem jargão burocrático — realizar → fazer; utilizar → usar
[✗] Links descritivos — evite "clique aqui"/"saiba mais"; descreva o destino
[✓] Sem grito em caixa alta — caixa alta só onde faz sentido
[✗] Descrição de imagens — 1 de 2 imagem(ns) sem texto alternativo
[!] Legendas do vídeo — 3 cues; 1 rápido(s) demais (>20 car/s), 1 linha(s) >42 caracteres
[✗] Contraste de cores — pior razão 1.53:1, abaixo dos 4.5:1 do AA
[✓] Hierarquia de títulos — níveis em ordem, sem saltos
Score de acessibilidade da comunicação: 55/100
```

## Checklist em gráfico

![Gráfico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara227 demo
./bin/ara227 auditar exemplo/comunicado-exemplo.json
./bin/ara227 grafico assets/grafico.svg
./bin/ara227 serve        # http://127.0.0.1:2270
make check                # vet + testes + gráfico byte a byte
```

## API local (127.0.0.1:2270)

- `GET /api/health` → `{"ok": true, "agente": "ara227", "porta": 2270}`
- `GET /api/demo` → demo + relatório
- `POST /api/auditar` com `{"texto": "...", "legenda_srt": "...", "imagens": [...], "cores": [...], "titulos": [1,2]}`

## Testes

8 testes (go test): legibilidade simples × burocrática, contraste
(21:1 e reprovação AA), legenda rápida, checklist da demo, salto de
títulos, mascaramento, determinismo e servidor HTTP.

## Privacidade e ressalva

Nada sai da máquina. O checklist é **inspirado nas WCAG** e ajuda a revisar
a comunicação, mas **não é certificação de conformidade** — acessibilidade
de verdade também pede teste com pessoas com deficiência.

## Licença

MIT © 2026 allyxzs
