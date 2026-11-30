package gramatica

import (
	"regexp"

	"analise-lexica/internal/alfabeto"
)

// ExpressaoRegular devolve a expressão regular equivalente à linguagem, em
// notação de aula (+ para união, * para fecho de Kleene):
//
//	K (E K)*,  onde K = (LIGAR + DESLIGAR)(LUZ + TV + ...)(SALA + ...)
func ExpressaoRegular() (geral, comando string) {
	uniao := func(c alfabeto.Classe) string {
		return "(" + alfabeto.Juntar(alfabeto.DaClasse(c), " + ") + ")"
	}
	return "K (E K)*",
		uniao(alfabeto.Acao) + " " + uniao(alfabeto.Dispositivo) + " " + uniao(alfabeto.Local)
}

// RegexGo compila a mesma expressão regular para o pacote regexp do Go. Ela é
// aplicada ao texto com os símbolos separados por UM espaço. Serve para
// conferir, nos testes, que AFD, gramática e expressão regular concordam.
func RegexGo() *regexp.Regexp {
	grupo := func(c alfabeto.Classe) string {
		return "(?:" + alfabeto.Juntar(alfabeto.DaClasse(c), "|") + ")"
	}
	k := grupo(alfabeto.Acao) + " " + grupo(alfabeto.Dispositivo) + " " + grupo(alfabeto.Local)
	return regexp.MustCompile("^" + k + "(?: E " + k + ")*$")
}
