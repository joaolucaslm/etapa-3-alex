// Pacote lexico traduz o texto digitado em uma cadeia de símbolos do alfabeto.
//
// IMPORTANTE: o léxico apenas TRADUZ palavras em símbolos. Ele não decide se a
// cadeia pertence à linguagem; quem decide isso é o autômato. O léxico só
// rejeita uma entrada quando ela contém uma palavra que não é símbolo do
// alfabeto, ou seja, quando a entrada nem sequer é uma cadeia de Σ*.
package lexico

import (
	"fmt"
	"slices"
	"strings"

	"analise-lexica/internal/alfabeto"
)

// ErroLexico informa a primeira palavra que não pertence ao alfabeto.
type ErroLexico struct {
	Palavra  string
	Posicao  int              // posição da palavra na entrada, começando em 1
	Sugestao alfabeto.Simbolo // símbolo parecido (versão em maiúsculas), se houver
}

func (e *ErroLexico) Error() string {
	if e.Sugestao != "" {
		return fmt.Sprintf("a palavra '%s' (posição %d) não pertence ao alfabeto; "+
			"os símbolos são escritos em MAIÚSCULAS (use '%s')", e.Palavra, e.Posicao, e.Sugestao)
	}
	return fmt.Sprintf("a palavra '%s' (posição %d) não pertence ao alfabeto", e.Palavra, e.Posicao)
}

// Analisar separa a entrada por espaços em branco (espaços repetidos, tabs e
// quebras de linha são aceitos como separadores) e converte cada palavra no
// símbolo correspondente de sigma.
//
// A comparação diferencia maiúsculas de minúsculas: "ligar" NÃO é o símbolo
// LIGAR. Nesse caso o erro sugere a forma correta.
func Analisar(entrada string, sigma []alfabeto.Simbolo) ([]alfabeto.Simbolo, error) {
	palavras := strings.Fields(entrada)
	cadeia := make([]alfabeto.Simbolo, 0, len(palavras))

	for i, palavra := range palavras {
		simbolo := alfabeto.Simbolo(palavra)
		if !slices.Contains(sigma, simbolo) {
			erro := &ErroLexico{Palavra: palavra, Posicao: i + 1}
			if maiuscula := alfabeto.Simbolo(strings.ToUpper(palavra)); slices.Contains(sigma, maiuscula) {
				erro.Sugestao = maiuscula
			}
			return nil, erro
		}
		cadeia = append(cadeia, simbolo)
	}
	return cadeia, nil
}
