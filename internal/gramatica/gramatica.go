// Pacote gramatica representa gramáticas regulares lineares à direita como
// DADOS, G = (V, Σ, P, S), e oferece impressão formal e derivação de cadeias.
package gramatica

import (
	"fmt"
	"strings"

	"analise-lexica/internal/alfabeto"
	"analise-lexica/internal/automato"
)

// Epsilon representa a cadeia vazia ε no lado direito de uma produção.
const Epsilon alfabeto.Simbolo = ""

// Producao é uma regra linear à direita em uma destas formas:
//
//	A → a B   (Terminal = a, Direita = B)
//	A → a     (Terminal = a, Direita = "")
//	A → ε     (Terminal = Epsilon, Direita = "")
type Producao struct {
	Esquerda string           // variável do lado esquerdo (A)
	Terminal alfabeto.Simbolo // símbolo terminal (a), ou Epsilon
	Direita  string           // variável do lado direito (B), ou "" se não houver
}

// EhEpsilon informa se a produção é da forma A → ε.
func (p Producao) EhEpsilon() bool { return p.Terminal == Epsilon && p.Direita == "" }

// LadoDireito devolve o lado direito em texto, por exemplo "LIGAR D" ou "ε".
func (p Producao) LadoDireito() string {
	if p.EhEpsilon() {
		return "ε"
	}
	return strings.TrimSpace(string(p.Terminal) + " " + p.Direita)
}

func (p Producao) String() string { return p.Esquerda + " → " + p.LadoDireito() }

// Gramatica é a 4-upla G = (V, Σ, P, S).
type Gramatica struct {
	Variaveis []string           // V
	Terminais []alfabeto.Simbolo // Σ
	Producoes []Producao         // P
	Inicial   string             // S
}

// ProducoesDe devolve as produções cujo lado esquerdo é v.
func (g Gramatica) ProducoesDe(v string) []Producao {
	var r []Producao
	for _, p := range g.Producoes {
		if p.Esquerda == v {
			r = append(r, p)
		}
	}
	return r
}

// Formal devolve a gramática em notação formal, agrupando as alternativas de
// cada variável com "|".
func (g Gramatica) Formal() string {
	var b strings.Builder
	fmt.Fprintln(&b, "G = (V, Σ, P, S), onde:")
	fmt.Fprintf(&b, "  V = {%s}\n", strings.Join(g.Variaveis, ", "))
	fmt.Fprintf(&b, "  Σ = {%s}\n", alfabeto.Juntar(g.Terminais, ", "))
	fmt.Fprintf(&b, "  S = %s (variável inicial)\n", g.Inicial)
	fmt.Fprintln(&b, "  P = {")
	for _, v := range g.Variaveis {
		var alternativas []string
		for _, p := range g.ProducoesDe(v) {
			alternativas = append(alternativas, p.LadoDireito())
		}
		if len(alternativas) > 0 {
			fmt.Fprintf(&b, "    %s → %s\n", v, strings.Join(alternativas, " | "))
		}
	}
	fmt.Fprintln(&b, "  }")
	return b.String()
}

// PassoDerivacao é um passo α ⇒ β: a produção aplicada e a forma sentencial β
// obtida.
type PassoDerivacao struct {
	Producao Producao
	Forma    string
}

// Derivar procura uma derivação mais à esquerda S ⇒* cadeia. Devolve os passos
// e true se a cadeia é gerada pela gramática.
//
// Numa gramática linear à direita toda forma sentencial é "terminais seguidos
// de no máximo uma variável", então basta, a cada passo, escolher uma produção
// da variável atual cujo terminal seja o próximo símbolo da cadeia.
func (g Gramatica) Derivar(cadeia []alfabeto.Simbolo) ([]PassoDerivacao, bool) {
	producoes, ok := g.derivar(g.Inicial, cadeia)
	if !ok {
		return nil, false
	}

	var passos []PassoDerivacao
	var prefixo []string // terminais já gerados
	for _, p := range producoes {
		if p.Terminal != Epsilon {
			prefixo = append(prefixo, string(p.Terminal))
		}
		partes := append([]string{}, prefixo...)
		if p.Direita != "" {
			partes = append(partes, p.Direita)
		}
		forma := strings.Join(partes, " ")
		if forma == "" {
			forma = "ε"
		}
		passos = append(passos, PassoDerivacao{Producao: p, Forma: forma})
	}
	return passos, true
}

// derivar tenta gerar resto a partir da variável v (busca em profundidade).
func (g Gramatica) derivar(v string, resto []alfabeto.Simbolo) ([]Producao, bool) {
	for _, p := range g.ProducoesDe(v) {
		switch {
		case p.EhEpsilon():
			if len(resto) == 0 {
				return []Producao{p}, true
			}
		case len(resto) > 0 && p.Terminal == resto[0]:
			if p.Direita == "" {
				if len(resto) == 1 {
					return []Producao{p}, true
				}
				continue
			}
			if usadas, ok := g.derivar(p.Direita, resto[1:]); ok {
				return append([]Producao{p}, usadas...), true
			}
		}
	}
	return nil, false
}

// Gera informa se a cadeia pertence a L(G).
func (g Gramatica) Gera(cadeia []alfabeto.Simbolo) bool {
	_, ok := g.derivar(g.Inicial, cadeia)
	return ok
}

// SemEpsilon devolve uma gramática equivalente sem produções A → ε.
// Para cada A → a B com B → ε acrescenta A → a; depois remove as produções ε.
// Vale quando a variável inicial não gera ε (aqui ε ∉ L, então vale).
func (g Gramatica) SemEpsilon() Gramatica {
	anulavel := map[string]bool{}
	for _, p := range g.Producoes {
		if p.EhEpsilon() {
			anulavel[p.Esquerda] = true
		}
	}
	nova := g
	nova.Producoes = nil
	for _, p := range g.Producoes {
		if p.EhEpsilon() {
			continue
		}
		nova.Producoes = append(nova.Producoes, p)
		if anulavel[p.Direita] {
			nova.Producoes = append(nova.Producoes, Producao{Esquerda: p.Esquerda, Terminal: p.Terminal})
		}
	}
	return nova
}

// DoAFD constrói a gramática linear à direita equivalente a um AFD
// (construção clássica):
//
//   - cada estado q (exceto o de erro) vira a variável nomes[q];
//   - cada transição δ(p, a) = q, com q diferente do erro, vira p → a q;
//   - cada estado final q vira q → ε;
//   - o estado inicial vira a variável inicial.
func DoAFD(m *automato.AFD, nomes map[automato.Estado]string) Gramatica {
	g := Gramatica{Terminais: m.Alfabeto, Inicial: nomes[m.Inicial]}
	for _, c := range Correspondencias(m, nomes) {
		g.Producoes = append(g.Producoes, c.Producao)
	}
	for _, q := range m.Estados {
		if q != m.Erro {
			g.Variaveis = append(g.Variaveis, nomes[q])
		}
	}
	return g
}

// Correspondencia liga um elemento do AFD à produção que ele gera.
// Se Final for true, a correspondência é "q ∈ F ↔ q → ε"; caso contrário é
// "δ(Transicao.Atual, Transicao.Lido) = Transicao.Proximo ↔ produção".
type Correspondencia struct {
	Transicao automato.Passo
	Final     bool
	Producao  Producao
}

// Correspondencias lista, estado por estado, cada transição útil e cada estado
// final do AFD junto com a produção correspondente.
func Correspondencias(m *automato.AFD, nomes map[automato.Estado]string) []Correspondencia {
	var r []Correspondencia
	for _, q := range m.Estados {
		if q == m.Erro {
			continue
		}
		for _, a := range m.Alfabeto {
			p := m.Transicao(q, a)
			if p == m.Erro {
				continue
			}
			r = append(r, Correspondencia{
				Transicao: automato.Passo{Atual: q, Lido: a, Proximo: p},
				Producao:  Producao{Esquerda: nomes[q], Terminal: a, Direita: nomes[p]},
			})
		}
		if m.EhFinal(q) {
			r = append(r, Correspondencia{
				Transicao: automato.Passo{Atual: q},
				Final:     true,
				Producao:  Producao{Esquerda: nomes[q], Terminal: Epsilon},
			})
		}
	}
	return r
}
