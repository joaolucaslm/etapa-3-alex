// Pacote blocos ilustra uma extensão da linguagem que NÃO é regular.
//
// Alfabeto estendido: Σ' = Σ ∪ {ABRE, FECHA}
// Linguagem:          L_bloco = { ABRE^n w FECHA^n | n ≥ 0 e w ∈ L }
//
// Exemplo: ABRE ABRE LIGAR LUZ SALA FECHA FECHA.
//
// Para aceitar, é preciso conferir que o número de FECHA é igual ao número de
// ABRE. Como n não tem limite, nenhum AFD (que tem memória finita) consegue
// fazer isso; a prova pelo Lema do Bombeamento está no relatório. Aqui usamos
// uma PILHA, como num autômato com pilha: cada ABRE empilha, cada FECHA
// desempilha, e o comando do meio é verificado pelo AFD da linguagem L.
package blocos

import (
	"fmt"
	"slices"

	"analise-lexica/internal/alfabeto"
	"analise-lexica/internal/automato"
)

// GLC é a gramática livre de contexto de L_bloco. As produções de S, D, L e C
// são as mesmas da gramática regular de L; só a produção de B é nova.
const GLC = `G' = (V', Σ', P', B), onde:
  V' = {B, S, D, L, C}
  Σ' = Σ ∪ {ABRE, FECHA}
  P' = {
    B → ABRE B FECHA | S
    S → LIGAR D | DESLIGAR D
    D → LUZ L | TV L | VENTILADOR L | PORTAO L
    L → SALA C | QUARTO C | COZINHA C | GARAGEM C
    C → E S | ε
  }`

// Passo registra o que o reconhecedor fez ao ler um símbolo.
type Passo struct {
	Lido  alfabeto.Simbolo
	Acao  string
	Pilha []alfabeto.Simbolo // conteúdo da pilha após o passo (topo à direita)
}

// Resultado do reconhecimento de uma cadeia de Σ'*.
type Resultado struct {
	Aceita bool
	Passos []Passo
	Motivo string
}

// Reconhecer decide se a cadeia pertence a L_bloco.
//
// A leitura tem três fases: (1) ABREs, empilhando; (2) o comando w, lido pelo
// AFD de L; (3) FECHAs, desempilhando. Aceita se w ∈ L e a pilha termina vazia.
func Reconhecer(cadeia []alfabeto.Simbolo) Resultado {
	m := automato.NovoAFDComandos()
	q := m.Inicial
	var pilha []alfabeto.Simbolo
	var passos []Passo
	leuComando := false // já entrou na fase (2)?
	fechando := false   // já entrou na fase (3)?

	registrar := func(a alfabeto.Simbolo, acao string) {
		passos = append(passos, Passo{Lido: a, Acao: acao, Pilha: slices.Clone(pilha)})
	}
	rejeitar := func(formato string, args ...any) Resultado {
		return Resultado{Aceita: false, Passos: passos, Motivo: fmt.Sprintf(formato, args...)}
	}

	for i, a := range cadeia {
		switch a {
		case alfabeto.ABRE:
			if leuComando || fechando {
				return rejeitar("símbolo %d: ABRE só pode aparecer antes do comando", i+1)
			}
			pilha = append(pilha, alfabeto.ABRE)
			registrar(a, "empilha ABRE")

		case alfabeto.FECHA:
			if !fechando {
				// Primeiro FECHA: o conteúdo do bloco precisa estar completo.
				if !m.EhFinal(q) {
					return rejeitar("símbolo %d: o conteúdo do bloco não pertence a L (AFD em %s, que não é final)", i+1, q)
				}
				fechando = true
			}
			if len(pilha) == 0 {
				return rejeitar("símbolo %d: FECHA sem ABRE correspondente (pilha vazia)", i+1)
			}
			pilha = pilha[:len(pilha)-1]
			registrar(a, "desempilha ABRE")

		default:
			if fechando {
				return rejeitar("símbolo %d: comando depois de FECHA", i+1)
			}
			leuComando = true
			proximo := m.Transicao(q, a)
			registrar(a, fmt.Sprintf("AFD: δ(%s, %s) = %s", q, a, proximo))
			if proximo == m.Erro {
				return rejeitar("símbolo %d: comando interno inválido (em %s o AFD esperava %s)", i+1, q, automato.Espera(q))
			}
			q = proximo
		}
	}

	if !fechando && !m.EhFinal(q) {
		return rejeitar("fim da cadeia: o conteúdo do bloco não pertence a L (AFD em %s, que não é final)", q)
	}
	if len(pilha) > 0 {
		return rejeitar("fim da cadeia: a pilha ainda tem %d ABRE sem FECHA", len(pilha))
	}
	return Resultado{Aceita: true, Passos: passos, Motivo: "o comando interno pertence a L e a pilha terminou vazia"}
}

// PilhaTexto mostra a pilha com o topo à direita, ou "vazia".
func PilhaTexto(pilha []alfabeto.Simbolo) string {
	if len(pilha) == 0 {
		return "vazia"
	}
	return alfabeto.Juntar(pilha, " ")
}
