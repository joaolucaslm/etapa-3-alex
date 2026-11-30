package lexico

import (
	"errors"
	"slices"
	"testing"

	"analise-lexica/internal/alfabeto"
)

func TestAnalisar(t *testing.T) {
	sigma := alfabeto.Sigma()
	casos := []struct {
		nome     string
		entrada  string
		esperado []alfabeto.Simbolo
		erro     bool
		sugestao alfabeto.Simbolo
	}{
		{"comando simples", "LIGAR LUZ SALA", []alfabeto.Simbolo{"LIGAR", "LUZ", "SALA"}, false, ""},
		{"espaços, tabs e quebras de linha", "  LIGAR\tLUZ \n SALA ", []alfabeto.Simbolo{"LIGAR", "LUZ", "SALA"}, false, ""},
		{"vazia vira cadeia vazia", "", []alfabeto.Simbolo{}, false, ""},
		{"o léxico não verifica a ordem", "SALA LUZ LIGAR", []alfabeto.Simbolo{"SALA", "LUZ", "LIGAR"}, false, ""},
		{"palavra desconhecida", "LIGAR LAMPADA SALA", nil, true, ""},
		{"minúsculas com sugestão", "ligar LUZ SALA", nil, true, "LIGAR"},
		{"ABRE não pertence a Σ", "ABRE LIGAR LUZ SALA FECHA", nil, true, ""},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			cadeia, err := Analisar(c.entrada, sigma)
			if c.erro {
				var el *ErroLexico
				if !errors.As(err, &el) {
					t.Fatalf("esperava ErroLexico, obtive %v", err)
				}
				if el.Sugestao != c.sugestao {
					t.Errorf("sugestão = %q, esperava %q", el.Sugestao, c.sugestao)
				}
				return
			}
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if !slices.Equal(cadeia, c.esperado) {
				t.Errorf("cadeia = %v, esperava %v", cadeia, c.esperado)
			}
		})
	}
}

func TestAnalisarComSigmaLinha(t *testing.T) {
	cadeia, err := Analisar("ABRE LIGAR LUZ SALA FECHA", alfabeto.SigmaLinha())
	if err != nil {
		t.Fatalf("com Σ' a entrada deveria ser traduzida: %v", err)
	}
	if len(cadeia) != 5 {
		t.Errorf("esperava 5 símbolos, obtive %d", len(cadeia))
	}
}
