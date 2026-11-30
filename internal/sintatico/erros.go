package sintatico

import (
	"fmt"
	"slices"
	"strings"

	"github.com/joaolucaslm/etapa-3-alex/internal/alfabeto"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

// O parser gerado chama Error com mensagens no formato do Bison:
//
//	syntax error: unexpected PONTO_VIRGULA, expecting ID or ATRIB
//
// A lista de esperados só vem quando há no máximo quatro tokens possíveis.
// Error traduz a mensagem para o português, descreve os tokens pelo que eles
// significam e acrescenta dicas quando o erro tem uma causa provável.
func (l *Lexico) Error(msg string) {
	inesperado := l.ultimo
	esperados := esperadosDe(msg)
	encontrei := descreverEncontrado(inesperado)
	pos := inesperado.Pos
	var texto string

	switch {
	case len(esperados) > 0:
		lista := descricaoLista(esperados)
		if slices.Contains(esperados, "';'") && l.anterior.Lexema != "" && inesperado.Pos.Linha > l.anterior.Pos.Linha {
			// O ';' esquecido no fim de uma linha pertence ao comando anterior:
			// aponta para logo depois do último token dele, e não para o
			// primeiro token da linha seguinte.
			pos = l.anterior.Fim()
			texto = fmt.Sprintf("esperava %s depois de '%s', mas encontrei %s", lista, l.anterior.Lexema, encontrei)
		} else {
			texto = fmt.Sprintf("esperava %s, mas encontrei %s", lista, encontrei)
		}
	case inesperado.Codigo == FIM:
		texto = "fim do arquivo inesperado"
		if l.chaves == 1 {
			texto += ": um bloco aberto com '{' não foi fechado"
		} else if l.chaves > 1 {
			texto += fmt.Sprintf(": %d blocos abertos com '{' não foram fechados", l.chaves)
		}
	case esperaExpressaoDepois(l.anterior.Codigo):
		texto = fmt.Sprintf("esperava uma expressão depois de '%s', mas encontrei %s", l.anterior.Lexema, encontrei)
	default:
		texto = fmt.Sprintf("%s inesperado", encontrei)
	}
	texto += dica(l.anterior, inesperado, l.chaves)

	l.posErro = pos
	l.diagnosticos = append(l.diagnosticos, diagnostico.Diagnostico{
		Pos: pos, Fase: diagnostico.Sintatica, Severidade: diagnostico.Erro,
		Codigo: diagnostico.SIN, Mensagem: texto,
	})
}

// esperadosDe extrai da mensagem do goyacc as descrições dos tokens esperados.
func esperadosDe(msg string) []string {
	_, lista, ok := strings.Cut(msg, ", expecting ")
	if !ok {
		return nil
	}
	var r []string
	for _, nome := range strings.Split(lista, " or ") {
		if info, ok := InfoPorNome(nome); ok {
			r = append(r, info.Descricao)
		} else {
			r = append(r, nome)
		}
	}
	return r
}

func descreverEncontrado(t Token) string {
	if t.Codigo == FIM {
		return "o fim do arquivo"
	}
	return "'" + t.Lexema + "'"
}

// dica explica causas prováveis: comandos da etapa 2 em minúsculas,
// palavras-chave em maiúsculas, '}' sobrando e senao sem se.
func dica(anterior, inesperado Token, chaves int) string {
	for _, t := range []Token{inesperado, anterior} {
		if t.Codigo != ID {
			continue
		}
		maiuscula := alfabeto.Simbolo(strings.ToUpper(t.Lexema))
		if slices.Contains(alfabeto.Sigma(), maiuscula) {
			return fmt.Sprintf(" (os comandos de automação são escritos em MAIÚSCULAS: use '%s' em vez de '%s')", maiuscula, t.Lexema)
		}
		minuscula := strings.ToLower(t.Lexema)
		for _, info := range InfoTokens {
			if info.Categoria == PalavraChave && info.Padrao == minuscula {
				return fmt.Sprintf(" (as palavras-chave são escritas em minúsculas: use '%s' em vez de '%s')", minuscula, t.Lexema)
			}
		}
	}
	switch {
	case inesperado.Codigo == FECHA_CHAVE && chaves < 0:
		return " (este '}' não fecha nenhum bloco aberto)"
	case inesperado.Codigo == SENAO:
		return " (senao deve vir logo depois do bloco de um se)"
	}
	return ""
}
