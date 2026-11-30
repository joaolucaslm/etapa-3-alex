// Comando analisador: analisador léxico, sintático e semântico da linguagem
// Alex (etapa 3).
//
// Uso:
//
//	analisador programa.alex    analisa o arquivo ("-" lê da entrada padrão)
//	analisador testar            roda os programas de exemplo e compara com o esperado
//	analisador gramatica         imprime a gramática livre de contexto
//	analisador tokens            imprime a tabela de tokens da linguagem
package main

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"analise-lexica/internal/analisador"
	"analise-lexica/internal/sintatico"
)

// Códigos de saída (mesmo padrão do reconhecedor da etapa 2).
const (
	saidaOK        = 0 // programa aceito (avisos são permitidos) / comando executado
	saidaRejeitada = 1 // programa com erros / algum exemplo divergiu do esperado
	saidaUso       = 2 // uso incorreto da CLI ou arquivo que não pode ser lido
)

const ajuda = `Analisador léxico, sintático e semântico da linguagem Alex.

Uso: analisador <ARQUIVO | comando>

  analisador ARQUIVO     analisa o programa e imprime os tokens, a árvore
                         sintática, a tabela de símbolos e os erros e avisos
                         ("-" lê o programa da entrada padrão)
  analisador testar      analisa todos os programas de exemplo (exemplos/) e
                         compara os erros obtidos com os esperados
  analisador gramatica   imprime a gramática livre de contexto G = (V, Σ, P, S)
  analisador tokens      imprime os tokens da linguagem e os seus padrões
  analisador ajuda       mostra esta mensagem

Exemplo:
  analisador exemplos/validos/01_termostato.alex

Códigos de saída: 0 = programa aceito/ok, 1 = programa com erros/teste divergente,
2 = uso incorreto ou arquivo ilegível.
`

func main() {
	prepararConsole()
	os.Exit(executar(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func executar(args []string, entrada io.Reader, saida, erros io.Writer) int {
	if len(args) != 1 {
		fmt.Fprint(erros, ajuda)
		return saidaUso
	}
	switch args[0] {
	case "testar":
		fmt.Fprintln(saida, "Programas de exemplo (mesmos casos usados em go test e no relatório)")
		fmt.Fprintln(saida)
		if analisador.EscreverCasos(saida) {
			return saidaOK
		}
		return saidaRejeitada
	case "gramatica":
		fmt.Fprint(saida, sintatico.Gramatica().Formal())
		return saidaOK
	case "tokens":
		escreverTokens(saida)
		return saidaOK
	case "ajuda", "-h", "--help", "help":
		fmt.Fprint(saida, ajuda)
		return saidaOK
	}
	return analisarArquivo(args[0], entrada, saida, erros)
}

func analisarArquivo(caminho string, entrada io.Reader, saida, erros io.Writer) int {
	var (
		dados []byte
		err   error
	)
	if caminho == "-" {
		caminho = "(entrada padrão)"
		dados, err = io.ReadAll(entrada)
	} else {
		dados, err = os.ReadFile(caminho)
	}
	if err != nil {
		fmt.Fprintf(erros, "erro: não foi possível ler %s: %v\n", caminho, err)
		return saidaUso
	}
	r := analisador.Analisar(caminho, string(dados))
	analisador.Escrever(saida, r)
	if r.Aceito() {
		return saidaOK
	}
	return saidaRejeitada
}

func escreverTokens(w io.Writer) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TOKEN\tCATEGORIA\tPADRÃO (lexico.l)")
	for _, i := range sintatico.InfoTokens {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", i.Nome, i.Categoria, i.Padrao)
	}
	tw.Flush()
}
