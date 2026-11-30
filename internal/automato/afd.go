// Pacote automato implementa um Autômato Finito Determinístico (AFD) genérico,
// M = (Q, Σ, δ, q0, F), e o AFD específico da linguagem de comandos.
package automato

import "analise-lexica/internal/alfabeto"

// Estado é um elemento de Q.
type Estado string

// Passo registra uma transição executada: em Atual, leu Lido e foi para Proximo.
// A lista de passos é o "traço de execução" do autômato.
type Passo struct {
	Atual   Estado
	Lido    alfabeto.Simbolo
	Proximo Estado
}

// AFD é a 5-upla M = (Q, Σ, δ, q0, F).
//
// Delta guarda apenas as transições "úteis". Qualquer par (estado, símbolo)
// que não esteja em Delta leva ao estado de erro Erro. Assim δ é uma função
// TOTAL, como exige a definição de AFD, e o estado de erro fica explícito.
type AFD struct {
	Estados  []Estado                               // Q
	Alfabeto []alfabeto.Simbolo                     // Σ
	Delta    map[Estado]map[alfabeto.Simbolo]Estado // δ (parte útil)
	Inicial  Estado                                 // q0
	Finais   map[Estado]bool                        // F
	Erro     Estado                                 // estado de erro (armadilha), pertence a Q
}

// Novo cria um AFD sem transições. Use DefinirTransicao para preencher δ.
func Novo(estados []Estado, sigma []alfabeto.Simbolo, inicial Estado, finais []Estado, erro Estado) *AFD {
	m := &AFD{
		Estados:  estados,
		Alfabeto: sigma,
		Delta:    map[Estado]map[alfabeto.Simbolo]Estado{},
		Inicial:  inicial,
		Finais:   map[Estado]bool{},
		Erro:     erro,
	}
	for _, f := range finais {
		m.Finais[f] = true
	}
	return m
}

// DefinirTransicao define δ(de, a) = para.
func (m *AFD) DefinirTransicao(de Estado, a alfabeto.Simbolo, para Estado) {
	if m.Delta[de] == nil {
		m.Delta[de] = map[alfabeto.Simbolo]Estado{}
	}
	m.Delta[de][a] = para
}

// Transicao calcula δ(q, a). Se a transição não foi definida, o resultado é o
// estado de erro.
func (m *AFD) Transicao(q Estado, a alfabeto.Simbolo) Estado {
	if proximo, ok := m.Delta[q][a]; ok {
		return proximo
	}
	return m.Erro
}

// EhFinal informa se q ∈ F.
func (m *AFD) EhFinal(q Estado) bool { return m.Finais[q] }

// Reconhecer executa o AFD sobre a cadeia e devolve se ela foi aceita e o traço
// de execução.
//
// O autômato lê TODOS os símbolos, como na definição formal. Depois de cair no
// estado de erro ele permanece lá até o fim, porque o erro é uma armadilha.
// A cadeia é aceita se, e somente se, o estado alcançado ao final pertence a F.
func (m *AFD) Reconhecer(cadeia []alfabeto.Simbolo) (bool, []Passo) {
	q := m.Inicial
	passos := make([]Passo, 0, len(cadeia))
	for _, a := range cadeia {
		proximo := m.Transicao(q, a)
		passos = append(passos, Passo{Atual: q, Lido: a, Proximo: proximo})
		q = proximo
	}
	return m.EhFinal(q), passos
}

// EstadoAlcancado devolve o estado em que o AFD parou após executar os passos.
// Para a cadeia vazia (nenhum passo), o estado alcançado é o inicial.
func (m *AFD) EstadoAlcancado(passos []Passo) Estado {
	if len(passos) == 0 {
		return m.Inicial
	}
	return passos[len(passos)-1].Proximo
}
