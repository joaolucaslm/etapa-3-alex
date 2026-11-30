package automato

import "analise-lexica/internal/alfabeto"

// Estados do AFD da linguagem de comandos.
const (
	Q0    Estado = "q0"    // início de um comando: espera uma ação
	Q1    Estado = "q1"    // leu a ação: espera um dispositivo
	Q2    Estado = "q2"    // leu o dispositivo: espera um local
	Q3    Estado = "q3"    // comando completo (FINAL): espera E ou o fim
	QErro Estado = "qerro" // erro: transição indefinida (armadilha)
)

// NovoAFDComandos monta o AFD que reconhece a linguagem
//
//	L = { k1 E k2 E ... E kn | n ≥ 1 e cada ki = AÇÃO DISPOSITIVO LOCAL }
//
// Diagrama resumido (transições não mostradas vão para qerro):
//
//	→ q0 --AÇÃO--> q1 --DISPOSITIVO--> q2 --LOCAL--> ((q3))
//	   ^                                               |
//	   +--------------------- E ----------------------+
func NovoAFDComandos() *AFD {
	m := Novo(
		[]Estado{Q0, Q1, Q2, Q3, QErro}, // Q
		alfabeto.Sigma(),                // Σ
		Q0,                              // q0
		[]Estado{Q3},                    // F
		QErro,                           // estado de erro
	)

	for _, a := range alfabeto.DaClasse(alfabeto.Acao) {
		m.DefinirTransicao(Q0, a, Q1)
	}
	for _, a := range alfabeto.DaClasse(alfabeto.Dispositivo) {
		m.DefinirTransicao(Q1, a, Q2)
	}
	for _, a := range alfabeto.DaClasse(alfabeto.Local) {
		m.DefinirTransicao(Q2, a, Q3)
	}
	m.DefinirTransicao(Q3, alfabeto.E, Q0)

	return m
}

// Significado descreve, em palavras, o papel de cada estado.
func Significado(q Estado) string {
	switch q {
	case Q0:
		return "início de comando"
	case Q1:
		return "ação lida"
	case Q2:
		return "dispositivo lido"
	case Q3:
		return "comando completo (final)"
	case QErro:
		return "erro (armadilha)"
	}
	return ""
}

// Espera descreve o que o AFD espera ler quando está no estado q.
// É usada para explicar o motivo de uma rejeição.
func Espera(q Estado) string {
	switch q {
	case Q0:
		return "uma AÇÃO (" + alfabeto.ListaDaClasse(alfabeto.Acao) + ")"
	case Q1:
		return "um DISPOSITIVO (" + alfabeto.ListaDaClasse(alfabeto.Dispositivo) + ")"
	case Q2:
		return "um LOCAL (" + alfabeto.ListaDaClasse(alfabeto.Local) + ")"
	case Q3:
		return "o conector E ou o fim da cadeia"
	}
	return "nada (estado de erro)"
}
