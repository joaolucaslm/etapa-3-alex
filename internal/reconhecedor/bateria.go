package reconhecedor

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// Caso é um exemplo da bateria: a entrada, uma descrição e a categoria esperada.
type Caso struct {
	Descricao string
	Entrada   string
	Esperado  Categoria
}

// EsperaAceitar informa se o caso é uma cadeia válida.
func (c Caso) EsperaAceitar() bool { return c.Esperado == Aceita }

// Bateria é a lista ÚNICA de exemplos válidos e inválidos. Ela é usada:
//   - pelos testes automatizados (go test ./...);
//   - pelo comando "testar" da CLI;
//   - pelo relatório (tabelas de exemplos e saída dos testes).
//
// Assim, o que aparece no relatório é exatamente o que o programa testa.
var Bateria = []Caso{
	// ---------- cadeias válidas ----------
	{"comando simples", "LIGAR LUZ SALA", Aceita},
	{"comando simples", "DESLIGAR TV QUARTO", Aceita},
	{"comando simples", "LIGAR VENTILADOR COZINHA", Aceita},
	{"comando simples", "DESLIGAR PORTAO GARAGEM", Aceita},
	{"sintaticamente válido, semanticamente estranho", "LIGAR PORTAO SALA", Aceita},
	{"dois comandos", "DESLIGAR TV QUARTO E LIGAR VENTILADOR QUARTO", Aceita},
	{"três comandos", "LIGAR LUZ SALA E LIGAR LUZ COZINHA E DESLIGAR TV SALA", Aceita},
	{"liga e desliga o mesmo dispositivo", "LIGAR LUZ GARAGEM E DESLIGAR LUZ GARAGEM", Aceita},
	{"comando repetido", "LIGAR TV SALA E LIGAR TV SALA", Aceita},
	{"espaços extras são ignorados pelo léxico", "  LIGAR   LUZ  SALA  ", Aceita},
	{"mesmo dispositivo em três cômodos", "LIGAR TV SALA E LIGAR TV QUARTO E LIGAR TV COZINHA", Aceita},
	{"dois comandos", "DESLIGAR VENTILADOR QUARTO E LIGAR PORTAO GARAGEM", Aceita},

	// ---------- cadeias inválidas ----------
	{"cadeia vazia", "", CadeiaVazia},
	{"só espaços (cadeia vazia)", "   ", CadeiaVazia},
	{"palavra fora do alfabeto", "LIGAR LAMPADA SALA", ErroLexico},
	{"minúsculas", "ligar luz sala", ErroLexico},
	{"maiúsculas e minúsculas misturadas", "Ligar LUZ SALA", ErroLexico},
	{"ordem errada: dispositivo primeiro", "LUZ LIGAR SALA", SimboloInesperado},
	{"ordem errada: local antes do dispositivo", "LIGAR SALA LUZ", SimboloInesperado},
	{"comando incompleto: falta o local", "LIGAR LUZ", ComandoIncompleto},
	{"comando incompleto: só a ação", "LIGAR", ComandoIncompleto},
	{"E no início", "E LIGAR LUZ SALA", SimboloInesperado},
	{"E no fim", "LIGAR LUZ SALA E", TerminaComConector},
	{"E E duplicado", "LIGAR LUZ SALA E E DESLIGAR TV SALA", SimboloInesperado},
	{"falta o conector entre comandos", "LIGAR LUZ SALA DESLIGAR TV SALA", SimboloInesperado},
	{"duas ações seguidas", "LIGAR DESLIGAR LUZ SALA", SimboloInesperado},
	{"dois locais", "LIGAR LUZ SALA QUARTO", SimboloInesperado},
	{"segundo comando incompleto", "LIGAR LUZ SALA E DESLIGAR TV", ComandoIncompleto},
}

// Execucao é o resultado de rodar um caso da bateria.
type Execucao struct {
	Numero    int
	Caso      Caso
	Resultado Resultado
}

// Conforme informa se o programa obteve exatamente a categoria esperada.
func (e Execucao) Conforme() bool { return e.Resultado.Categoria == e.Caso.Esperado }

// ExecutarBateria roda todos os casos da bateria.
func ExecutarBateria() []Execucao {
	execs := make([]Execucao, len(Bateria))
	for i, c := range Bateria {
		execs[i] = Execucao{Numero: i + 1, Caso: c, Resultado: Analisar(c.Entrada)}
	}
	return execs
}

// EscreverTabelaTestes imprime a tabela de resultados da bateria (é a saída do
// comando "testar") e devolve true se todos os casos se comportaram como esperado.
func EscreverTabelaTestes(saida io.Writer) bool {
	execs := ExecutarBateria()
	w := tabwriter.NewWriter(saida, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "#\tESPERADO\tOBTIDO\tCATEGORIA OBTIDA\tCADEIA")

	validas, invalidas, divergencias := 0, 0, 0
	for _, e := range execs {
		if e.Caso.EsperaAceitar() {
			validas++
		} else {
			invalidas++
		}
		aviso := ""
		if !e.Conforme() {
			divergencias++
			aviso = fmt.Sprintf("  <-- DIVERGÊNCIA (esperava categoria %q)", e.Caso.Esperado)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%q%s\n", e.Numero,
			Veredito(e.Caso.EsperaAceitar()), Veredito(e.Resultado.Aceita),
			e.Resultado.Categoria, e.Caso.Entrada, aviso)
	}
	w.Flush()

	fmt.Fprintf(saida, "\nResumo: %d casos (%d válidos, %d inválidos); %d conforme o esperado, %d divergência(s).\n",
		len(execs), validas, invalidas, len(execs)-divergencias, divergencias)
	return divergencias == 0
}
