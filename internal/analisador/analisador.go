// Pacote analisador integra as três fases do analisador da linguagem Alex:
//
//	texto ──léxico (golex)──▶ tokens ──parser (goyacc)──▶ árvore ──semântica──▶ árvore anotada
//	                                                                            + tabela de símbolos
//
// O léxico e o parser rodam juntos: o parser pede cada token ao léxico. A
// análise semântica só roda quando não há erros léxicos nem sintáticos, pois
// pressupõe uma árvore correta (uma árvore "consertada" pela recuperação de
// erros produziria erros semânticos falsos, em cascata).
package analisador

import (
	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
	"github.com/joaolucaslm/etapa-3-alex/internal/semantico"
	"github.com/joaolucaslm/etapa-3-alex/internal/sintatico"
)

// Resultado reúne a saída de todas as fases.
type Resultado struct {
	Arquivo      string
	Fonte        string
	Tokens       []sintatico.Token
	Arvore       *ast.Programa     // nil se a análise sintática foi interrompida
	Tabela       *semantico.Tabela // nil se a análise semântica não rodou
	Diagnosticos diagnostico.Lista // todas as fases, na ordem do código
}

// SemanticaExecutada diz se a análise semântica rodou.
func (r Resultado) SemanticaExecutada() bool { return r.Tabela != nil }

// Aceito diz se o programa não tem erros (avisos são permitidos).
func (r Resultado) Aceito() bool { return r.Diagnosticos.Erros() == 0 }

// Analisar executa as três fases sobre o código-fonte.
func Analisar(arquivo, fonte string) Resultado {
	s := sintatico.Analisar(fonte)
	r := Resultado{
		Arquivo:      arquivo,
		Fonte:        fonte,
		Tokens:       s.Tokens,
		Arvore:       s.Arvore,
		Diagnosticos: s.Diagnosticos,
	}
	if s.Arvore != nil && s.Diagnosticos.Erros() == 0 {
		sem := semantico.Analisar(s.Arvore)
		r.Tabela = sem.Tabela
		r.Diagnosticos = append(r.Diagnosticos, sem.Diagnosticos...)
		r.Diagnosticos.Ordenar()
	}
	return r
}
