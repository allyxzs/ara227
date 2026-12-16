package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const porta = 2270

func pagina() string {
	rel := auditar(demoEntrada())
	var itens strings.Builder
	for _, item := range rel.Checklist {
		sinal := map[string]string{"ok": "✓", "atencao": "!", "falha": "✗"}[item.Estado]
		fmt.Fprintf(&itens, "<li class=\"%s\"><strong>[%s] %s</strong><span>%s</span></li>",
			item.Estado, sinal, item.Item, item.Detalhe)
	}
	return fmt.Sprintf(`<!doctype html><html lang="pt-BR"><head><meta charset="utf-8">
<title>ARA 227 — Acessibilidade na Comunicação</title><style>
body{margin:0;font-family:system-ui,sans-serif;background:#000;color:#fff}
main{max-width:1060px;margin:auto;padding:28px}
h1{font-size:42px;color:#facc15;margin:6px 0}.sub{color:#e5e5e5;font-size:18px}
.pilula{display:inline-block;border:2px solid #facc15;color:#facc15;border-radius:999px;padding:4px 14px;font-weight:700}
.grade{display:grid;grid-template-columns:1.2fr .8fr;gap:18px;margin-top:20px}
.cartao{border:2px solid #facc15;border-radius:20px;padding:20px;background:#0a0a0a}
ul.check{list-style:none;padding:0;margin:0}ul.check li{padding:10px 12px;border-radius:12px;margin:8px 0;background:#171717}
ul.check span{display:block;color:#d4d4d4;margin-top:2px}
li.ok strong{color:#4ade80}li.atencao strong{color:#facc15}li.falha strong{color:#f87171}
.medidor{height:26px;background:#262626;border:2px solid #facc15;border-radius:99px;overflow:hidden}
.medidor i{display:block;height:100%%;background:repeating-linear-gradient(45deg,#facc15 0 14px,#eab308 14px 28px)}
.grande{font-size:64px;font-weight:900;color:#facc15}
textarea{width:100%%;background:#000;color:#fff;border:2px solid #facc15;border-radius:14px;padding:12px;font-size:16px}
button{background:#facc15;color:#000;border:0;border-radius:999px;padding:13px 24px;font-weight:900;font-size:16px;cursor:pointer}
:focus-visible{outline:3px solid #fff;outline-offset:2px}
@media(max-width:760px){.grade{grid-template-columns:1fr}}
</style></head><body><main>
<span class="pilula">ARA 227 · local e privado · 127.0.0.1:2270</span>
<h1>Acessibilidade na Comunicação</h1>
<p class="sub">Legendas, descrição de imagem e linguagem simples — confira o comunicado antes de publicar. Esta página pratica o que prega: alto contraste, foco visível e texto grande.</p>
<div class="grade">
<section class="cartao"><h2>Checklist WCAG da comunicação (demo)</h2>
<ul class="check">%s</ul></section>
<section class="cartao"><h2>Medidor de legibilidade</h2>
<p><span class="grande" id="indice">%.1f</span> /100</p>
<div class="medidor" role="img" aria-label="Legibilidade da demo"><i id="barra" style="width:%.0f%%"></i></div>
<p id="nivel">%s</p>
<p>Score geral da demo: <strong>%d/100</strong></p>
<label for="texto"><strong>Auditar meu texto</strong></label>
<textarea id="texto" rows="5">Vamos utilizar o salão para realizar a reunião. Clique aqui.</textarea>
<p><button id="auditar">Auditar texto</button></p>
<pre id="saida" aria-live="polite"></pre></section>
</div>
<p class="sub">Checklist inspirado nas WCAG; não é certificação de conformidade.</p>
<script>
document.getElementById("auditar").addEventListener("click",async()=>{
 const r=await fetch("/api/auditar",{method:"POST",headers:{"Content-Type":"application/json"},
  body:JSON.stringify({texto:document.getElementById("texto").value})});
 const d=await r.json();
 document.getElementById("indice").textContent=d.legibilidade.toFixed(1);
 document.getElementById("barra").style.width=d.legibilidade+"%%";
 document.getElementById("nivel").textContent=d.nivel_leitura;
 document.getElementById("saida").textContent=d.checklist.map(i=>"["+i.estado+"] "+i.item+" — "+i.detalhe).join("\n")+"\nScore: "+d.score+"/100";
});
</script></main></body></html>`, itens.String(), rel.Legibilidade, rel.Legibilidade,
		rel.NivelLeitura, rel.Score)
}

func manipulador() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara227","porta":%d}`, porta)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(map[string]any{"texto": demoTexto(), "relatorio": auditar(demoEntrada())})
	})
	mux.HandleFunc("/api/auditar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"erro":"use POST"}`, http.StatusMethodNotAllowed)
			return
		}
		var entrada Entrada
		if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"erro": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(auditar(entrada))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina())
	})
	return mux
}
