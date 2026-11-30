// Testes table-driven da linguagem de comandos.
//
// A tabela de casos é reconhecedor.Bateria: a MESMA usada pelo comando
// "testar" e pelo relatório. O teste confere, para cada cadeia, se o
// resultado (aceita/rejeitada) e o tipo de erro são os esperados.
package automato_test

import (
	"slices"
	"testing"

	"analise-lexica/internal/alfabeto"
	"analise-lexica/internal/automato"
	"analise-lexica/internal/lexico"
	"analise-lexica/internal/reconhecedor"
)

func TestBateria(t *testing.T) {
	for i, c := range reconhecedor.Bateria {
		t.Run(c.Descricao, func(t *testing.T) {
			r := reconhecedor.Analisar(c.Entrada)
			if r.Aceita != c.EsperaAceitar() {
				t.Errorf("caso %d %q: obtido %s, esperado %s (%s)", i+1, c.Entrada,
					reconhecedor.Veredito(r.Aceita), reconhecedor.Veredito(c.EsperaAceitar()), r.Motivo)
			}
			if r.Categoria != c.Esperado {
				t.Errorf("caso %d %q: categoria %q, esperava %q", i+1, c.Entrada, r.Categoria, c.Esperado)
			}
			if r.Motivo == "" {
				t.Errorf("caso %d %q: todo resultado deve ter um motivo", i+1, c.Entrada)
			}
		})
	}
}

// Garante que a bateria cumpre o mínimo exigido e cobre todos os tipos de erro.
func TestCoberturaDaBateria(t *testing.T) {
	validas, invalidas := 0, 0
	categorias := map[reconhecedor.Categoria]bool{}
	for _, c := range reconhecedor.Bateria {
		if c.EsperaAceitar() {
			validas++
		} else {
			invalidas++
		}
		categorias[c.Esperado] = true
	}
	if validas < 10 || invalidas < 10 {
		t.Errorf("a bateria precisa de ao menos 10 válidas e 10 inválidas (tem %d e %d)", validas, invalidas)
	}
	for _, cat := range []reconhecedor.Categoria{
		reconhecedor.Aceita, reconhecedor.CadeiaVazia, reconhecedor.ErroLexico,
		reconhecedor.SimboloInesperado, reconhecedor.TerminaComConector, reconhecedor.ComandoIncompleto,
	} {
		if !categorias[cat] {
			t.Errorf("nenhum caso da categoria %q", cat)
		}
	}
}

func TestTracoDeUmaCadeiaAceita(t *testing.T) {
	m := automato.NovoAFDComandos()
	cadeia, _ := lexico.Analisar("LIGAR LUZ SALA E DESLIGAR TV QUARTO", alfabeto.Sigma())
	aceita, passos := m.Reconhecer(cadeia)
	if !aceita {
		t.Fatal("a cadeia deveria ser aceita")
	}
	var estados []automato.Estado
	for _, p := range passos {
		estados = append(estados, p.Proximo)
	}
	esperado := []automato.Estado{"q1", "q2", "q3", "q0", "q1", "q2", "q3"}
	if !slices.Equal(estados, esperado) {
		t.Errorf("sequência de estados = %v, esperava %v", estados, esperado)
	}
}
