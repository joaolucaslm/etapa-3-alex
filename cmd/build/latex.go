package main

import (
	"fmt"
	"strings"

	"analise-lexica/internal/alfabeto"
	"analise-lexica/internal/automato"
	"analise-lexica/internal/blocos"
	"analise-lexica/internal/gramatica"
	"analise-lexica/internal/lexico"
	"analise-lexica/internal/reconhecedor"
)

// Cadeias usadas nos exemplos detalhados do relatório.
const (
	cadeiaAceita       = "LIGAR LUZ SALA E DESLIGAR TV QUARTO"
	cadeiaRejeitada    = "LIGAR LUZ SALA E E DESLIGAR TV SALA"
	cadeiaBloco        = "ABRE ABRE LIGAR LUZ SALA FECHA FECHA"
	cadeiaBlocoInvalid = "ABRE ABRE LIGAR LUZ SALA FECHA"
)

// figurasEtapa2 devolve o diagrama do AFD.
func figurasEtapa2() ([]figura, error) {
	return []figura{{"automato", reconhecedor.AFD().DOT()}}, nil
}

// gerarFragmentos grava em relatorio/gerado/ cada trecho do relatório que vem
// do programa.
func gerarFragmentos() error {
	m := reconhecedor.AFD()
	g := gramatica.Comandos()

	fragmentos := []struct {
		nome     string
		conteudo string
	}{
		{"numeros.tex", texNumeros(m, g)},
		{"sigma.tex", texSigma()},
		{"alfabeto.tex", texAlfabeto()},
		{"sigma_linha.tex", texSigmaLinha()},
		{"quintupla.tex", texQuintupla(m)},
		{"estados.tex", texEstados(m)},
		{"tabela_transicao.tex", texTabelaTransicao(m)},
		{"gramatica.tex", texGramatica(g)},
		{"gramatica_sem_epsilon.tex", texProducoes(g.SemEpsilon())},
		{"derivacao.tex", texDerivacao(g, cadeiaAceita)},
		{"expressao.tex", texExpressao()},
		{"correspondencia.tex", texCorrespondencia(m)},
		{"exemplos_validos.tex", texExemplos(true)},
		{"exemplos_invalidos.tex", texExemplos(false)},
		{"traco_aceita.tex", texTraco(cadeiaAceita, "tab:traco-aceita")},
		{"traco_rejeitada.tex", texTraco(cadeiaRejeitada, "tab:traco-rejeitada")},
		{"blocos_traco.tex", texTracoBlocos(cadeiaBloco, "tab:traco-blocos")},
		{"blocos_rejeitada.tex", texTracoBlocos(cadeiaBlocoInvalid, "tab:traco-blocos-rejeitada")},
	}
	for _, f := range fragmentos {
		cabecalho := "% Arquivo GERADO por 'go run ./cmd/build'. Não edite à mão.\n"
		if err := escrever(f.nome, cabecalho+f.conteudo); err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Auxiliares de formatação

var escapeTeX = strings.NewReplacer(
	`\`, `\textbackslash{}`, `{`, `\{`, `}`, `\}`, `$`, `\$`, `&`, `\&`,
	`#`, `\#`, `^`, `\^{}`, `_`, `\_`, `%`, `\%`, `~`, `\~{}`,
	`'`, `\textquotesingle{}`, `"`, `\textquotedbl{}`,
)

// tex escapa texto comum. Caracteres como ε, ∈ e δ são tratados por
// \DeclareUnicodeCharacter no preâmbulo do relatório.
func tex(s string) string { return escapeTeX.Replace(s) }

// sym formata um símbolo terminal.
func sym(s alfabeto.Simbolo) string { return `\texttt{` + tex(string(s)) + `}` }

// est formata um estado em modo matemático: q0 → q_0, qerro → q_{\mathrm{erro}}.
func est(q automato.Estado) string {
	nome := strings.TrimPrefix(string(q), "q")
	if len(nome) == 1 {
		return "q_" + nome
	}
	return `q_{\mathrm{` + nome + `}}`
}

// cadeiaTeX mostra uma entrada da bateria. A cadeia vazia vira ε e, quando há
// espaços "irregulares", cada espaço é mostrado como ␣.
func cadeiaTeX(entrada string) string {
	if entrada == "" {
		return `$\varepsilon$ (texto vazio)`
	}
	if entrada != strings.Join(strings.Fields(entrada), " ") {
		return `\texttt{` + strings.ReplaceAll(tex(entrada), " ", `\textvisiblespace{}`) + `}`
	}
	return `\texttt{` + tex(entrada) + `}`
}

func listaSimbolos(s []alfabeto.Simbolo) string {
	partes := make([]string, len(s))
	for i, a := range s {
		partes[i] = sym(a)
	}
	return strings.Join(partes, ", ")
}

func listaEstados(qs []automato.Estado) string {
	partes := make([]string, len(qs))
	for i, q := range qs {
		partes[i] = est(q)
	}
	return strings.Join(partes, ", ")
}

func simbolosDe(entrada string, sigma []alfabeto.Simbolo) []alfabeto.Simbolo {
	cadeia, err := lexico.Analisar(entrada, sigma)
	if err != nil {
		panic(err) // as cadeias de exemplo são fixas e válidas lexicamente
	}
	return cadeia
}

// ---------------------------------------------------------------------------
// Fragmentos

func texNumeros(m *automato.AFD, g gramatica.Gramatica) string {
	validas, invalidas := 0, 0
	for _, c := range reconhecedor.Bateria {
		if c.EsperaAceitar() {
			validas++
		} else {
			invalidas++
		}
	}
	var b strings.Builder
	macro := func(nome string, valor int) { fmt.Fprintf(&b, "\\newcommand{\\%s}{%d}\n", nome, valor) }
	macro("NumSimbolos", len(m.Alfabeto))
	macro("NumEstados", len(m.Estados))
	macro("NumProducoes", len(g.Producoes))
	macro("NumCasos", len(reconhecedor.Bateria))
	macro("NumValidas", validas)
	macro("NumInvalidas", invalidas)
	return b.String()
}

var plural = map[alfabeto.Classe]string{
	alfabeto.Acao: "ações", alfabeto.Dispositivo: "dispositivos",
	alfabeto.Local: "locais", alfabeto.Conector: "conector",
}

func texSigma() string {
	classes := []alfabeto.Classe{alfabeto.Acao, alfabeto.Dispositivo, alfabeto.Local, alfabeto.Conector}
	var b strings.Builder
	b.WriteString("\\begin{align*}\n")
	for i, c := range classes {
		inicio, fim := `  &\phantom{\{\,}`, `,`
		if i == 0 {
			inicio = `\Sigma = \{\, &`
		}
		if i == len(classes)-1 {
			fim = `\,\}`
		}
		fmt.Fprintf(&b, "%s%s%s && \\text{(%s)}", inicio, listaSimbolos(alfabeto.DaClasse(c)), fim, plural[c])
		if i < len(classes)-1 {
			b.WriteString(`\\`)
		}
		b.WriteString("\n")
	}
	b.WriteString("\\end{align*}\n")
	return b.String()
}

func texAlfabeto() string {
	var b strings.Builder
	b.WriteString("\\begin{tabular}{lll}\n\\toprule\nSímbolo & Classe & Significado \\\\\n\\midrule\n")
	for _, d := range alfabeto.Definicoes() {
		fmt.Fprintf(&b, "%s & %s & %s \\\\\n", sym(d.Simbolo), tex(string(d.Classe)), tex(d.Significado))
	}
	b.WriteString("\\bottomrule\n\\end{tabular}\n")
	return b.String()
}

func texSigmaLinha() string {
	var b strings.Builder
	extras := alfabeto.DefinicoesExtras()
	var simbolos []alfabeto.Simbolo
	for _, d := range extras {
		simbolos = append(simbolos, d.Simbolo)
	}
	fmt.Fprintf(&b, "\\[\n  \\Sigma' = \\Sigma \\cup \\{%s\\}, \\qquad |\\Sigma'| = %d\n\\]\n",
		listaSimbolos(simbolos), len(alfabeto.SigmaLinha()))
	b.WriteString("onde\n\\begin{itemize}\n")
	for _, d := range extras {
		fmt.Fprintf(&b, "  \\item %s: %s;\n", sym(d.Simbolo), tex(d.Significado))
	}
	b.WriteString("\\end{itemize}\n")
	return b.String()
}

func texQuintupla(m *automato.AFD) string {
	var b strings.Builder
	b.WriteString("\\begin{align*}\n")
	fmt.Fprintf(&b, "Q &= \\{%s\\} && \\text{(estados)}\\\\\n", listaEstados(m.Estados))
	fmt.Fprintf(&b, "\\Sigma &= \\text{alfabeto da Seção~\\ref{sec:alfabeto}}, \\ |\\Sigma| = %d && \\text{(alfabeto)}\\\\\n", len(m.Alfabeto))
	b.WriteString("\\delta &: Q \\times \\Sigma \\to Q && \\text{(transição, Tabela~\\ref{tab:transicao})}\\\\\n")
	fmt.Fprintf(&b, "%s &\\in Q && \\text{(estado inicial)}\\\\\n", est(m.Inicial))
	fmt.Fprintf(&b, "F &= \\{%s\\} \\subseteq Q && \\text{(estados finais)}\n", listaEstados(m.EstadosFinais()))
	b.WriteString("\\end{align*}\n")
	return b.String()
}

func texEstados(m *automato.AFD) string {
	var b strings.Builder
	b.WriteString("\\begin{tabular}{llp{7.2cm}}\n\\toprule\nEstado & Significado & O que espera ler \\\\\n\\midrule\n")
	for _, q := range m.Estados {
		espera := tex(automato.Espera(q))
		if q == m.Erro {
			espera = "nada: é uma armadilha, nenhuma cadeia é aceita a partir dele"
		}
		fmt.Fprintf(&b, "$%s$ & %s & %s \\\\\n", est(q), tex(automato.Significado(q)), espera)
	}
	b.WriteString("\\bottomrule\n\\end{tabular}\n")
	return b.String()
}

func texTabelaTransicao(m *automato.AFD) string {
	var b strings.Builder
	b.WriteString("\\resizebox{\\textwidth}{!}{%\n")
	fmt.Fprintf(&b, "\\begin{tabular}{l|%s}\n\\toprule\n$\\delta$", strings.Repeat("c", len(m.Alfabeto)))
	for _, a := range m.Alfabeto {
		fmt.Fprintf(&b, " & %s", sym(a))
	}
	b.WriteString(" \\\\\n\\midrule\n")
	for _, q := range m.Estados {
		rotulo := est(q)
		if m.EhFinal(q) {
			rotulo = "*" + rotulo
		}
		if q == m.Inicial {
			rotulo = `\rightarrow ` + rotulo
		}
		fmt.Fprintf(&b, "$%s$", rotulo)
		for _, a := range m.Alfabeto {
			p := m.Transicao(q, a)
			if p == m.Erro {
				fmt.Fprintf(&b, " & \\textcolor{gray}{$%s$}", est(p))
			} else {
				fmt.Fprintf(&b, " & $\\mathbf{%s}$", est(p))
			}
		}
		b.WriteString(" \\\\\n")
	}
	b.WriteString("\\bottomrule\n\\end{tabular}}\n")
	return b.String()
}

// ladoDireitoTeX formata o lado direito de uma produção.
func ladoDireitoTeX(p gramatica.Producao) string {
	if p.EhEpsilon() {
		return `\varepsilon`
	}
	s := sym(p.Terminal)
	if p.Direita != "" {
		s += `\,` + p.Direita
	}
	return s
}

// texProducoes escreve as produções em um align*, com no máximo quatro
// alternativas por linha.
func texProducoes(g gramatica.Gramatica) string {
	var b strings.Builder
	b.WriteString("\\begin{align*}\n")
	for i, v := range g.Variaveis {
		var alts []string
		for _, p := range g.ProducoesDe(v) {
			alts = append(alts, ladoDireitoTeX(p))
		}
		for j := 0; j < len(alts); j += 4 {
			fim := min(j+4, len(alts))
			trecho := strings.Join(alts[j:fim], ` \mid `)
			if j == 0 {
				fmt.Fprintf(&b, "%s &\\rightarrow %s", v, trecho)
			} else {
				fmt.Fprintf(&b, "  &\\phantom{\\rightarrow}\\mid %s", trecho)
			}
			if fim < len(alts) || i < len(g.Variaveis)-1 {
				b.WriteString(` \\`)
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("\\end{align*}\n")
	return b.String()
}

func texGramatica(g gramatica.Gramatica) string {
	var b strings.Builder
	b.WriteString("\\[\n  G = (V, \\Sigma, P, S)\\quad\\text{com}\\quad ")
	fmt.Fprintf(&b, "V = \\{%s\\},\\quad \\text{variável inicial } %s,\n\\]\n", strings.Join(g.Variaveis, ", "), g.Inicial)
	fmt.Fprintf(&b, "$\\Sigma$ como na Seção~\\ref{sec:alfabeto} e $P$ formado pelas %d produções abaixo:\n", len(g.Producoes))
	b.WriteString(texProducoes(g))
	return b.String()
}

// formaTeX formata uma forma sentencial: variáveis em itálico, terminais em
// fonte monoespaçada.
func formaTeX(forma string, variaveis []string) string {
	if forma == "ε" {
		return `\varepsilon`
	}
	var partes []string
	for _, tok := range strings.Fields(forma) {
		ehVariavel := false
		for _, v := range variaveis {
			if tok == v {
				ehVariavel = true
			}
		}
		if ehVariavel {
			partes = append(partes, tok)
		} else {
			partes = append(partes, sym(alfabeto.Simbolo(tok)))
		}
	}
	return strings.Join(partes, `\;`)
}

func texDerivacao(g gramatica.Gramatica, entrada string) string {
	passos, ok := g.Derivar(simbolosDe(entrada, alfabeto.Sigma()))
	if !ok {
		panic("a cadeia de exemplo deveria ser derivável: " + entrada)
	}
	var b strings.Builder
	b.WriteString("\\begin{align*}\n")
	for i, p := range passos {
		inicio := "  "
		if i == 0 {
			inicio = g.Inicial + " "
		}
		fmt.Fprintf(&b, "%s&\\Rightarrow %s && (%s \\rightarrow %s)", inicio,
			formaTeX(p.Forma, g.Variaveis), p.Producao.Esquerda, ladoDireitoTeX(p.Producao))
		if i < len(passos)-1 {
			b.WriteString(` \\`)
		}
		b.WriteString("\n")
	}
	b.WriteString("\\end{align*}\n")
	return b.String()
}

func texExpressao() string {
	uniao := func(c alfabeto.Classe) string {
		partes := make([]string, 0)
		for _, a := range alfabeto.DaClasse(c) {
			partes = append(partes, sym(a))
		}
		return "(" + strings.Join(partes, " + ") + ")"
	}
	return "\\begin{align*}\n" +
		"L &= K\\,(" + sym(alfabeto.E) + "\\,K)^{*}, \\quad\\text{onde}\\\\\n" +
		"K &= " + uniao(alfabeto.Acao) + "\\\\\n" +
		"  &\\phantom{=}\\;\\cdot " + uniao(alfabeto.Dispositivo) + "\\\\\n" +
		"  &\\phantom{=}\\;\\cdot " + uniao(alfabeto.Local) + "\n" +
		"\\end{align*}\n"
}

func texCorrespondencia(m *automato.AFD) string {
	var b strings.Builder
	b.WriteString("\\begin{tabular}{lcl}\n\\toprule\nNo AFD $M$ & & Na gramática $G$ \\\\\n\\midrule\n")
	for _, c := range gramatica.Correspondencias(m, gramatica.VariavelDoEstado) {
		var esquerda string
		if c.Final {
			esquerda = fmt.Sprintf("$%s \\in F$", est(c.Transicao.Atual))
		} else {
			esquerda = fmt.Sprintf("$\\delta(%s, %s) = %s$", est(c.Transicao.Atual), sym(c.Transicao.Lido), est(c.Transicao.Proximo))
		}
		fmt.Fprintf(&b, "%s & $\\longleftrightarrow$ & $%s \\rightarrow %s$ \\\\\n",
			esquerda, c.Producao.Esquerda, ladoDireitoTeX(c.Producao))
	}
	b.WriteString("\\bottomrule\n\\end{tabular}\n")
	return b.String()
}

func texExemplos(validas bool) string {
	var b strings.Builder
	// Cabeçalho com legenda na primeira página e "(continuação)" nas seguintes.
	cabecalho := func(colunas, legenda, rotulo, titulos string) {
		b.WriteString("\\begin{longtable}{" + colunas + "}\n")
		b.WriteString("\\caption{" + legenda + "}\\label{" + rotulo + "}\\\\\n")
		b.WriteString("\\toprule\n" + titulos + " \\\\\n\\midrule\n\\endfirsthead\n")
		b.WriteString("\\caption[]{(continuação)}\\\\\n")
		b.WriteString("\\toprule\n" + titulos + " \\\\\n\\midrule\n\\endhead\n")
	}
	const p = `>{\raggedright\arraybackslash}p`
	if validas {
		cabecalho("r"+p+"{8.9cm}"+p+"{5.2cm}",
			"Cadeias válidas da bateria (todas ACEITAS pelo programa).", "tab:validas",
			`\# & Cadeia & Observação`)
	} else {
		cabecalho("r"+p+"{4.3cm}"+p+"{3.1cm}"+p+"{6.4cm}",
			"Cadeias inválidas da bateria e o motivo da rejeição informado pelo programa.", "tab:invalidas",
			`\# & Cadeia & Caso & Motivo da rejeição (gerado pelo programa)`)
	}
	for _, e := range reconhecedor.ExecutarBateria() {
		if e.Caso.EsperaAceitar() != validas {
			continue
		}
		if validas {
			fmt.Fprintf(&b, "%d & %s & %s \\\\\n", e.Numero, cadeiaTeX(e.Caso.Entrada), tex(e.Caso.Descricao))
		} else {
			fmt.Fprintf(&b, "%d & %s & %s & %s \\\\\n", e.Numero, cadeiaTeX(e.Caso.Entrada),
				tex(e.Caso.Descricao), tex(e.Resultado.Motivo))
		}
	}
	b.WriteString("\\bottomrule\n\\end{longtable}\n")
	return b.String()
}

func texTraco(entrada, rotulo string) string {
	r := reconhecedor.Analisar(entrada)
	var b strings.Builder
	b.WriteString("\\begin{table}[htbp]\n\\centering\n")
	fmt.Fprintf(&b, "\\caption{Traço de execução do AFD para \\texttt{%s}.}\\label{%s}\n", tex(entrada), rotulo)
	b.WriteString("\\begin{tabular}{cccc}\n\\toprule\nPasso & Estado atual & Símbolo lido & Próximo estado \\\\\n\\midrule\n")
	for i, p := range r.Passos {
		fmt.Fprintf(&b, "%d & $%s$ & %s & $%s$ \\\\\n", i+1, est(p.Atual), sym(p.Lido), est(p.Proximo))
	}
	b.WriteString("\\bottomrule\n\\end{tabular}\n\n\\smallskip\n")
	fmt.Fprintf(&b, "\\parbox{0.9\\textwidth}{\\small Estado alcançado: $%s$. Resultado: \\textbf{%s}. Motivo: %s.}\n",
		est(r.EstadoFinal), reconhecedor.Veredito(r.Aceita), tex(r.Motivo))
	b.WriteString("\\end{table}\n")
	return b.String()
}

func texTracoBlocos(entrada, rotulo string) string {
	r := blocos.Reconhecer(simbolosDe(entrada, alfabeto.SigmaLinha()))
	var b strings.Builder
	b.WriteString("\\begin{table}[htbp]\n\\centering\n")
	fmt.Fprintf(&b, "\\caption{Reconhecimento com pilha de \\texttt{%s}.}\\label{%s}\n", tex(entrada), rotulo)
	b.WriteString("\\begin{tabular}{clll}\n\\toprule\nPasso & Símbolo lido & Ação & Pilha (topo à direita) \\\\\n\\midrule\n")
	for i, p := range r.Passos {
		fmt.Fprintf(&b, "%d & %s & %s & \\texttt{%s} \\\\\n", i+1, sym(p.Lido), tex(p.Acao), tex(blocos.PilhaTexto(p.Pilha)))
	}
	b.WriteString("\\bottomrule\n\\end{tabular}\n\n\\smallskip\n")
	fmt.Fprintf(&b, "\\parbox{0.9\\textwidth}{\\small Resultado: \\textbf{%s}. Motivo: %s.}\n",
		reconhecedor.Veredito(r.Aceita), tex(r.Motivo))
	b.WriteString("\\end{table}\n")
	return b.String()
}
