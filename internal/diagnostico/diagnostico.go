// Pacote diagnostico define posições no código-fonte e as mensagens (erros e
// avisos) produzidas pelas três fases do analisador: léxica, sintática e
// semântica.
//
// Toda mensagem carrega linha:coluna. As colunas contam caracteres (runas),
// não bytes: em "inteiro ação", o 'ç' está na coluna 11, mesmo ocupando dois
// bytes em UTF-8. Uma tabulação conta como uma coluna.
package diagnostico

import (
	"cmp"
	"fmt"
	"slices"
)

// Posicao identifica um caractere do código-fonte. Linha e Coluna começam em 1.
type Posicao struct {
	Linha  int
	Coluna int
}

func (p Posicao) String() string { return fmt.Sprintf("%d:%d", p.Linha, p.Coluna) }

// Comparar ordena posições primeiro pela linha e depois pela coluna.
func Comparar(a, b Posicao) int {
	if c := cmp.Compare(a.Linha, b.Linha); c != 0 {
		return c
	}
	return cmp.Compare(a.Coluna, b.Coluna)
}

// Fase é a etapa do analisador que encontrou o problema.
type Fase int

const (
	Lexica Fase = iota + 1
	Sintatica
	Semantica
)

func (f Fase) String() string {
	switch f {
	case Lexica:
		return "léxico"
	case Sintatica:
		return "sintático"
	case Semantica:
		return "semântico"
	}
	return "desconhecido"
}

// Severidade separa erros (o programa é rejeitado) de avisos (o programa é
// aceito, mas algo merece atenção).
type Severidade int

const (
	Erro Severidade = iota
	Aviso
)

// Codigo identifica a regra violada. Os testes comparam códigos, não o texto
// das mensagens, para que as mensagens possam ser melhoradas sem quebrar testes.
type Codigo string

const (
	L1  Codigo = "L1"  // caractere que não pertence a nenhum token
	L2  Codigo = "L2"  // número seguido de letras, como 30graus
	L3  Codigo = "L3"  // literal inteiro grande demais
	L4  Codigo = "L4"  // operador de outra linguagem (&&, ||, !)
	SIN Codigo = "SIN" // erro sintático (token inesperado)
	S1  Codigo = "S1"  // variável não declarada
	S2  Codigo = "S2"  // variável redeclarada no mesmo escopo
	S3  Codigo = "S3"  // tipos incompatíveis
	S4  Codigo = "S4"  // condição de se/enquanto que não é logico
	A1  Codigo = "A1"  // variável declarada e nunca usada (aviso)
)

// Regra descreve um código para tabelas e para o relatório.
type Regra struct {
	Codigo     Codigo
	Fase       Fase
	Severidade Severidade
	Descricao  string
}

// Regras lista todos os códigos, na ordem em que aparecem no relatório.
var Regras = []Regra{
	{L1, Lexica, Erro, "caractere que não inicia nenhum token (por exemplo @, # ou letras acentuadas)"},
	{L2, Lexica, Erro, "número imediatamente seguido de letras (por exemplo 30graus)"},
	{L3, Lexica, Erro, "literal inteiro fora do intervalo de 64 bits"},
	{L4, Lexica, Erro, "operador de outra linguagem (&&, || ou !); o léxico sugere e, ou, nao"},
	{SIN, Sintatica, Erro, "token inesperado: a sequência de tokens não é derivável pela gramática"},
	{S1, Semantica, Erro, "uso ou atribuição de variável não declarada em nenhum escopo visível"},
	{S2, Semantica, Erro, "declaração de um nome que já existe no mesmo escopo"},
	{S3, Semantica, Erro, "tipos incompatíveis em inicialização, atribuição ou operador"},
	{S4, Semantica, Erro, "condição de se ou enquanto que não é do tipo logico"},
	{A1, Semantica, Aviso, "variável declarada e nunca lida (aviso: não rejeita o programa)"},
}

// Diagnostico é uma mensagem de erro ou aviso ligada a uma posição.
type Diagnostico struct {
	Pos        Posicao
	Fase       Fase
	Severidade Severidade
	Codigo     Codigo
	Mensagem   string
}

// String formata no estilo dos compiladores: "linha:coluna: erro léxico [L1]: ...".
func (d Diagnostico) String() string {
	tipo := "erro " + d.Fase.String()
	if d.Severidade == Aviso {
		tipo = "aviso " + d.Fase.String()
	}
	return fmt.Sprintf("%s: %s [%s]: %s", d.Pos, tipo, d.Codigo, d.Mensagem)
}

// Lista acumula diagnósticos de várias fases.
type Lista []Diagnostico

// Erros conta os diagnósticos de severidade Erro.
func (l Lista) Erros() int {
	n := 0
	for _, d := range l {
		if d.Severidade == Erro {
			n++
		}
	}
	return n
}

// Avisos conta os diagnósticos de severidade Aviso.
func (l Lista) Avisos() int { return len(l) - l.Erros() }

// DaFase conta os erros de uma fase.
func (l Lista) DaFase(f Fase) int {
	n := 0
	for _, d := range l {
		if d.Fase == f && d.Severidade == Erro {
			n++
		}
	}
	return n
}

// Ordenar coloca os diagnósticos na ordem do código-fonte. A ordenação é
// estável: mensagens na mesma posição mantêm a ordem em que foram geradas.
func (l Lista) Ordenar() {
	slices.SortStableFunc(l, func(a, b Diagnostico) int { return Comparar(a.Pos, b.Pos) })
}
