package blocos

import (
	"strings"
	"testing"

	"analise-lexica/internal/alfabeto"
	"analise-lexica/internal/lexico"
)

func TestReconhecer(t *testing.T) {
	casos := []struct {
		entrada string
		aceita  bool
	}{
		{"LIGAR LUZ SALA", true}, // n = 0: L ⊆ L_bloco
		{"ABRE LIGAR LUZ SALA FECHA", true},
		{"ABRE ABRE ABRE LIGAR LUZ SALA E DESLIGAR TV QUARTO FECHA FECHA FECHA", true},
		{"", false},
		{"ABRE FECHA", false},                           // w = ε ∉ L
		{"ABRE LIGAR LUZ SALA", false},                  // falta FECHA
		{"ABRE LIGAR LUZ SALA FECHA FECHA", false},      // FECHA a mais
		{"LIGAR LUZ SALA FECHA", false},                 // FECHA sem ABRE
		{"ABRE LIGAR LUZ FECHA", false},                 // comando interno incompleto
		{"ABRE LIGAR ABRE LUZ SALA FECHA FECHA", false}, // ABRE no meio do comando
		{"ABRE LIGAR LUZ SALA FECHA LIGAR TV SALA", false},
	}
	for _, c := range casos {
		t.Run(c.entrada, func(t *testing.T) {
			cadeia, err := lexico.Analisar(c.entrada, alfabeto.SigmaLinha())
			if err != nil {
				t.Fatal(err)
			}
			r := Reconhecer(cadeia)
			if r.Aceita != c.aceita {
				t.Errorf("aceita = %v, esperava %v (%s)", r.Aceita, c.aceita, r.Motivo)
			}
		})
	}
}

// A pilha não tem limite de tamanho: o mesmo programa funciona para qualquer n.
// Um AFD com k estados falharia para algum n > k (Lema do Bombeamento).
func TestProfundidadeArbitraria(t *testing.T) {
	for _, n := range []int{1, 10, 1000} {
		abre := strings.Repeat("ABRE ", n)
		fecha := strings.Repeat(" FECHA", n)
		valida, _ := lexico.Analisar(abre+"LIGAR LUZ SALA"+fecha, alfabeto.SigmaLinha())
		bombeada, _ := lexico.Analisar(abre+"ABRE LIGAR LUZ SALA"+fecha, alfabeto.SigmaLinha())
		if !Reconhecer(valida).Aceita {
			t.Errorf("n=%d: cadeia balanceada deveria ser aceita", n)
		}
		if Reconhecer(bombeada).Aceita {
			t.Errorf("n=%d: cadeia com um ABRE a mais deveria ser rejeitada", n)
		}
	}
}
