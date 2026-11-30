package analisador

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
	"github.com/joaolucaslm/etapa-3-alex/internal/semantico"
)

// Escrever imprime o relatório completo de uma análise: tokens, árvore
// sintática, tabela de símbolos, erros e avisos e o resultado final.
func Escrever(w io.Writer, r Resultado) {
	fmt.Fprintf(w, "Arquivo: %s (%s)\n\n", r.Arquivo, plural(len(linhasDe(r.Fonte)), "linha", "linhas"))

	titulo(w, fmt.Sprintf("1. TOKENS (análise léxica: %s)", plural(len(r.Tokens), "token", "tokens")))
	EscreverTokens(w, r)

	subtitulo := "anotada com os tipos calculados pela análise semântica"
	if !r.SemanticaExecutada() {
		subtitulo = "sem tipos: a análise semântica não rodou"
	}
	titulo(w, "2. ÁRVORE SINTÁTICA ("+subtitulo+")")
	EscreverArvore(w, r)

	cab := "3. TABELA DE SÍMBOLOS"
	if r.Tabela != nil {
		cab += fmt.Sprintf(" (%s em %s)", plural(len(r.Tabela.Simbolos), "símbolo", "símbolos"),
			plural(len(r.Tabela.Escopos), "escopo", "escopos"))
	}
	titulo(w, cab)
	EscreverTabela(w, r)

	titulo(w, fmt.Sprintf("4. ERROS E AVISOS (%s, %s)",
		plural(r.Diagnosticos.Erros(), "erro", "erros"), plural(r.Diagnosticos.Avisos(), "aviso", "avisos")))
	EscreverDiagnosticos(w, r)

	fmt.Fprintln(w)
	fmt.Fprintln(w, ResumoResultado(r))
}

func titulo(w io.Writer, s string) {
	fmt.Fprintf(w, "=== %s ===\n", s)
}

// EscreverTokens imprime a tabela de tokens.
func EscreverTokens(w io.Writer, r Resultado) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "POSIÇÃO\tTOKEN\tLEXEMA")
	for _, t := range r.Tokens {
		lexema := t.Lexema
		if lexema == "" {
			lexema = "(fim do arquivo)"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", t.Pos, t.Nome(), lexema)
	}
	tw.Flush()
	fmt.Fprintln(w)
}

// EscreverArvore imprime a árvore sintática.
func EscreverArvore(w io.Writer, r Resultado) {
	if r.Arvore == nil {
		fmt.Fprintln(w, "(não construída: a recuperação de erros chegou ao fim do arquivo sem conseguir se sincronizar)")
	} else {
		fmt.Fprint(w, ast.Texto(r.Arvore))
	}
	fmt.Fprintln(w)
}

// EscreverTabela imprime a tabela de símbolos e a árvore de escopos.
func EscreverTabela(w io.Writer, r Resultado) {
	if r.Tabela == nil {
		fmt.Fprintln(w, "(não construída: a análise semântica só roda quando não há erros léxicos nem sintáticos)")
		fmt.Fprintln(w)
		return
	}
	if len(r.Tabela.Simbolos) == 0 {
		fmt.Fprintln(w, "(nenhuma variável declarada)")
	} else {
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "NOME\tTIPO\tESCOPO\tNÍVEL\tDECLARADA EM\tUSADA")
		for _, s := range r.Tabela.Simbolos {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\t%s\n", s.Nome, s.Tipo, s.Escopo.Nome(), s.Escopo.Nivel, s.Pos, Uso(s))
		}
		tw.Flush()
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Escopos (cada bloco { } abre um escopo filho do escopo em que está):")
	fmt.Fprint(w, ArvoreDeEscopos(r.Tabela))
	fmt.Fprintln(w)
}

// Uso descreve a coluna USADA: "sim (2 leituras)" ou "não".
func Uso(s *semantico.Simbolo) string {
	if !s.Usada() {
		return "não"
	}
	return "sim (" + plural(s.Leituras, "leitura", "leituras") + ")"
}

// ArvoreDeEscopos desenha os escopos com os nomes declarados em cada um.
func ArvoreDeEscopos(t *semantico.Tabela) string {
	filhos := map[*semantico.Escopo][]*semantico.Escopo{}
	var raiz *semantico.Escopo
	for _, e := range t.Escopos {
		if e.Pai == nil {
			raiz = e
		} else {
			filhos[e.Pai] = append(filhos[e.Pai], e)
		}
	}
	rotulo := func(e *semantico.Escopo) string {
		var nomes []string
		for _, s := range e.Simbolos() {
			nomes = append(nomes, s.Nome)
		}
		if len(nomes) == 0 {
			return e.Nome() + ": (nenhuma declaração)"
		}
		return e.Nome() + ": " + strings.Join(nomes, ", ")
	}
	var b strings.Builder
	b.WriteString(rotulo(raiz) + "\n")
	var desenhar func(e *semantico.Escopo, prefixo string)
	desenhar = func(e *semantico.Escopo, prefixo string) {
		for i, f := range filhos[e] {
			ramo, cont := "├── ", "│   "
			if i == len(filhos[e])-1 {
				ramo, cont = "└── ", "    "
			}
			b.WriteString(prefixo + ramo + rotulo(f) + "\n")
			desenhar(f, prefixo+cont)
		}
	}
	desenhar(raiz, "")
	return b.String()
}

// EscreverDiagnosticos imprime cada erro ou aviso com a linha do código e um
// marcador ^ na coluna indicada.
func EscreverDiagnosticos(w io.Writer, r Resultado) {
	if len(r.Diagnosticos) == 0 {
		fmt.Fprintln(w, "Nenhum erro ou aviso.")
		return
	}
	linhas := linhasDe(r.Fonte)
	largura := len(fmt.Sprint(len(linhas)))
	for i, d := range r.Diagnosticos {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, d.String())
		if d.Pos.Linha >= 1 && d.Pos.Linha <= len(linhas) {
			// Tabulações viram um espaço, porque contam como uma coluna.
			texto := strings.ReplaceAll(linhas[d.Pos.Linha-1], "\t", " ")
			fmt.Fprintf(w, "  %*d | %s\n", largura, d.Pos.Linha, texto)
			fmt.Fprintf(w, "  %*s | %s^\n", largura, "", strings.Repeat(" ", max(d.Pos.Coluna-1, 0)))
		}
	}
}

// ResumoResultado é a última linha da saída.
func ResumoResultado(r Resultado) string {
	avisos := plural(r.Diagnosticos.Avisos(), "aviso", "avisos")
	if r.Aceito() {
		return fmt.Sprintf("Resultado: PROGRAMA ACEITO (nenhum erro, %s)", avisos)
	}
	d := r.Diagnosticos
	return fmt.Sprintf("Resultado: PROGRAMA REJEITADO (%s: %d léxico(s), %d sintático(s), %d semântico(s); %s)",
		plural(d.Erros(), "erro", "erros"), d.DaFase(diagnostico.Lexica), d.DaFase(diagnostico.Sintatica),
		d.DaFase(diagnostico.Semantica), avisos)
}

// linhasDe separa o código em linhas, aceitando \n e \r\n.
func linhasDe(fonte string) []string {
	fonte = strings.TrimPrefix(fonte, string(rune(0xFEFF))) // BOM, ignorado também pelo léxico
	fonte = strings.TrimSuffix(strings.ReplaceAll(fonte, "\r\n", "\n"), "\n")
	if fonte == "" {
		return nil
	}
	return strings.Split(fonte, "\n")
}

func plural(n int, singular, pl string) string {
	if n == 1 {
		return "1 " + singular
	}
	return fmt.Sprintf("%d %s", n, pl)
}
