package semantico

import (
	"fmt"

	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

// Resultado é a saída da análise semântica.
type Resultado struct {
	Tabela       *Tabela
	Diagnosticos diagnostico.Lista
}

// Analisar percorre a árvore uma vez, de cima para baixo e da esquerda para a
// direita, aplicando as regras:
//
//	S1  toda variável usada ou atribuída precisa estar declarada em um escopo visível;
//	S2  um nome não pode ser declarado duas vezes no mesmo escopo;
//	S3  inicializações, atribuições e operadores precisam de tipos compatíveis;
//	S4  a condição de se e de enquanto precisa ser do tipo logico;
//	A1  (aviso) variável declarada cujo valor nunca é lido.
//
// Como a análise segue a ordem do código, uma variável só pode ser usada
// depois da sua declaração. Cada expressão é anotada com o seu tipo.
func Analisar(p *ast.Programa) Resultado {
	a := &analisador{tabela: NovaTabela()}
	a.comandos(p.Cmds)
	a.fecharEscopo()
	a.diags.Ordenar()
	return Resultado{Tabela: a.tabela, Diagnosticos: a.diags}
}

type analisador struct {
	tabela *Tabela
	diags  diagnostico.Lista
}

func (a *analisador) erro(pos diagnostico.Posicao, codigo diagnostico.Codigo, formato string, args ...any) {
	a.diags = append(a.diags, diagnostico.Diagnostico{
		Pos: pos, Fase: diagnostico.Semantica, Severidade: diagnostico.Erro,
		Codigo: codigo, Mensagem: fmt.Sprintf(formato, args...),
	})
}

// fecharEscopo fecha o escopo atual e emite o aviso A1 para cada variável
// dele que nunca foi lida.
func (a *analisador) fecharEscopo() {
	e := a.tabela.Fechar()
	for _, s := range e.Simbolos() {
		if !s.Usada() {
			a.diags = append(a.diags, diagnostico.Diagnostico{
				Pos: s.Pos, Fase: diagnostico.Semantica, Severidade: diagnostico.Aviso, Codigo: diagnostico.A1,
				Mensagem: fmt.Sprintf("a variável '%s' é declarada, mas o seu valor nunca é lido", s.Nome),
			})
		}
	}
}

func (a *analisador) comandos(cs []ast.Cmd) {
	for _, c := range cs {
		a.comando(c)
	}
}

// bloco analisa um bloco em um escopo novo, do tipo indicado.
func (a *analisador) bloco(b *ast.Bloco, tipo string) {
	a.tabela.Abrir(tipo, b.Abre)
	a.comandos(b.Cmds)
	a.fecharEscopo()
}

func (a *analisador) comando(c ast.Cmd) {
	switch c := c.(type) {
	case *ast.Declaracao:
		a.declaracao(c)
	case *ast.Atribuicao:
		a.atribuicao(c)
	case *ast.Se:
		a.se(c)
	case *ast.Enquanto:
		a.condicao(c.Cond, "enquanto")
		a.bloco(c.Corpo, "enquanto")
	case *ast.Bloco:
		a.bloco(c, "bloco")
	case *ast.Acionamento, *ast.ErroSintatico:
		// Comandos de automação não usam variáveis; trechos com erro
		// sintático não chegam aqui (a semântica só roda sem erros).
	}
}

func (a *analisador) declaracao(d *ast.Declaracao) {
	// O valor inicial é analisado ANTES de declarar o nome: em
	// "inteiro x = x + 1;" o x da direita não é o que está sendo declarado.
	if d.Valor != nil {
		if t := a.expr(d.Valor); !compativeis(t, d.Tipo) {
			a.erro(d.Valor.Inicio(), diagnostico.S3,
				"a variável '%s' é %s, mas o valor inicial é do tipo %s", d.Nome, d.Tipo, t)
		}
	}
	if _, existente := a.tabela.Declarar(d.Nome, d.Tipo, d.NomePos); existente != nil {
		a.erro(d.NomePos, diagnostico.S2,
			"a variável '%s' já foi declarada neste escopo (em %s)", d.Nome, existente.Pos)
	}
}

func (a *analisador) atribuicao(at *ast.Atribuicao) {
	t := a.expr(at.Valor)
	s := a.tabela.Buscar(at.Nome)
	if s == nil {
		a.erro(at.NomePos, diagnostico.S1, "atribuição à variável '%s', que não foi declarada", at.Nome)
		return
	}
	if !compativeis(t, s.Tipo) {
		a.erro(at.Valor.Inicio(), diagnostico.S3,
			"a variável '%s' é %s e não pode receber um valor do tipo %s", at.Nome, s.Tipo, t)
	}
}

func (a *analisador) se(s *ast.Se) {
	a.condicao(s.Cond, "se")
	a.bloco(s.Entao, "se")
	switch senao := s.Senao.(type) {
	case *ast.Bloco:
		a.bloco(senao, "senao")
	case *ast.Se:
		a.se(senao) // "senao se": o novo se não abre escopo; o bloco dele, sim
	}
}

func (a *analisador) condicao(e ast.Expr, comando string) {
	if t := a.expr(e); !compativeis(t, ast.Logico) {
		a.erro(e.Inicio(), diagnostico.S4, "a condição do %s deve ser do tipo logico, mas é %s", comando, t)
	}
}

// compativeis aceita o tipo Erro em qualquer posição, para que um erro já
// relatado (como uma variável não declarada) não gere outros em cascata.
func compativeis(obtido, esperado ast.Tipo) bool {
	return obtido == esperado || obtido == ast.Erro || esperado == ast.Erro
}

// expr calcula, anota e devolve o tipo de uma expressão.
func (a *analisador) expr(e ast.Expr) ast.Tipo {
	t := a.tipoDe(e)
	e.Anotar(t)
	return t
}

func (a *analisador) tipoDe(e ast.Expr) ast.Tipo {
	switch e := e.(type) {
	case *ast.LiteralInteiro:
		return ast.Inteiro
	case *ast.LiteralLogico:
		return ast.Logico
	case *ast.Variavel:
		s := a.tabela.Buscar(e.Nome)
		if s == nil {
			a.erro(e.Pos, diagnostico.S1, "a variável '%s' não foi declarada", e.Nome)
			return ast.Erro
		}
		s.Leituras++
		return s.Tipo
	case *ast.Unaria:
		r := regraDe(e.Op, true)
		if t := a.expr(e.Operando); !compativeis(t, r.Operando) {
			a.erro(e.OpPos, diagnostico.S3, "o operador '%s' exige um operando do tipo %s, mas recebeu %s", e.Op, r.Operando, t)
		}
		return r.Resultado
	case *ast.Binaria:
		r := regraDe(e.Op, false)
		te, td := a.expr(e.Esq), a.expr(e.Dir)
		if r.Operando == ast.Indefinido {
			if !compativeis(te, td) {
				a.erro(e.OpPos, diagnostico.S3,
					"o operador '%s' compara valores do mesmo tipo, mas recebeu %s e %s", e.Op, te, td)
			}
		} else if !compativeis(te, r.Operando) || !compativeis(td, r.Operando) {
			a.erro(e.OpPos, diagnostico.S3,
				"o operador '%s' exige operandos do tipo %s, mas recebeu %s e %s", e.Op, r.Operando, te, td)
		}
		// O tipo do resultado depende só do operador: mesmo com operandos
		// errados, "x + verdadeiro" é inteiro, e o erro não se propaga.
		return r.Resultado
	}
	panic(fmt.Sprintf("expressão desconhecida: %T", e))
}
