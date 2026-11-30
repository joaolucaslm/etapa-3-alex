// Pacote reconhecedor junta as duas etapas do reconhecimento:
//
//  1. o léxico traduz o texto em uma cadeia de símbolos de Σ;
//  2. o AFD decide se essa cadeia pertence à linguagem.
//
// Ele também explica, em português, o motivo da aceitação ou da rejeição.
package reconhecedor

import (
	"fmt"

	"analise-lexica/internal/alfabeto"
	"analise-lexica/internal/automato"
	"analise-lexica/internal/lexico"
)

// Categoria classifica o resultado do reconhecimento.
type Categoria string

const (
	Aceita             Categoria = "aceita"
	CadeiaVazia        Categoria = "cadeia vazia"
	ErroLexico         Categoria = "erro léxico"
	SimboloInesperado  Categoria = "símbolo inesperado"
	TerminaComConector Categoria = "termina com E"
	ComandoIncompleto  Categoria = "comando incompleto"
)

// Resultado reúne tudo o que aconteceu ao analisar uma entrada.
type Resultado struct {
	Entrada     string
	Simbolos    []alfabeto.Simbolo // cadeia produzida pelo léxico
	Aceita      bool
	Passos      []automato.Passo // traço de execução do AFD
	EstadoFinal automato.Estado  // estado em que o AFD parou
	Categoria   Categoria
	Motivo      string
}

// afd é o autômato da linguagem, criado uma única vez.
var afd = automato.NovoAFDComandos()

// AFD devolve o autômato usado pelo reconhecedor.
func AFD() *automato.AFD { return afd }

// Analisar executa léxico + AFD sobre a entrada.
func Analisar(entrada string) Resultado {
	r := Resultado{Entrada: entrada}

	simbolos, err := lexico.Analisar(entrada, alfabeto.Sigma())
	if err != nil {
		// A entrada nem é uma cadeia de Σ*, logo não pode pertencer a L ⊆ Σ*.
		r.Categoria = ErroLexico
		r.Motivo = "erro léxico: " + err.Error()
		return r
	}

	r.Simbolos = simbolos
	r.Aceita, r.Passos = afd.Reconhecer(simbolos)
	r.EstadoFinal = afd.EstadoAlcancado(r.Passos)
	r.Categoria, r.Motivo = diagnosticar(r)
	return r
}

// diagnosticar explica o resultado olhando o traço de execução do AFD.
// A decisão (aceita ou não) já foi tomada pelo AFD; aqui só a explicamos.
func diagnosticar(r Resultado) (Categoria, string) {
	if r.Aceita {
		comandos := 1 // cada E acrescenta um comando
		for _, s := range r.Simbolos {
			if s == alfabeto.E {
				comandos++
			}
		}
		return Aceita, fmt.Sprintf("o AFD leu %d símbolos e parou em %s ∈ F (%d comando(s))",
			len(r.Simbolos), r.EstadoFinal, comandos)
	}

	if len(r.Simbolos) == 0 {
		return CadeiaVazia, fmt.Sprintf("cadeia vazia: ε ∉ L, pois o AFD fica em %s, que não é final", afd.Inicial)
	}

	// Primeiro passo que levou ao estado de erro: símbolo fora de lugar.
	for i, p := range r.Passos {
		if p.Proximo == afd.Erro {
			return SimboloInesperado, fmt.Sprintf("passo %d: em %s o AFD esperava %s, mas leu %s e foi para %s",
				i+1, p.Atual, automato.Espera(p.Atual), p.Lido, p.Proximo)
		}
	}

	// Leu tudo sem erro, mas parou em um estado não final.
	if r.EstadoFinal == automato.Q0 {
		return TerminaComConector, fmt.Sprintf("a cadeia termina com o conector E: o AFD parou em %s, "+
			"que não é final (faltou um comando depois do E)", r.EstadoFinal)
	}
	return ComandoIncompleto, fmt.Sprintf("comando incompleto: o AFD parou em %s, que não é final (faltou %s)",
		r.EstadoFinal, automato.Espera(r.EstadoFinal))
}

// Veredito devolve "ACEITA" ou "REJEITADA".
func Veredito(aceita bool) string {
	if aceita {
		return "ACEITA"
	}
	return "REJEITADA"
}
