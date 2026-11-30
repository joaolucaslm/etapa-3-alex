// Pacote ast define a árvore sintática abstrata (AST) da linguagem Alex.
//
// A árvore é construída pelas ações semânticas do parser gerado pelo goyacc
// (internal/sintatico/sintatico.y): cada produção relevante cria um nó. As
// produções que só existem para fixar precedência (expr_e, expr_soma, ...)
// apenas repassam o nó do filho, então a AST mostra a estrutura do programa sem
// os nós intermediários da árvore de derivação.
//
// A análise semântica (internal/semantico) anota cada expressão com o seu
// tipo; a árvore impressa depois da análise é, portanto, uma árvore anotada.
package ast

import "github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"

// Posicao é a posição de um nó no código-fonte.
type Posicao = diagnostico.Posicao

// Tipo é o tipo de uma variável ou expressão.
type Tipo int

const (
	// Indefinido: a expressão ainda não passou pela análise semântica.
	Indefinido Tipo = iota
	Inteiro
	Logico
	// Erro: o tipo não pôde ser calculado por causa de um erro semântico já
	// relatado. Expressões com tipo Erro não geram novos erros (evita cascata).
	Erro
)

func (t Tipo) String() string {
	switch t {
	case Inteiro:
		return "inteiro"
	case Logico:
		return "logico"
	case Erro:
		return "desconhecido"
	}
	return ""
}

// No é qualquer nó da árvore.
type No interface {
	// Inicio é a posição do primeiro token do nó.
	Inicio() Posicao
}

// Cmd é um comando (instrução).
type Cmd interface {
	No
	cmd()
}

// Expr é uma expressão.
type Expr interface {
	No
	expr()
	// TipoCalculado devolve o tipo anotado pela análise semântica.
	TipoCalculado() Tipo
	// Anotar grava o tipo calculado pela análise semântica.
	Anotar(Tipo)
}

// ---------------------------------------------------------------------------
// Programa e comandos

// Programa é a raiz: a lista de comandos do escopo global.
type Programa struct {
	Cmds []Cmd
}

func (*Programa) Inicio() Posicao { return Posicao{Linha: 1, Coluna: 1} }

// Bloco é uma sequência de comandos entre chaves; abre um novo escopo.
type Bloco struct {
	Abre  Posicao // posição do '{'
	Cmds  []Cmd
	Fecha Posicao // posição do '}'
}

// Declaracao: "inteiro x;" ou "inteiro x = expr;".
type Declaracao struct {
	Pos     Posicao // posição da palavra do tipo
	Tipo    Tipo
	Nome    string
	NomePos Posicao
	Valor   Expr // nil quando não há inicialização
}

// Atribuicao: "x = expr;".
type Atribuicao struct {
	Nome    string
	NomePos Posicao
	Valor   Expr
}

// Comando é um comando da linguagem da etapa 2: AÇÃO DISPOSITIVO LOCAL.
type Comando struct {
	Pos         Posicao
	Acao        string
	Dispositivo string
	Local       string
}

// Acionamento é uma instrução com um ou mais comandos ligados pelo conector
// E, como "LIGAR LUZ SALA E DESLIGAR TV QUARTO;". A sequência de comandos é
// exatamente uma cadeia da linguagem regular da etapa 2.
type Acionamento struct {
	Comandos []*Comando
}

// Se: "se (cond) { ... }", com "senao { ... }" ou "senao se ..." opcional.
type Se struct {
	Pos   Posicao
	Cond  Expr
	Entao *Bloco
	Senao Cmd // nil, *Bloco ou *Se
}

// Enquanto: "enquanto (cond) { ... }".
type Enquanto struct {
	Pos   Posicao
	Cond  Expr
	Corpo *Bloco
}

// ErroSintatico marca o trecho descartado pela recuperação de erros do parser
// (produções com o token especial error).
type ErroSintatico struct {
	Pos Posicao
}

func (b *Bloco) Inicio() Posicao         { return b.Abre }
func (d *Declaracao) Inicio() Posicao    { return d.Pos }
func (a *Atribuicao) Inicio() Posicao    { return a.NomePos }
func (c *Comando) Inicio() Posicao       { return c.Pos }
func (a *Acionamento) Inicio() Posicao   { return a.Comandos[0].Pos }
func (s *Se) Inicio() Posicao            { return s.Pos }
func (e *Enquanto) Inicio() Posicao      { return e.Pos }
func (e *ErroSintatico) Inicio() Posicao { return e.Pos }

func (*Bloco) cmd()         {}
func (*Declaracao) cmd()    {}
func (*Atribuicao) cmd()    {}
func (*Acionamento) cmd()   {}
func (*Se) cmd()            {}
func (*Enquanto) cmd()      {}
func (*ErroSintatico) cmd() {}

// ---------------------------------------------------------------------------
// Expressões

// Anotacao guarda o tipo calculado pela análise semântica.
type Anotacao struct {
	Tipo Tipo
}

func (a *Anotacao) TipoCalculado() Tipo { return a.Tipo }
func (a *Anotacao) Anotar(t Tipo)       { a.Tipo = t }

// Binaria: "esq op dir". Op é o lexema do operador (+, -, *, /, ==, !=, <,
// <=, >, >=, e, ou).
type Binaria struct {
	Anotacao
	Op    string
	OpPos Posicao
	Esq   Expr
	Dir   Expr
}

// Unaria: "-x" ou "nao x".
type Unaria struct {
	Anotacao
	Op       string
	OpPos    Posicao
	Operando Expr
}

// Variavel é o uso de um identificador dentro de uma expressão.
type Variavel struct {
	Anotacao
	Nome string
	Pos  Posicao
}

// LiteralInteiro: 0, 28, 1500...
type LiteralInteiro struct {
	Anotacao
	Valor int64
	Texto string
	Pos   Posicao
}

// LiteralLogico: verdadeiro ou falso.
type LiteralLogico struct {
	Anotacao
	Valor bool
	Pos   Posicao
}

func (b *Binaria) Inicio() Posicao        { return b.Esq.Inicio() }
func (u *Unaria) Inicio() Posicao         { return u.OpPos }
func (v *Variavel) Inicio() Posicao       { return v.Pos }
func (l *LiteralInteiro) Inicio() Posicao { return l.Pos }
func (l *LiteralLogico) Inicio() Posicao  { return l.Pos }

func (*Binaria) expr()        {}
func (*Unaria) expr()         {}
func (*Variavel) expr()       {}
func (*LiteralInteiro) expr() {}
func (*LiteralLogico) expr()  {}
