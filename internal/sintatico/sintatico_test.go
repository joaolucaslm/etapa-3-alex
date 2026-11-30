package sintatico

import (
	"slices"
	"strings"
	"testing"

	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

// exprDe analisa "logico r = <expr>;" e devolve a expressão em notação prefixa.
func exprDe(t *testing.T, expr string) string {
	t.Helper()
	r := Analisar("logico r = " + expr + ";")
	if len(r.Diagnosticos) != 0 || r.Arvore == nil {
		t.Fatalf("%q deveria ser sintaticamente válida: %v", expr, r.Diagnosticos)
	}
	return ast.SExpr(r.Arvore.Cmds[0].(*ast.Declaracao).Valor)
}

func TestPrecedenciaEAssociatividade(t *testing.T) {
	casos := []struct{ entrada, arvore string }{
		{"1 + 2 * 3", "(+ 1 (* 2 3))"},
		{"(1 + 2) * 3", "(* (+ 1 2) 3)"},
		{"10 - 4 - 3", "(- (- 10 4) 3)"},
		{"8 / 4 / 2", "(/ (/ 8 4) 2)"},
		{"-a * b", "(* (- a) b)"},
		{"- - a", "(- (- a))"},
		{"a + b > c * d", "(> (+ a b) (* c d))"},
		{"a e b ou c", "(ou (e a b) c)"},
		{"a ou b e c", "(ou a (e b c))"},
		{"nao a e b", "(e (nao a) b)"},
		{"nao a > b", "(nao (> a b))"},
		{"nao nao a", "(nao (nao a))"},
		{"a == b ou c != d", "(ou (== a b) (!= c d))"},
		{"(a < b) == verdadeiro", "(== (< a b) verdadeiro)"},
		{"x <= 1 e y >= 2", "(e (<= x 1) (>= y 2))"},
	}
	for _, c := range casos {
		if got := exprDe(t, c.entrada); got != c.arvore {
			t.Errorf("%s\n obtido:   %s\n esperado: %s", c.entrada, got, c.arvore)
		}
	}
}

func TestProgramasValidos(t *testing.T) {
	casos := []struct{ nome, fonte, arvore string }{
		{"vazio", "", "Programa"},
		{"só comentários", "// nada aqui\n", "Programa"},
		{"declaração sem valor", "inteiro x;", "Programa|Declaração inteiro x"},
		{"comando encadeado", "LIGAR LUZ SALA E DESLIGAR TV QUARTO E LIGAR PORTAO GARAGEM;",
			"Programa|Acionamento|Comando LIGAR LUZ SALA|Comando DESLIGAR TV QUARTO|Comando LIGAR PORTAO GARAGEM"},
		{"se sem senao", "se (a) { }", "Programa|Se|Variável a|Bloco"},
		{"senao se", "se (a) { } senao se (b) { } senao { }",
			"Programa|Se|Variável a|Bloco|Se|Variável b|Bloco|Bloco"},
		{"enquanto", "enquanto (verdadeiro) { x = x + 1; }",
			"Programa|Enquanto|Lógico verdadeiro|Bloco|Atribuição x|Operação '+'|Variável x|Inteiro 1"},
		{"blocos aninhados", "{ { } { inteiro x; } }", "Programa|Bloco|Bloco|Bloco|Declaração inteiro x"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := Analisar(c.fonte)
			if len(r.Diagnosticos) != 0 || r.Arvore == nil || r.Interrompida {
				t.Fatalf("deveria ser aceito: %v", r.Diagnosticos)
			}
			if got := percorrer(r.Arvore); got != c.arvore {
				t.Errorf("árvore\n obtida:   %s\n esperada: %s", got, c.arvore)
			}
		})
	}
}

// percorrer lista os rótulos da árvore em pré-ordem.
func percorrer(n ast.No) string {
	var partes []string
	var visitar func(ast.No)
	visitar = func(n ast.No) {
		partes = append(partes, ast.Rotulo(n))
		for _, f := range ast.Filhos(n) {
			visitar(f.No)
		}
	}
	visitar(n)
	return strings.Join(partes, "|")
}

func TestErrosSintaticos(t *testing.T) {
	casos := []struct {
		nome   string
		fonte  string
		erros  []string // "linha:coluna" de cada erro sintático
		contem string   // trecho esperado na primeira mensagem
	}{
		{"falta ';' aponta para o fim do comando anterior", "inteiro x = 1\ninteiro y;", []string{"1:14"}, "esperava"},
		{"falta expressão", "x = ;", []string{"1:5"}, "esperava uma expressão depois de '='"},
		{"falta o local", "LIGAR LUZ;", []string{"1:10"}, "um local"},
		{"relacionais não associam", "logico r = a < b < c;", []string{"1:18"}, "'<'"},
		{"falta ')'", "se (a { }", []string{"1:7"}, "')'"},
		{"falta o bloco", "se (a) x = 1;", []string{"1:8"}, "'{'"},
		{"senao sem se", "senao { }", []string{"1:1"}, "senao deve vir logo depois"},
		{"'}' sobrando", "x = 1; }", []string{"1:8"}, "não fecha nenhum bloco"},
		{"comando em minúsculas", "ligar LUZ SALA;", []string{"1:7"}, "use 'LIGAR'"},
		{"palavra-chave em maiúsculas", "SE (a) { }", []string{"1:4"}, "use 'se'"},
		{"vários erros, um por comando", "x = ;\ny = 1;\nz = * 2;\nw = 3;\nLIGAR TV;",
			[]string{"1:5", "3:5", "5:9"}, ""},
		{"erro dentro de bloco não afeta o de fora", "{ x = ; }\ny = 2;\nz = ;",
			[]string{"1:7", "3:5"}, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := Analisar(c.fonte)
			var pos []string
			for _, d := range r.Diagnosticos {
				if d.Fase != diagnostico.Sintatica || d.Codigo != diagnostico.SIN {
					t.Errorf("diagnóstico inesperado: %v", d)
				}
				pos = append(pos, d.Pos.String())
			}
			if !slices.Equal(pos, c.erros) {
				t.Fatalf("erros em %v, esperados em %v: %v", pos, c.erros, r.Diagnosticos)
			}
			if c.contem != "" && !strings.Contains(r.Diagnosticos[0].Mensagem, c.contem) {
				t.Errorf("mensagem %q deveria conter %q", r.Diagnosticos[0].Mensagem, c.contem)
			}
			if r.Arvore == nil {
				t.Errorf("a recuperação deveria produzir uma árvore")
			}
		})
	}
}

func TestFimDoArquivoDentroDeBloco(t *testing.T) {
	r := Analisar("se (a) {\n  x = 1;\n")
	if !r.Interrompida || r.Arvore != nil {
		t.Errorf("deveria interromper sem árvore")
	}
	if len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Pos.String() != "3:1" ||
		!strings.Contains(r.Diagnosticos[0].Mensagem, "um bloco aberto") {
		t.Errorf("diagnóstico inesperado: %v", r.Diagnosticos)
	}
}

func TestFaltaPontoEVirgulaNoFim(t *testing.T) {
	// A produção programa → lista_cmd error FIM recupera o erro no fim do arquivo.
	r := Analisar("inteiro x = 1;\nx = 2")
	if r.Arvore == nil || len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Pos.String() != "2:6" {
		t.Errorf("esperava um erro em 2:6 e uma árvore; obtido %v", r.Diagnosticos)
	}
}

func TestErrosLexicosESintaticosJuntos(t *testing.T) {
	r := Analisar("inteiro x = 1 @;\nx = ;")
	var fases []string
	for _, d := range r.Diagnosticos {
		fases = append(fases, d.Fase.String()+" "+d.Pos.String())
	}
	if want := []string{"léxico 1:15", "sintático 2:5"}; !slices.Equal(fases, want) {
		t.Errorf("obtido %v, esperado %v", fases, want)
	}
}

// ---------------------------------------------------------------------------
// Gramática e autômato LALR

func TestGramaticaLidaDoArquivoY(t *testing.T) {
	g := Gramatica()
	if g.Inicial != "programa" {
		t.Errorf("símbolo inicial %q", g.Inicial)
	}
	if n := len(g.Recuperacoes()); n != 3 {
		t.Errorf("esperava 3 produções de recuperação, há %d", n)
	}
	// Cada regra lida do .y tem o mesmo comprimento e o mesmo não terminal
	// que a regra de mesmo número nas tabelas do parser gerado.
	if len(g.Producoes) != len(yyR2)-1 {
		t.Fatalf("%d produções lidas, mas o parser gerado tem %d regras", len(g.Producoes), len(yyR2)-1)
	}
	ntDe := map[string]int{}
	for _, p := range g.Producoes {
		if int(yyR2[p.Numero]) != len(p.Direita) {
			t.Errorf("regra %d (%s): comprimento %d no parser, %d no .y", p.Numero, p, yyR2[p.Numero], len(p.Direita))
		}
		nt := int(yyR1[p.Numero])
		if antes, ok := ntDe[p.Esquerda]; ok && antes != nt {
			t.Errorf("regra %d: não terminal %s com números diferentes no parser", p.Numero, p.Esquerda)
		}
		ntDe[p.Esquerda] = nt
	}
}

func TestGramaticaSemSimbolosInuteis(t *testing.T) {
	g := Gramatica()
	ps := g.Linguagem()

	// Alcançáveis a partir do símbolo inicial.
	alcancados := map[string]bool{g.Inicial: true}
	for mudou := true; mudou; {
		mudou = false
		for _, p := range ps {
			if !alcancados[p.Esquerda] {
				continue
			}
			for _, s := range p.Direita {
				if !alcancados[s] {
					alcancados[s] = true
					mudou = true
				}
			}
		}
	}
	// Produtivos: geram alguma cadeia de terminais.
	produtivos := map[string]bool{}
	for mudou := true; mudou; {
		mudou = false
		for _, p := range ps {
			if produtivos[p.Esquerda] {
				continue
			}
			ok := true
			for _, s := range p.Direita {
				if g.EhNaoTerminal(s) && !produtivos[s] {
					ok = false
				}
			}
			if ok {
				produtivos[p.Esquerda] = true
				mudou = true
			}
		}
	}
	for _, a := range g.NaoTerminais {
		if !alcancados[a] || !produtivos[a] {
			t.Errorf("não terminal inútil: %s (alcançável=%v, produtivo=%v)", a, alcancados[a], produtivos[a])
		}
	}
	for _, a := range g.Terminais {
		if !alcancados[a] {
			t.Errorf("terminal nunca usado: %s", a)
		}
	}
}

func TestLerGramaticaRejeitaErros(t *testing.T) {
	casos := []string{
		"%token A\n%%\nx : A\n",           // sem ';'
		"%token A\n%%\nx : B ;\n",         // B não declarado
		"%token A\nsem seção de regras",   // sem %%
		"%token A\n%%\nx : A { sem fim ;", // ação sem '}'
	}
	for _, y := range casos {
		if _, err := lerGramatica(y); err == nil {
			t.Errorf("deveria rejeitar:\n%s", y)
		}
	}
}

// O rastreador usa as tabelas do parser gerado; ele precisa aceitar e
// rejeitar exatamente as mesmas entradas que o parser de verdade.
func TestRastreioConfereComParser(t *testing.T) {
	entradas := []string{
		"", "inteiro x = 1;", "{ { LIGAR LUZ SALA; } }", "se (a e b) { x = -1; } senao { }",
		"enquanto (x > 0) { x = x - 1; }", "x = ;", "LIGAR LUZ;", "se (a) {", "a < b < c;",
	}
	for _, e := range entradas {
		passos, aceita := Rastrear(e)
		r := Analisar(e)
		if aceita != (len(r.Diagnosticos) == 0) {
			t.Errorf("%q: rastreio aceita=%v, parser com %d erros", e, aceita, len(r.Diagnosticos))
		}
		if len(passos) == 0 {
			t.Errorf("%q: rastreio vazio", e)
		}
	}
	passos, _ := Rastrear("{ { LIGAR LUZ SALA; } }")
	maior := 0
	for _, p := range passos {
		maior = max(maior, len(p.Estados))
	}
	if maior != 9 || passos[len(passos)-1].Acao != "aceita" {
		t.Errorf("pilha máxima %d (esperado 9), última ação %q", maior, passos[len(passos)-1].Acao)
	}
}
