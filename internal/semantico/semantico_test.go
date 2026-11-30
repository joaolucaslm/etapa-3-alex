package semantico

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
	"github.com/joaolucaslm/etapa-3-alex/internal/sintatico"
)

func analisar(t *testing.T, fonte string) Resultado {
	t.Helper()
	s := sintatico.Analisar(fonte)
	if len(s.Diagnosticos) != 0 || s.Arvore == nil {
		t.Fatalf("o programa de teste deveria ser léxica e sintaticamente válido: %v", s.Diagnosticos)
	}
	return Analisar(s.Arvore)
}

func codigos(r Resultado) []string {
	var c []string
	for _, d := range r.Diagnosticos {
		c = append(c, string(d.Codigo)+" "+d.Pos.String())
	}
	return c
}

func TestRegrasSemanticas(t *testing.T) {
	casos := []struct {
		nome  string
		fonte string
		diags []string
	}{
		// Programas corretos.
		{"tudo certo", "inteiro x = 1; x = x + 1; se (x > 0) { LIGAR LUZ SALA; }", nil},
		{"declaração sem valor e uso depois", "logico b; se (b) { }", nil},
		{"variável externa visível no bloco", "inteiro x = 1; { x = x * 2; }", nil},
		{"sombreamento em bloco interno", "inteiro x = 1; { logico x = verdadeiro; se (x) { } } x = x;", nil},
		{"mesmo nome em blocos irmãos", "{ inteiro a = 1; a = a; } { inteiro a = 2; a = a; }", nil},
		{"== entre logicos", "logico a = verdadeiro; logico b = a == falso; se (b) { }", nil},

		// S1: não declarada.
		{"uso sem declaração", "inteiro x = y + 1; x = x;", []string{"S1 1:13"}},
		{"atribuição sem declaração", "y = 1;", []string{"S1 1:1"}},
		{"uso antes da declaração", "inteiro a = b; inteiro b = 1; a = a; b = b;", []string{"S1 1:13"}},
		{"autoinicialização", "inteiro x = x;", []string{"A1 1:9", "S1 1:13"}},
		{"fora do escopo", "{ inteiro x = 1; x = x; } x = 2;", []string{"S1 1:27"}},
		{"não declarada não gera erro de tipo em cascata", "logico c = y e verdadeiro; se (c) { }",
			[]string{"S1 1:12"}},

		// S2: redeclaração.
		{"redeclaração no global", "inteiro x = 1; inteiro x = 2; x = x;", []string{"S2 1:24"}},
		{"redeclaração com outro tipo", "inteiro x; logico x; x = x;", []string{"S2 1:19"}},
		{"redeclaração no mesmo bloco", "{ inteiro a; inteiro a; a = a; }", []string{"S2 1:22"}},

		// S3: tipos.
		{"inicialização incompatível", "inteiro x = falso; x = x;", []string{"S3 1:13"}},
		{"atribuição incompatível", "logico b; b = 3; se (b) { }", []string{"S3 1:15"}},
		{"aritmética com logico", "logico b = verdadeiro; inteiro x = 1 - b; x = x;", []string{"S3 1:38"}},
		{"relacional com logico", "logico b = verdadeiro; logico c = b < 1; se (c) { }", []string{"S3 1:37"}},
		{"lógico com inteiro", "logico c = 1 ou falso; se (c) { }", []string{"S3 1:14"}},
		{"igualdade com tipos diferentes", "logico c = 1 != falso; se (c) { }", []string{"S3 1:14"}},
		{"menos unário em logico", "inteiro x = -verdadeiro; x = x;", []string{"S3 1:13"}},
		{"nao em inteiro", "logico c = nao 0; se (c) { }", []string{"S3 1:12"}},
		{"o tipo do resultado vem do operador", "inteiro x = (1 + falso) * 2; x = x;", []string{"S3 1:16"}},

		// S4: condição.
		{"condição inteira no se", "se (1) { }", []string{"S4 1:5"}},
		{"condição inteira no enquanto", "inteiro x = 3; enquanto (x) { x = x - 1; }", []string{"S4 1:26"}},
		{"condição inteira no senao se", "se (verdadeiro) { } senao se (2 + 2) { }", []string{"S4 1:31"}},
		{"condição com variável não declarada só relata S1", "se (z) { }", []string{"S1 1:5"}},

		// A1: não usada.
		{"nunca lida", "inteiro x = 1;", []string{"A1 1:9"}},
		{"só atribuída", "inteiro x; x = 2;", []string{"A1 1:9"}},
		{"não usada em bloco", "{ logico temp; }", []string{"A1 1:10"}},
		{"a de fora sem uso por causa do sombreamento", "inteiro x = 1; { inteiro x = 2; x = x; }",
			[]string{"A1 1:9"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := analisar(t, c.fonte)
			if got := codigos(r); !slices.Equal(got, c.diags) {
				t.Errorf("diagnósticos\n obtidos:   %v\n esperados: %v\n %v", got, c.diags, r.Diagnosticos)
			}
			for _, d := range r.Diagnosticos {
				if d.Fase != diagnostico.Semantica {
					t.Errorf("fase errada: %v", d)
				}
				if (d.Codigo == diagnostico.A1) != (d.Severidade == diagnostico.Aviso) {
					t.Errorf("severidade errada: %v", d)
				}
			}
		})
	}
}

func TestTabelaDeSimbolos(t *testing.T) {
	fonte := `inteiro x = 1;
se (x > 0) {
    logico x = verdadeiro;
    enquanto (x) {
        inteiro passo = 1;
        x = passo > 0;
    }
} senao {
    x = x + 1;
}`
	r := analisar(t, fonte)
	if len(r.Diagnosticos) != 0 {
		t.Fatalf("não esperava diagnósticos: %v", r.Diagnosticos)
	}
	esperado := []string{
		"x inteiro global 0 1:9 2",
		"x logico se@2:12 1 3:12 1",
		"passo inteiro enquanto@4:18 2 5:17 1",
	}
	var obtido []string
	for _, s := range r.Tabela.Simbolos {
		obtido = append(obtido, strings.Join([]string{s.Nome, s.Tipo.String(), s.Escopo.Nome(),
			itoa(s.Escopo.Nivel), s.Pos.String(), itoa(s.Leituras)}, " "))
	}
	if !slices.Equal(obtido, esperado) {
		t.Errorf("tabela\n obtida:   %v\n esperada: %v", obtido, esperado)
	}
	var escopos []string
	for _, e := range r.Tabela.Escopos {
		pai := "-"
		if e.Pai != nil {
			pai = e.Pai.Nome()
		}
		escopos = append(escopos, e.Nome()+"<"+pai)
	}
	want := []string{"global<-", "se@2:12<global", "enquanto@4:18<se@2:12", "senao@8:9<global"}
	if !slices.Equal(escopos, want) {
		t.Errorf("escopos\n obtidos:   %v\n esperados: %v", escopos, want)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestPilhaDeEscopos(t *testing.T) {
	tab := NovaTabela()
	g, _ := tab.Declarar("a", ast.Inteiro, diagnostico.Posicao{Linha: 1, Coluna: 1})
	tab.Abrir("bloco", diagnostico.Posicao{Linha: 2, Coluna: 1})
	if tab.Buscar("a") != g {
		t.Fatal("o escopo interno deveria ver a variável global")
	}
	interno, existente := tab.Declarar("a", ast.Logico, diagnostico.Posicao{Linha: 3, Coluna: 1})
	if existente != nil || tab.Buscar("a") != interno {
		t.Fatal("a declaração interna deveria esconder a global")
	}
	if _, existente := tab.Declarar("a", ast.Inteiro, diagnostico.Posicao{Linha: 4, Coluna: 1}); existente != interno {
		t.Fatal("redeclarar no mesmo escopo deveria devolver o símbolo existente")
	}
	tab.Fechar()
	if tab.Buscar("a") != g || tab.Atual().Nivel != 0 {
		t.Fatal("depois de fechar o bloco, a deveria voltar a ser a global")
	}
	if len(tab.Simbolos) != 2 || len(tab.Escopos) != 2 {
		t.Fatalf("a tabela deveria guardar 2 símbolos e 2 escopos; tem %d e %d", len(tab.Simbolos), len(tab.Escopos))
	}
}

func TestAnotacaoDeTipos(t *testing.T) {
	r := sintatico.Analisar("logico r = 1 + 2 > 3 e nao falso;")
	Analisar(r.Arvore)
	var tipos []string
	var visitar func(ast.No)
	visitar = func(n ast.No) {
		if e, ok := n.(ast.Expr); ok {
			tipos = append(tipos, ast.SExpr(e)+":"+e.TipoCalculado().String())
		}
		for _, f := range ast.Filhos(n) {
			visitar(f.No)
		}
	}
	visitar(r.Arvore)
	want := []string{
		"(e (> (+ 1 2) 3) (nao falso)):logico", "(> (+ 1 2) 3):logico", "(+ 1 2):inteiro",
		"1:inteiro", "2:inteiro", "3:inteiro", "(nao falso):logico", "falso:logico",
	}
	if !slices.Equal(tipos, want) {
		t.Errorf("anotações\n obtidas:   %v\n esperadas: %v", tipos, want)
	}
}

func TestTodoOperadorTemRegra(t *testing.T) {
	binarios := []string{"+", "-", "*", "/", "<", "<=", ">", ">=", "==", "!=", "e", "ou"}
	for _, op := range binarios {
		regraDe(op, false) // entra em pânico se faltar
	}
	regraDe("-", true)
	regraDe("nao", true)
}
