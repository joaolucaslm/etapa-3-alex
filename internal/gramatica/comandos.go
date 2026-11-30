package gramatica

import (
	a "analise-lexica/internal/alfabeto"
	"analise-lexica/internal/automato"
)

// VariavelDoEstado associa cada estado do AFD a uma variável da gramática.
var VariavelDoEstado = map[automato.Estado]string{
	automato.Q0: "S", // espera ação
	automato.Q1: "D", // espera dispositivo
	automato.Q2: "L", // espera local
	automato.Q3: "C", // comando completo: pode continuar com E ou terminar
}

// Comandos devolve a gramática regular (linear à direita) da linguagem de
// comandos, escrita diretamente como dados:
//
//	S → LIGAR D | DESLIGAR D
//	D → LUZ L | TV L | VENTILADOR L | PORTAO L
//	L → SALA C | QUARTO C | COZINHA C | GARAGEM C
//	C → E S | ε
func Comandos() Gramatica {
	return Gramatica{
		Variaveis: []string{"S", "D", "L", "C"},
		Terminais: a.Sigma(),
		Inicial:   "S",
		Producoes: []Producao{
			{"S", a.LIGAR, "D"},
			{"S", a.DESLIGAR, "D"},

			{"D", a.LUZ, "L"},
			{"D", a.TV, "L"},
			{"D", a.VENTILADOR, "L"},
			{"D", a.PORTAO, "L"},

			{"L", a.SALA, "C"},
			{"L", a.QUARTO, "C"},
			{"L", a.COZINHA, "C"},
			{"L", a.GARAGEM, "C"},

			{"C", a.E, "S"},
			{"C", Epsilon, ""},
		},
	}
}
