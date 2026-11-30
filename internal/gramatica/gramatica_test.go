package gramatica

import (
	"math/rand/v2"
	"slices"
	"testing"

	"analise-lexica/internal/alfabeto"
	"analise-lexica/internal/automato"
)

// A gramática escrita à mão deve ser exatamente a obtida pela construção
// AFD → gramática (cada transição vira uma produção, cada final vira A → ε).
func TestGramaticaIgualAConstrucaoDoAFD(t *testing.T) {
	manual := Comandos()
	construida := DoAFD(automato.NovoAFDComandos(), VariavelDoEstado)

	if !slices.Equal(manual.Variaveis, construida.Variaveis) {
		t.Errorf("V difere: %v x %v", manual.Variaveis, construida.Variaveis)
	}
	if manual.Inicial != construida.Inicial {
		t.Errorf("variável inicial difere: %s x %s", manual.Inicial, construida.Inicial)
	}
	for _, p := range construida.Producoes {
		if !slices.Contains(manual.Producoes, p) {
			t.Errorf("falta na gramática manual: %s", p)
		}
	}
	for _, p := range manual.Producoes {
		if !slices.Contains(construida.Producoes, p) {
			t.Errorf("sobra na gramática manual: %s", p)
		}
	}
}

// Compara AFD, gramática, gramática sem ε e expressão regular em TODAS as
// cadeias de Σ* com até 4 símbolos (16 105 cadeias) e em cadeias aleatórias
// maiores. Os quatro precisam concordar sempre.
func TestEquivalenciaAFDGramaticaRegex(t *testing.T) {
	m := automato.NovoAFDComandos()
	g := Comandos()
	gSemE := g.SemEpsilon()
	re := RegexGo()
	sigma := alfabeto.Sigma()

	conferir := func(cadeia []alfabeto.Simbolo) {
		afd, _ := m.Reconhecer(cadeia)
		gram := g.Gera(cadeia)
		gram2 := gSemE.Gera(cadeia)
		regex := re.MatchString(alfabeto.Juntar(cadeia, " "))
		if afd != gram || afd != gram2 || afd != regex {
			t.Fatalf("%v: AFD=%v gramática=%v sem-ε=%v regex=%v", cadeia, afd, gram, gram2, regex)
		}
	}

	var gerar func(prefixo []alfabeto.Simbolo, falta int)
	gerar = func(prefixo []alfabeto.Simbolo, falta int) {
		conferir(prefixo)
		if falta == 0 {
			return
		}
		for _, a := range sigma {
			gerar(append(slices.Clone(prefixo), a), falta-1)
		}
	}
	gerar(nil, 4)

	// Cadeias aleatórias longas: metade construída como válida, metade sorteada.
	rng := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		var cadeia []alfabeto.Simbolo
		if rng.IntN(2) == 0 {
			for n := 1 + rng.IntN(5); n > 0; n-- {
				cadeia = append(cadeia,
					sortear(rng, alfabeto.DaClasse(alfabeto.Acao)),
					sortear(rng, alfabeto.DaClasse(alfabeto.Dispositivo)),
					sortear(rng, alfabeto.DaClasse(alfabeto.Local)))
				if n > 1 {
					cadeia = append(cadeia, alfabeto.E)
				}
			}
		} else {
			for n := rng.IntN(16); n > 0; n-- {
				cadeia = append(cadeia, sortear(rng, sigma))
			}
		}
		conferir(cadeia)
	}
}

func TestDerivacao(t *testing.T) {
	g := Comandos()
	cadeia := []alfabeto.Simbolo{"LIGAR", "LUZ", "SALA", "E", "DESLIGAR", "TV", "QUARTO"}
	passos, ok := g.Derivar(cadeia)
	if !ok {
		t.Fatal("a cadeia deveria ser derivável")
	}
	// 7 terminais + a produção C → ε
	if len(passos) != 8 {
		t.Fatalf("esperava 8 passos, obtive %d", len(passos))
	}
	if passos[0].Forma != "LIGAR D" {
		t.Errorf("primeira forma sentencial = %q", passos[0].Forma)
	}
	if final := passos[len(passos)-1].Forma; final != alfabeto.Juntar(cadeia, " ") {
		t.Errorf("a derivação deve terminar na cadeia, terminou em %q", final)
	}
	if _, ok := g.Derivar([]alfabeto.Simbolo{"LIGAR", "LUZ"}); ok {
		t.Error("LIGAR LUZ não deveria ser derivável")
	}
}

func sortear(rng *rand.Rand, s []alfabeto.Simbolo) alfabeto.Simbolo {
	return s[rng.IntN(len(s))]
}
