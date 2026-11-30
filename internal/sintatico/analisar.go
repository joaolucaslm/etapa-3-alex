package sintatico

import (
	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

func init() {
	// Faz o parser gerado listar os tokens esperados nas mensagens de erro.
	yyErrorVerbose = true
}

// Resultado reúne a saída das análises léxica e sintática.
type Resultado struct {
	Tokens       []Token // todos os tokens, terminando em FIM
	Arvore       *ast.Programa
	Diagnosticos diagnostico.Lista // erros léxicos e sintáticos, na ordem do código
	// Interrompida indica que a recuperação de erros chegou ao fim do arquivo
	// sem conseguir sincronizar (por exemplo, '{' sem '}'): nesse caso não há
	// árvore.
	Interrompida bool
}

// Analisar executa o léxico integrado ao parser: o parser pede cada token ao
// léxico (método Lex) e, ao reconhecer uma produção, executa a ação que
// constrói o nó correspondente da árvore.
func Analisar(fonte string) Resultado {
	l := NovoLexico(fonte)
	falhou := yyParse(l) != 0
	// Se o parser parou antes do fim, o léxico continua até o fim do arquivo
	// para que a lista de tokens e os erros léxicos fiquem completos.
	for !l.fimEntregue {
		l.scan()
	}
	l.diagnosticos.Ordenar()
	return Resultado{
		Tokens:       l.tokens,
		Arvore:       l.raiz,
		Diagnosticos: l.diagnosticos,
		Interrompida: falhou || l.raiz == nil,
	}
}
