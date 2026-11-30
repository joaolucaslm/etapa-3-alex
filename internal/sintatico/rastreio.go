package sintatico

import (
	"fmt"
	"strings"
)

// PassoLR é um passo do autômato com pilha que o goyacc gera.
type PassoLR struct {
	Estados   []int    // pilha de estados (topo à direita)
	Simbolos  []string // símbolos correspondentes aos estados (o primeiro é vazio)
	Lookahead string   // próximo token, ou "" se a ação não precisou consultá-lo
	Acao      string   // "empilha 12", "reduz 7: cmd → bloco", "aceita" ou "erro"
}

// Rastrear executa o mesmo algoritmo LR do parser gerado (sintatico.go),
// usando as mesmas tabelas (yyPact, yyAct, yyChk, yyDef, yyExca, yyR1, yyR2,
// yyPgo), mas registrando a pilha a cada passo. Não constrói a árvore nem
// recupera erros: serve para mostrar o parser como um autômato com pilha.
// O segundo resultado diz se a entrada foi aceita.
func Rastrear(fonte string) ([]PassoLR, bool) {
	g := Gramatica()
	l := NovoLexico(fonte)
	var lval yySymType

	estados := []int{0}
	simbolos := []string{""}
	char, token := -1, -1
	var passos []PassoLR

	registrar := func(acao string) {
		la := ""
		if char >= 0 {
			la = SimboloTexto(NomeDoToken(char))
			if char == 0 {
				la = "$"
			}
		}
		passos = append(passos, PassoLR{
			Estados:   append([]int(nil), estados...),
			Simbolos:  append([]string(nil), simbolos...),
			Lookahead: la,
			Acao:      acao,
		})
	}
	ler := func() {
		if char < 0 {
			char, token = yylex1(l, &lval)
		}
	}

	for len(passos) < 10000 {
		estado := estados[len(estados)-1]

		// Ação de empilhar (shift), como em yynewstate.
		if n := int(yyPact[estado]); n > yyFlag {
			ler()
			if n += token; n >= 0 && n < yyLast {
				if prox := int(yyAct[n]); int(yyChk[prox]) == token {
					registrar(fmt.Sprintf("empilha %d", prox))
					estados = append(estados, prox)
					simbolos = append(simbolos, SimboloTexto(NomeDoToken(char)))
					char, token = -1, -1
					continue
				}
			}
		}

		// Ação padrão (redução, aceitação ou erro), como em yydefault.
		regra := int(yyDef[estado])
		if regra == -2 {
			ler()
			xi := 0
			for yyExca[xi] != -1 || int(yyExca[xi+1]) != estado {
				xi += 2
			}
			for xi += 2; yyExca[xi] >= 0 && int(yyExca[xi]) != token; xi += 2 {
			}
			if regra = int(yyExca[xi+1]); regra < 0 {
				registrar("aceita")
				return passos, true
			}
		}
		if regra == 0 {
			registrar("erro")
			return passos, false
		}

		p := g.Producoes[regra-1]
		registrar(fmt.Sprintf("reduz %d: %s", regra, p))
		estados = estados[:len(estados)-int(yyR2[regra])]
		simbolos = simbolos[:len(simbolos)-int(yyR2[regra])]

		// Desvio (goto) pelo não terminal reduzido.
		nt := int(yyR1[regra])
		base := int(yyPgo[nt])
		prox := 0
		if j := base + estados[len(estados)-1] + 1; j >= yyLast {
			prox = int(yyAct[base])
		} else if prox = int(yyAct[j]); int(yyChk[prox]) != -nt {
			prox = int(yyAct[base])
		}
		estados = append(estados, prox)
		simbolos = append(simbolos, p.Esquerda)
	}
	return passos, false
}

// PilhaTexto mostra a pilha de símbolos, como na etapa 2 (topo à direita).
func (p PassoLR) PilhaTexto() string {
	if len(p.Simbolos) <= 1 {
		return "(vazia)"
	}
	return strings.Join(p.Simbolos[1:], " ")
}

// EstadosTexto mostra a pilha de estados.
func (p PassoLR) EstadosTexto() string {
	partes := make([]string, len(p.Estados))
	for i, e := range p.Estados {
		partes[i] = fmt.Sprint(e)
	}
	return strings.Join(partes, " ")
}

// NumEstadosLALR é o número de estados do autômato LALR(1) gerado.
func NumEstadosLALR() int { return len(yyPact) }
