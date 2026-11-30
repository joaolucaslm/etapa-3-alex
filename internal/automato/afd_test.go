package automato

import (
	"slices"
	"testing"

	"analise-lexica/internal/alfabeto"
)

// AFD de brinquedo, independente da linguagem de comandos, para testar o AFD
// genérico: aceita cadeias sobre {a, b} que terminam em b.
func afdTerminaEmB() *AFD {
	m := Novo([]Estado{"p", "q", "erro"}, []alfabeto.Simbolo{"a", "b"}, "p", []Estado{"q"}, "erro")
	m.DefinirTransicao("p", "a", "p")
	m.DefinirTransicao("p", "b", "q")
	m.DefinirTransicao("q", "a", "p")
	m.DefinirTransicao("q", "b", "q")
	return m
}

func TestAFDGenerico(t *testing.T) {
	m := afdTerminaEmB()
	casos := []struct {
		cadeia []alfabeto.Simbolo
		aceita bool
	}{
		{nil, false},
		{[]alfabeto.Simbolo{"b"}, true},
		{[]alfabeto.Simbolo{"a", "b"}, true},
		{[]alfabeto.Simbolo{"b", "a"}, false},
		{[]alfabeto.Simbolo{"a", "x", "b"}, false}, // x fora do alfabeto: vai para o erro e fica lá
	}
	for _, c := range casos {
		aceita, passos := m.Reconhecer(c.cadeia)
		if aceita != c.aceita {
			t.Errorf("%v: aceita = %v, esperava %v", c.cadeia, aceita, c.aceita)
		}
		if len(passos) != len(c.cadeia) {
			t.Errorf("%v: o AFD deve registrar um passo por símbolo lido", c.cadeia)
		}
	}
}

func TestTracoDeExecucao(t *testing.T) {
	m := afdTerminaEmB()
	_, passos := m.Reconhecer([]alfabeto.Simbolo{"a", "x", "b"})
	esperado := []Passo{
		{"p", "a", "p"},
		{"p", "x", "erro"},    // transição indefinida ⇒ estado de erro
		{"erro", "b", "erro"}, // o erro é uma armadilha
	}
	if !slices.Equal(passos, esperado) {
		t.Errorf("traço = %v, esperava %v", passos, esperado)
	}
	if m.EstadoAlcancado(nil) != "p" {
		t.Error("para a cadeia vazia o estado alcançado deve ser o inicial")
	}
}

func TestDeltaTotalDaLinguagem(t *testing.T) {
	m := NovoAFDComandos()
	uteis := 0
	for _, q := range m.Estados {
		for _, a := range m.Alfabeto {
			p := m.Transicao(q, a)
			if !slices.Contains(m.Estados, p) {
				t.Fatalf("δ(%s, %s) = %s não pertence a Q", q, a, p)
			}
			if p != m.Erro {
				uteis++
			}
		}
	}
	// 2 ações + 4 dispositivos + 4 locais + 1 conector
	if uteis != 11 {
		t.Errorf("esperava 11 transições úteis, obtive %d", uteis)
	}
	for _, a := range m.Alfabeto {
		if m.Transicao(QErro, a) != QErro {
			t.Errorf("o estado de erro deve ser uma armadilha (símbolo %s)", a)
		}
	}
}
