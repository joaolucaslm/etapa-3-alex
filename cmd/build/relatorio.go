package main

import (
	"fmt"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/joaolucaslm/etapa-3-alex/internal/analisador"
	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
	"github.com/joaolucaslm/etapa-3-alex/internal/semantico"
	"github.com/joaolucaslm/etapa-3-alex/internal/sintatico"
)

// Arquivos de especificação copiados para o apêndice do relatório.
const (
	arquivoLex    = "internal/sintatico/lexico.l"
	arquivoYacc   = "internal/sintatico/sintatico.y"
	arquivoOutput = "internal/sintatico/sintatico.output"
)

// Exemplos usados em destaque no relatório.
const (
	exemploCompleto   = "validos/01_termostato.alex"
	exemploEscopos    = "validos/03_escopos.alex"
	exemploExpressoes = "validos/04_expressoes.alex"
	exemploRecuperado = "invalidos/02_sintatico.alex"
	entradaRastreio   = "{ { LIGAR LUZ SALA; } }"
)

// Estados do autômato LALR mostrados no relatório: o escopo global, o estado
// de recuperação, a abertura de bloco e o interior de um bloco.
var estadosEmDestaque = []int{2, 4, 17, 31}

// Trechos curtos que disparam cada regra; a mensagem mostrada no relatório é
// a que o analisador produz para eles.
var trechoDaRegra = map[diagnostico.Codigo]string{
	diagnostico.L1:  "inteiro x = 1 @;",
	diagnostico.L2:  "inteiro x = 30graus;",
	diagnostico.L3:  "inteiro x = 99999999999999999999;",
	diagnostico.L4:  "logico c = a && b;",
	diagnostico.SIN: "inteiro x = ;",
	diagnostico.S1:  "inteiro x = y + 1;",
	diagnostico.S2:  "inteiro x; logico x;",
	diagnostico.S3:  "inteiro x = verdadeiro;",
	diagnostico.S4:  "se (1) { }",
	diagnostico.A1:  "inteiro x = 1;",
}

func gerarSaidaDosTestes() error {
	if err := verificarCodigo(); err != nil {
		return err
	}
	// Mesma saída de "go run ./cmd/analisador testar", gerada no próprio
	// processo (a CLI chama esta mesma função).
	var b strings.Builder
	b.WriteString("Programas de exemplo (mesmos casos usados em go test e no relatório)\n\n")
	if !analisador.EscreverCasos(&b) {
		return fmt.Errorf("a bateria de exemplos encontrou divergências:\n%s", b.String())
	}
	return escrever("testar.txt", "$ go run ./cmd/analisador testar\n"+b.String())
}

func gerarFiguras() ([]figura, error) {
	r, err := analisarExemplo(exemploCompleto)
	if err != nil {
		return nil, err
	}
	return []figura{{"arvore", ast.DOT(r.Arvore)}}, nil
}

func analisarExemplo(arquivo string) (analisador.Resultado, error) {
	fonte, err := analisador.LerExemplo(arquivo)
	if err != nil {
		return analisador.Resultado{}, err
	}
	return analisador.Analisar("exemplos/"+arquivo, fonte), nil
}

func gerarFragmentos() error {
	tex := []struct {
		nome     string
		conteudo func() (string, error)
	}{
		{"numeros.tex", texNumerosE3},
		{"tokens.tex", ok(texTokensE3)},
		{"gramatica.tex", ok(texGramaticaE3)},
		{"recuperacao.tex", ok(texRecuperacaoE3)},
		{"regras_lexicas.tex", func() (string, error) { return texRegrasE3(diagnostico.Lexica), nil }},
		{"regras_semanticas.tex", func() (string, error) { return texRegrasE3(diagnostico.Semantica), nil }},
		{"tipos.tex", ok(texTiposE3)},
		{"rastreio.tex", ok(texRastreioE3)},
		{"casos.tex", ok(texCasosE3)},
	}
	for _, f := range tex {
		conteudo, err := f.conteudo()
		if err != nil {
			return err
		}
		if err := escrever(f.nome, "% Arquivo GERADO por 'go run ./cmd/build'. Não edite à mão.\n"+conteudo); err != nil {
			return err
		}
	}

	// Saídas do analisador, incluídas como texto literal (Verbatim).
	textos := map[string]func() (string, error){
		"saida_completa.txt": func() (string, error) {
			r, err := analisarExemplo(exemploCompleto)
			var b strings.Builder
			b.WriteString("$ go run ./cmd/analisador exemplos/" + exemploCompleto + "\n")
			analisador.Escrever(&b, r)
			return b.String(), err
		},
		"escopos.txt": func() (string, error) {
			r, err := analisarExemplo(exemploEscopos)
			var b strings.Builder
			b.WriteString("=== 2. ÁRVORE SINTÁTICA ===\n")
			analisador.EscreverArvore(&b, r)
			b.WriteString("=== 3. TABELA DE SÍMBOLOS ===\n")
			analisador.EscreverTabela(&b, r)
			return strings.TrimRight(b.String(), "\n") + "\n", err
		},
		"expressoes.txt": func() (string, error) {
			r, err := analisarExemplo(exemploExpressoes)
			var b strings.Builder
			analisador.EscreverArvore(&b, r)
			return strings.TrimRight(b.String(), "\n") + "\n", err
		},
		"arvore_recuperada.txt": func() (string, error) {
			r, err := analisarExemplo(exemploRecuperado)
			var b strings.Builder
			analisador.EscreverArvore(&b, r)
			return strings.TrimRight(b.String(), "\n") + "\n", err
		},
		"estados_lalr.txt": texEstadosLALR,
		"lexico.l":         copiar(arquivoLex),
		"sintatico.y":      copiar(arquivoYacc),
	}
	for _, c := range analisador.Casos {
		base := strings.TrimSuffix(path.Base(c.Arquivo), ".alex")
		pasta := path.Dir(c.Arquivo)
		arquivo := c.Arquivo
		textos["fonte_"+pasta+"_"+base+".txt"] = func() (string, error) { return analisador.LerExemplo(arquivo) }
		if !c.Valido() || len(c.Esperados) > 0 {
			textos["erros_"+pasta+"_"+base+".txt"] = func() (string, error) {
				r, err := analisarExemplo(arquivo)
				var b strings.Builder
				analisador.EscreverDiagnosticos(&b, r)
				b.WriteString("\n" + analisador.ResumoResultado(r) + "\n")
				return b.String(), err
			}
		}
	}
	for _, nome := range slices.Sorted(maps.Keys(textos)) {
		conteudo, err := textos[nome]()
		if err != nil {
			return err
		}
		if err := escrever(nome, conteudo); err != nil {
			return err
		}
	}
	return nil
}

func ok(f func() string) func() (string, error) { return func() (string, error) { return f(), nil } }

func copiar(arquivo string) func() (string, error) {
	return func() (string, error) {
		dados, err := os.ReadFile(arquivo)
		return strings.ReplaceAll(string(dados), "\r\n", "\n"), err
	}
}

// ---------------------------------------------------------------------------
// Formatação de símbolos da gramática

// simboloTeX formata um símbolo da gramática: não terminais como ⟨nome⟩,
// terminais fixos em fonte monoespaçada e classes de tokens em sans-serif.
func simboloTeX(s string) string {
	if s == sintatico.TokenErro {
		return `\textbf{error}`
	}
	if info, ok := sintatico.InfoPorNome(s); ok {
		if info.Fixo() {
			return `\tm{` + tex(info.Simbolo) + `}`
		}
		return `\tc{` + tex(info.Simbolo) + `}`
	}
	return `\nt{` + tex(s) + `}`
}

func direitaTeX(p sintatico.Producao) string {
	if len(p.Direita) == 0 {
		return `$\varepsilon$`
	}
	partes := make([]string, len(p.Direita))
	for i, s := range p.Direita {
		partes[i] = simboloTeX(s)
	}
	return strings.Join(partes, `\ `)
}

// ---------------------------------------------------------------------------
// Fragmentos

func texNumerosE3() (string, error) {
	g := sintatico.Gramatica()
	saida, err := os.ReadFile(arquivoOutput)
	if err != nil {
		return "", err
	}
	conflitos := regexp.MustCompile(`(\d+) shift/reduce, (\d+) reduce/reduce conflicts reported`).FindStringSubmatch(string(saida))
	if conflitos == nil {
		return "", fmt.Errorf("não encontrei a contagem de conflitos em %s", arquivoOutput)
	}
	validos := 0
	for _, c := range analisador.Casos {
		if c.Valido() {
			validos++
		}
	}
	passos, _ := sintatico.Rastrear(entradaRastreio)
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		return "", err
	}
	versao := func(modulo string) (string, error) {
		m := regexp.MustCompile(regexp.QuoteMeta(modulo) + ` (v\S+)`).FindSubmatch(gomod)
		if m == nil {
			return "", fmt.Errorf("go.mod não fixa a versão de %s", modulo)
		}
		return string(m[1]), nil
	}
	golex, err := versao("modernc.org/golex")
	if err != nil {
		return "", err
	}
	tools, err := versao("golang.org/x/tools")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	macro := func(nome string, valor any) { fmt.Fprintf(&b, "\\newcommand{\\%s}{%v}\n", nome, valor) }
	macro("VersaoGolex", golex)
	macro("VersaoTools", tools)
	macro("NumTokens", len(sintatico.InfoTokens))
	macro("NumNaoTerminais", len(g.NaoTerminais))
	macro("NumProducoes", len(g.Linguagem()))
	macro("NumRecuperacao", len(g.Recuperacoes()))
	macro("NumRegrasParser", len(g.Producoes))
	macro("NumEstadosLALR", sintatico.NumEstadosLALR())
	macro("NumConflitosSR", conflitos[1])
	macro("NumConflitosRR", conflitos[2])
	macro("NumExemplos", len(analisador.Casos))
	macro("NumValidos", validos)
	macro("NumInvalidos", len(analisador.Casos)-validos)
	macro("NumPassosRastreio", len(passos))
	macro("EntradaRastreio", `\texttt{`+tex(entradaRastreio)+`}`)
	return b.String(), nil
}

func texTokensE3() string {
	var b strings.Builder
	b.WriteString("\\begin{longtable}{lll>{\\raggedright\\arraybackslash}p{5.2cm}}\n")
	b.WriteString("\\caption{Tokens da linguagem e padrões em \\texttt{lexico.l}.}\\label{tab:tokens}\\\\\n")
	cab := "\\toprule\nToken (nome no \\texttt{.y}) & Categoria & Na GLC & Padrão (expressão regular) \\\\\n\\midrule\n"
	b.WriteString(cab + "\\endfirsthead\n\\caption[]{(continuação)}\\\\\n" + cab + "\\endhead\n")
	for _, i := range sintatico.InfoTokens {
		padrao := `\texttt{` + tex(i.Padrao) + `}`
		if i.Codigo == sintatico.FIM {
			padrao = `\texttt{\textbackslash 0} (fim da entrada)`
		}
		fmt.Fprintf(&b, "\\texttt{%s} & %s & %s & %s \\\\\n", tex(i.Nome), tex(string(i.Categoria)), simboloTeX(i.Nome), padrao)
	}
	b.WriteString("\\bottomrule\n\\end{longtable}\n")
	return b.String()
}

func texGramaticaE3() string {
	g := sintatico.Gramatica()
	var b strings.Builder
	var v, sigma []string
	for _, a := range g.NaoTerminais {
		v = append(v, simboloTeX(a))
	}
	for _, t := range g.Terminais {
		sigma = append(sigma, simboloTeX(t))
	}
	fmt.Fprintf(&b, "\\[\n  G = (V, \\Sigma, P, %s)\n\\]\n", simboloTeX(g.Inicial))
	b.WriteString("\\begin{description}\n")
	fmt.Fprintf(&b, "  \\item[$V$] (%d não terminais) $=\\{$ %s $\\}$;\n", len(v), strings.Join(v, ", "))
	fmt.Fprintf(&b, "  \\item[$\\Sigma$] (%d terminais) $=\\{$ %s $\\}$;\n", len(sigma), strings.Join(sigma, ", "))
	fmt.Fprintf(&b, "  \\item[$P$] as %d produções da Tabela~\\ref{tab:glc};\n", len(g.Linguagem()))
	fmt.Fprintf(&b, "  \\item[$S$] o símbolo inicial %s.\n", simboloTeX(g.Inicial))
	b.WriteString("\\end{description}\n\n")

	b.WriteString("\\begin{longtable}{r@{\\quad}r@{\\;}c@{\\;}>{\\raggedright\\arraybackslash}p{10cm}}\n")
	b.WriteString("\\caption{Produções $P$ da gramática, lidas de \\texttt{sintatico.y}. O número é o da regra no parser gerado (o mesmo das reduções no rastreio da Seção~\\ref{sec:pilha}).}\\label{tab:glc}\\\\\n")
	cab := "\\toprule\nNº & & & \\\\\n\\midrule\n"
	b.WriteString(cab + "\\endfirsthead\n\\caption[]{(continuação)}\\\\\n" + cab + "\\endhead\n")
	ultima := ""
	for _, p := range g.Linguagem() {
		esquerda, seta := simboloTeX(p.Esquerda), `$\rightarrow$`
		if p.Esquerda == ultima {
			esquerda, seta = "", `$\mid$`
		} else if ultima != "" {
			b.WriteString("\\addlinespace[2pt]\n")
		}
		fmt.Fprintf(&b, "%d & %s & %s & %s \\\\\n", p.Numero, esquerda, seta, direitaTeX(p))
		ultima = p.Esquerda
	}
	b.WriteString("\\bottomrule\n\\end{longtable}\n")
	return b.String()
}

func texRecuperacaoE3() string {
	var b strings.Builder
	b.WriteString("\\begin{tabular}{r@{\\quad}r@{\\;}c@{\\;}l}\n\\toprule\nNº & & & \\\\\n\\midrule\n")
	for _, p := range sintatico.Gramatica().Recuperacoes() {
		fmt.Fprintf(&b, "%d & %s & $\\rightarrow$ & %s \\\\\n", p.Numero, simboloTeX(p.Esquerda), direitaTeX(p))
	}
	b.WriteString("\\bottomrule\n\\end{tabular}\n")
	return b.String()
}

// texRegrasE3 lista as regras de uma fase com um trecho de exemplo e a
// mensagem que o analisador produz para ele.
func texRegrasE3(fase diagnostico.Fase) string {
	var b strings.Builder
	b.WriteString("\\begin{longtable}{l>{\\raggedright\\arraybackslash}p{5.8cm}>{\\raggedright\\arraybackslash}p{6.9cm}}\n")
	cab := "\\toprule\nCódigo & Regra e trecho de exemplo & Mensagem produzida pelo analisador \\\\\n\\midrule\n"
	nome, rotulo := "léxica", "tab:regras-lexicas"
	if fase == diagnostico.Semantica {
		nome, rotulo = "semântica", "tab:regras-semanticas"
	}
	b.WriteString("\\caption{Regras da análise " + nome + " e mensagens geradas pelo programa.}\\label{" + rotulo + "}\\\\\n")
	b.WriteString(cab + "\\endfirsthead\n\\caption[]{(continuação)}\\\\\n" + cab + "\\endhead\n")
	for _, r := range diagnostico.Regras {
		if r.Fase != fase {
			continue
		}
		trecho := trechoDaRegra[r.Codigo]
		res := analisador.Analisar("exemplo", trecho)
		msg := "(nenhuma mensagem: verifique o trecho)"
		for _, d := range res.Diagnosticos {
			if d.Codigo == r.Codigo {
				msg = d.String()
				break
			}
		}
		codigo := `\textbf{` + string(r.Codigo) + `}`
		if r.Severidade == diagnostico.Aviso {
			codigo += ` (aviso)`
		}
		fmt.Fprintf(&b, "%s & %s.\\newline \\texttt{%s} & \\small %s \\\\\n", codigo, tex(r.Descricao), tex(trecho), tex(msg))
	}
	b.WriteString("\\bottomrule\n\\end{longtable}\n")
	return b.String()
}

func texTiposE3() string {
	var b strings.Builder
	b.WriteString("\\begin{tabular}{llll}\n\\toprule\nOperadores & Grupo & Operandos exigidos & Resultado \\\\\n\\midrule\n")
	for _, r := range semantico.RegrasOperadores {
		var ops []string
		for _, o := range r.Operadores {
			ops = append(ops, `\texttt{`+tex(o)+`}`)
		}
		grupo := r.Descricao
		if r.Unario {
			grupo += " (unário)"
		}
		operandos := strings.ReplaceAll(tex(r.OperandosTexto()), "×", `$\times$`)
		fmt.Fprintf(&b, "%s & %s & %s & \\texttt{%s} \\\\\n", strings.Join(ops, " "), tex(grupo), operandos, r.Resultado)
	}
	b.WriteString("\\bottomrule\n\\end{tabular}\n")
	return b.String()
}

func texRastreioE3() string {
	passos, aceita := sintatico.Rastrear(entradaRastreio)
	if !aceita {
		panic("a entrada do rastreio deveria ser aceita: " + entradaRastreio)
	}
	var b strings.Builder
	b.WriteString("{\\small\n\\begin{longtable}{r>{\\raggedright\\arraybackslash}p{2.8cm}>{\\raggedright\\arraybackslash}p{4.4cm}l>{\\raggedright\\arraybackslash}p{3.6cm}}\n")
	b.WriteString("\\caption{Execução do parser LALR (autômato com pilha) para " + `\texttt{` + tex(entradaRastreio) +
		"}. Topo da pilha à direita; a coluna ``Próximo'' fica vazia quando a ação não precisa consultar o token seguinte (redução padrão).}\\label{tab:rastreio}\\\\\n")
	cab := "\\toprule\nPasso & Pilha de estados & Pilha de símbolos & Próximo & Ação \\\\\n\\midrule\n"
	b.WriteString(cab + "\\endfirsthead\n\\caption[]{(continuação)}\\\\\n" + cab + "\\endhead\n")
	for i, p := range passos {
		acao := tex(p.Acao)
		acao = strings.ReplaceAll(acao, "→", `$\rightarrow$`)
		acao = strings.ReplaceAll(acao, "ε", `$\varepsilon$`)
		fmt.Fprintf(&b, "%d & \\texttt{%s} & \\texttt{%s} & \\texttt{%s} & %s \\\\\n",
			i+1, p.EstadosTexto(), tex(p.PilhaTexto()), tex(p.Lookahead), acao)
	}
	b.WriteString("\\bottomrule\n\\end{longtable}}\n")
	return b.String()
}

func texCasosE3() string {
	var b strings.Builder
	b.WriteString("\\begin{longtable}{r>{\\raggedright\\arraybackslash}p{4.6cm}>{\\raggedright\\arraybackslash}p{4.4cm}>{\\raggedright\\arraybackslash}p{4.6cm}}\n")
	b.WriteString("\\caption{Bateria de programas de exemplo. Os diagnósticos esperados (código e linha:coluna) são comparados, um a um e na ordem, com os obtidos.}\\label{tab:casos}\\\\\n")
	cab := "\\toprule\n\\# & Arquivo (\\texttt{exemplos/}) & O que exercita & Diagnósticos obtidos \\\\\n\\midrule\n"
	b.WriteString(cab + "\\endfirsthead\n\\caption[]{(continuação)}\\\\\n" + cab + "\\endhead\n")
	for _, e := range analisador.ExecutarCasos() {
		if !e.Confere {
			panic("caso divergente: " + e.Caso.Arquivo)
		}
		veredito := `\textbf{aceito}`
		if !e.Resultado.Aceito() {
			veredito = `\textbf{rejeitado}`
		}
		fmt.Fprintf(&b, "%d & \\texttt{%s} & %s & %s: %s \\\\\n", e.Numero, tex(e.Caso.Arquivo),
			tex(e.Caso.Descricao), veredito, tex(analisador.ListaEsperados(e.Obtidos)))
	}
	b.WriteString("\\bottomrule\n\\end{longtable}\n")
	return b.String()
}

// texEstadosLALR extrai de sintatico.output a descrição dos estados em destaque.
func texEstadosLALR() (string, error) {
	dados, err := os.ReadFile(arquivoOutput)
	if err != nil {
		return "", err
	}
	texto := strings.ReplaceAll(string(dados), "\r\n", "\n")
	var b strings.Builder
	for i, n := range estadosEmDestaque {
		inicio := strings.Index(texto, fmt.Sprintf("\nstate %d\n", n))
		if inicio < 0 {
			return "", fmt.Errorf("estado %d não encontrado em %s", n, arquivoOutput)
		}
		bloco := texto[inicio+1:]
		if fim := strings.Index(bloco[1:], "\nstate "); fim >= 0 {
			bloco = bloco[:fim+1]
		}
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(strings.TrimRight(bloco, "\n") + "\n")
	}
	return b.String(), nil
}

var escapeTeX = strings.NewReplacer(
	`\`, `\textbackslash{}`, `{`, `\{`, `}`, `\}`, `$`, `\$`, `&`, `\&`,
	`#`, `\#`, `^`, `\^{}`, `_`, `\_`, `%`, `\%`, `~`, `\~{}`,
	`'`, `\textquotesingle{}`, `"`, `\textquotedbl{}`,
)

// tex escapa texto comum para o LaTeX.
func tex(s string) string { return escapeTeX.Replace(s) }
