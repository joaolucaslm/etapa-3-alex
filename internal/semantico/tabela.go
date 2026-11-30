// Pacote semantico faz a análise semântica da linguagem Alex: constrói a
// tabela de símbolos com controle de escopo, verifica tipos e relata
// variáveis não declaradas, redeclaradas e não usadas.
package semantico

import (
	"fmt"

	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

// Simbolo é uma variável declarada.
type Simbolo struct {
	Nome     string
	Tipo     ast.Tipo
	Escopo   *Escopo
	Pos      diagnostico.Posicao // posição do nome na declaração
	Leituras int                 // quantas vezes o valor é lido em expressões
}

// Usada diz se o valor da variável é lido em alguma expressão. Uma
// atribuição (x = ...) não conta como uso.
func (s *Simbolo) Usada() bool { return s.Leituras > 0 }

// Escopo é uma região do programa com as suas próprias declarações: o escopo
// global ou um bloco entre chaves. Os escopos formam uma árvore pelo campo Pai.
type Escopo struct {
	ID       int
	Tipo     string              // global, se, senao, enquanto ou bloco
	Pos      diagnostico.Posicao // posição do '{' (1:1 no escopo global)
	Nivel    int                 // profundidade: 0 no global
	Pai      *Escopo
	simbolos map[string]*Simbolo
	ordem    []*Simbolo
}

// Nome descreve o escopo para a tabela: "global" ou, por exemplo,
// "enquanto@8:27" (o bloco do enquanto que começa em 8:27).
func (e *Escopo) Nome() string {
	if e.Pai == nil {
		return "global"
	}
	return fmt.Sprintf("%s@%s", e.Tipo, e.Pos)
}

// Simbolos devolve os símbolos declarados diretamente neste escopo.
func (e *Escopo) Simbolos() []*Simbolo { return e.ordem }

// Tabela é a tabela de símbolos. Durante a análise ela funciona como uma
// pilha de escopos (o escopo atual e os seus ancestrais); ao final, guarda
// todos os escopos e símbolos para exibição.
type Tabela struct {
	Escopos  []*Escopo  // na ordem em que foram abertos
	Simbolos []*Simbolo // na ordem de declaração
	atual    *Escopo
}

// NovaTabela cria a tabela já com o escopo global aberto.
func NovaTabela() *Tabela {
	t := &Tabela{}
	t.Abrir("global", diagnostico.Posicao{Linha: 1, Coluna: 1})
	return t
}

// Atual devolve o escopo em que as próximas declarações entram.
func (t *Tabela) Atual() *Escopo { return t.atual }

// Abrir empilha um novo escopo filho do atual.
func (t *Tabela) Abrir(tipo string, pos diagnostico.Posicao) *Escopo {
	e := &Escopo{ID: len(t.Escopos), Tipo: tipo, Pos: pos, Pai: t.atual, simbolos: map[string]*Simbolo{}}
	if t.atual != nil {
		e.Nivel = t.atual.Nivel + 1
	}
	t.Escopos = append(t.Escopos, e)
	t.atual = e
	return e
}

// Fechar desempilha o escopo atual e o devolve. Os símbolos continuam na
// tabela (para exibição), mas deixam de ser visíveis para Buscar.
func (t *Tabela) Fechar() *Escopo {
	e := t.atual
	t.atual = e.Pai
	return e
}

// Declarar insere um símbolo no escopo atual. Se o nome já existe NESTE
// escopo, nada é inserido e o símbolo anterior é devolvido em existente.
// Um nome igual em um escopo externo não impede a declaração: a nova
// variável esconde a externa dentro do bloco (sombreamento).
func (t *Tabela) Declarar(nome string, tipo ast.Tipo, pos diagnostico.Posicao) (novo, existente *Simbolo) {
	if s, ok := t.atual.simbolos[nome]; ok {
		return nil, s
	}
	s := &Simbolo{Nome: nome, Tipo: tipo, Escopo: t.atual, Pos: pos}
	t.atual.simbolos[nome] = s
	t.atual.ordem = append(t.atual.ordem, s)
	t.Simbolos = append(t.Simbolos, s)
	return s, nil
}

// Buscar procura o nome do escopo atual para fora, até o global, e devolve a
// declaração mais interna visível (ou nil).
func (t *Tabela) Buscar(nome string) *Simbolo {
	for e := t.atual; e != nil; e = e.Pai {
		if s, ok := e.simbolos[nome]; ok {
			return s
		}
	}
	return nil
}
