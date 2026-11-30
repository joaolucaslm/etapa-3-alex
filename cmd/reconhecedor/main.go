// Comando reconhecedor: interface de linha de comando para a linguagem de
// comandos de automação residencial.
//
// Uso:
//
//	reconhecedor reconhecer "LIGAR LUZ SALA"
//	reconhecedor rastrear   "LIGAR LUZ SALA E DESLIGAR TV QUARTO"
//	reconhecedor testar
//	reconhecedor gramatica
//	reconhecedor automato
//	reconhecedor dot [arquivo.dot]
//	reconhecedor blocos     "ABRE LIGAR LUZ SALA FECHA"
package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"analise-lexica/internal/alfabeto"
	"analise-lexica/internal/automato"
	"analise-lexica/internal/blocos"
	"analise-lexica/internal/gramatica"
	"analise-lexica/internal/lexico"
	"analise-lexica/internal/reconhecedor"
)

// Códigos de saída.
const (
	saidaOK        = 0 // cadeia aceita / comando executado
	saidaRejeitada = 1 // cadeia rejeitada / algum teste divergiu
	saidaUso       = 2 // uso incorreto da CLI
)

const ajuda = `Reconhecedor da linguagem de comandos de automação residencial.

Uso: reconhecedor <comando> [argumentos]

Comandos:
  reconhecer "CADEIA"   diz se a cadeia é ACEITA ou REJEITADA e o motivo
  rastrear   "CADEIA"   mostra passo a passo as transições do AFD
  testar                roda a bateria de exemplos válidos e inválidos
  gramatica             imprime a gramática formal G = (V, Σ, P, S)
  automato              imprime a 5-upla M = (Q, Σ, δ, q0, F) e a tabela de transição
  dot [ARQUIVO]         gera o diagrama do AFD em Graphviz DOT (padrão: automato.dot; "-" = tela)
  blocos     "CADEIA"   reconhece a extensão NÃO regular ABRE^n w FECHA^n (usa pilha)
  ajuda                 mostra esta mensagem

Exemplo:
  reconhecedor reconhecer "DESLIGAR TV QUARTO E LIGAR VENTILADOR QUARTO"

Códigos de saída: 0 = aceita/ok, 1 = rejeitada/teste divergente, 2 = uso incorreto.
`

func main() {
	prepararConsole()
	os.Exit(executar(os.Args[1:]))
}

func executar(args []string) int {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return saidaUso
	}
	comando, resto := args[0], args[1:]

	switch comando {
	case "reconhecer", "rastrear", "blocos":
		if len(resto) == 0 {
			fmt.Fprintf(os.Stderr, "erro: informe a cadeia, por exemplo: reconhecedor %s \"LIGAR LUZ SALA\"\n", comando)
			return saidaUso
		}
		// As palavras podem vir entre aspas ou como argumentos separados.
		entrada := strings.Join(resto, " ")
		switch comando {
		case "reconhecer":
			return cmdReconhecer(entrada)
		case "rastrear":
			return cmdRastrear(entrada)
		default:
			return cmdBlocos(entrada)
		}
	case "testar":
		return cmdTestar()
	case "gramatica":
		cmdGramatica()
		return saidaOK
	case "automato":
		cmdAutomato()
		return saidaOK
	case "dot":
		arquivo := "automato.dot"
		if len(resto) > 0 {
			arquivo = resto[0]
		}
		return cmdDot(arquivo)
	case "ajuda", "-h", "--help", "help":
		fmt.Print(ajuda)
		return saidaOK
	}

	fmt.Fprintf(os.Stderr, "erro: comando desconhecido %q\n\n%s", comando, ajuda)
	return saidaUso
}

func cmdReconhecer(entrada string) int {
	r := reconhecedor.Analisar(entrada)
	imprimirCabecalho(r)
	fmt.Printf("Resultado: %s\n", reconhecedor.Veredito(r.Aceita))
	fmt.Printf("Motivo:    %s\n", r.Motivo)
	return codigo(r.Aceita)
}

func cmdRastrear(entrada string) int {
	r := reconhecedor.Analisar(entrada)
	imprimirCabecalho(r)
	fmt.Println()

	if r.Categoria == reconhecedor.ErroLexico {
		fmt.Println("O AFD não foi executado: a entrada não é uma cadeia de Σ*.")
	} else {
		m := reconhecedor.AFD()
		if len(r.Passos) == 0 {
			fmt.Printf("Nenhum símbolo lido: o AFD permanece no estado inicial %s.\n", m.Inicial)
		} else {
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "PASSO\tESTADO ATUAL\tSÍMBOLO LIDO\tPRÓXIMO ESTADO")
			for i, p := range r.Passos {
				fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", i+1, p.Atual, p.Lido, p.Proximo)
			}
			w.Flush()
		}
		final := "não final"
		if m.EhFinal(r.EstadoFinal) {
			final = "final"
		}
		fmt.Printf("\nEstado alcançado: %s (%s)\n", r.EstadoFinal, final)
	}
	fmt.Printf("Resultado: %s\n", reconhecedor.Veredito(r.Aceita))
	fmt.Printf("Motivo:    %s\n", r.Motivo)
	return codigo(r.Aceita)
}

func cmdTestar() int {
	fmt.Println("Bateria de testes da linguagem (mesmos casos usados em go test e no relatório)")
	fmt.Println()
	if reconhecedor.EscreverTabelaTestes(os.Stdout) {
		return saidaOK
	}
	return saidaRejeitada
}

func cmdGramatica() {
	g := gramatica.Comandos()
	fmt.Println("Gramática regular (linear à direita) da linguagem:")
	fmt.Println()
	fmt.Print(g.Formal())

	fmt.Println()
	fmt.Println("Forma equivalente sem produções ε:")
	semE := g.SemEpsilon()
	for _, v := range semE.Variaveis {
		var alternativas []string
		for _, p := range semE.ProducoesDe(v) {
			alternativas = append(alternativas, p.LadoDireito())
		}
		fmt.Printf("    %s → %s\n", v, strings.Join(alternativas, " | "))
	}

	geral, k := gramatica.ExpressaoRegular()
	fmt.Println()
	fmt.Println("Expressão regular equivalente:")
	fmt.Printf("    L = %s\n    K = %s\n", geral, k)
}

func cmdAutomato() {
	m := reconhecedor.AFD()
	fmt.Println("Autômato finito determinístico da linguagem:")
	fmt.Println()
	fmt.Print(m.Quintupla())
	fmt.Println()
	fmt.Println("Tabela de transição (δ total):")
	fmt.Println()
	fmt.Print(m.TabelaTexto())
	fmt.Println()
	fmt.Println("Significado dos estados:")
	for _, q := range m.Estados {
		if q == m.Erro {
			fmt.Printf("  %-6s %s; a partir dele nenhuma cadeia é aceita\n", q, automato.Significado(q))
			continue
		}
		fmt.Printf("  %-6s %s; espera %s\n", q, automato.Significado(q), automato.Espera(q))
	}
}

func cmdDot(arquivo string) int {
	dot := reconhecedor.AFD().DOT()
	if arquivo == "-" {
		fmt.Print(dot)
		return saidaOK
	}
	if err := os.WriteFile(arquivo, []byte(dot), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "erro ao gravar %s: %v\n", arquivo, err)
		return saidaRejeitada
	}
	fmt.Printf("Arquivo %s gerado. Para desenhar: dot -Tpdf %s -o automato.pdf\n", arquivo, arquivo)
	return saidaOK
}

func cmdBlocos(entrada string) int {
	fmt.Println("Extensão NÃO regular: L_bloco = { ABRE^n w FECHA^n | n ≥ 0, w ∈ L } sobre Σ' = Σ ∪ {ABRE, FECHA}")
	fmt.Println()
	fmt.Printf("Entrada:   %q\n", entrada)

	cadeia, err := lexico.Analisar(entrada, alfabeto.SigmaLinha())
	if err != nil {
		fmt.Println("Resultado: REJEITADA")
		fmt.Printf("Motivo:    erro léxico: %v\n", err)
		return saidaRejeitada
	}
	r := blocos.Reconhecer(cadeia)
	if len(r.Passos) > 0 {
		fmt.Println()
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "PASSO\tSÍMBOLO LIDO\tAÇÃO\tPILHA (topo à direita)")
		for i, p := range r.Passos {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", i+1, p.Lido, p.Acao, blocos.PilhaTexto(p.Pilha))
		}
		w.Flush()
		fmt.Println()
	}
	fmt.Printf("Resultado: %s\n", reconhecedor.Veredito(r.Aceita))
	fmt.Printf("Motivo:    %s\n", r.Motivo)
	fmt.Println()
	fmt.Println("Gramática livre de contexto da extensão:")
	fmt.Println(blocos.GLC)
	return codigo(r.Aceita)
}

func imprimirCabecalho(r reconhecedor.Resultado) {
	fmt.Printf("Entrada:   %q\n", r.Entrada)
	switch {
	case r.Categoria == reconhecedor.ErroLexico:
		fmt.Println("Símbolos:  (não traduzida: há palavra fora de Σ)")
	case len(r.Simbolos) == 0:
		fmt.Println("Símbolos:  ε (cadeia vazia)")
	default:
		fmt.Printf("Símbolos:  %s  (%d símbolos)\n", alfabeto.Juntar(r.Simbolos, " · "), len(r.Simbolos))
	}
}

func codigo(aceita bool) int {
	if aceita {
		return saidaOK
	}
	return saidaRejeitada
}
