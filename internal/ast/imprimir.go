package ast

import (
	"fmt"
	"strings"
)

// Filho é um filho de um nó, com um rótulo opcional que diz o seu papel
// (condição, então, senão, valor...).
type Filho struct {
	Papel string
	No    No
}

// Filhos devolve os filhos de n na ordem em que aparecem no código.
func Filhos(n No) []Filho {
	var f []Filho
	cmds := func(cs []Cmd) {
		for _, c := range cs {
			f = append(f, Filho{No: c})
		}
	}
	switch n := n.(type) {
	case *Programa:
		cmds(n.Cmds)
	case *Bloco:
		cmds(n.Cmds)
	case *Declaracao:
		if n.Valor != nil {
			f = append(f, Filho{"valor", n.Valor})
		}
	case *Atribuicao:
		f = append(f, Filho{"valor", n.Valor})
	case *Acionamento:
		for _, c := range n.Comandos {
			f = append(f, Filho{No: c})
		}
	case *Se:
		f = append(f, Filho{"condição", n.Cond}, Filho{"então", n.Entao})
		if n.Senao != nil {
			f = append(f, Filho{"senão", n.Senao})
		}
	case *Enquanto:
		f = append(f, Filho{"condição", n.Cond}, Filho{"corpo", n.Corpo})
	case *Binaria:
		f = append(f, Filho{No: n.Esq}, Filho{No: n.Dir})
	case *Unaria:
		f = append(f, Filho{No: n.Operando})
	}
	return f
}

// Rotulo descreve o nó em uma linha, sem a posição.
func Rotulo(n No) string {
	switch n := n.(type) {
	case *Programa:
		return "Programa"
	case *Bloco:
		return "Bloco"
	case *Declaracao:
		return fmt.Sprintf("Declaração %s %s", n.Tipo, n.Nome)
	case *Atribuicao:
		return "Atribuição " + n.Nome
	case *Acionamento:
		return "Acionamento"
	case *Comando:
		return fmt.Sprintf("Comando %s %s %s", n.Acao, n.Dispositivo, n.Local)
	case *Se:
		return "Se"
	case *Enquanto:
		return "Enquanto"
	case *ErroSintatico:
		return "<erro sintático: trecho descartado>"
	case *Binaria:
		return anotado(fmt.Sprintf("Operação '%s'", n.Op), n)
	case *Unaria:
		return anotado(fmt.Sprintf("Operação '%s' (unária)", n.Op), n)
	case *Variavel:
		return anotado("Variável "+n.Nome, n)
	case *LiteralInteiro:
		return anotado("Inteiro "+n.Texto, n)
	case *LiteralLogico:
		return anotado("Lógico "+literalLogico(n.Valor), n)
	}
	return fmt.Sprintf("%T", n)
}

func anotado(s string, e Expr) string {
	if t := e.TipoCalculado(); t != Indefinido {
		return s + " : " + t.String()
	}
	return s
}

// PosicaoDe devolve a posição mais útil para mostrar ao lado do nó: a do
// operador nas operações e a do nome nas declarações.
func PosicaoDe(n No) Posicao {
	switch n := n.(type) {
	case *Binaria:
		return n.OpPos
	case *Declaracao:
		return n.NomePos
	}
	return n.Inicio()
}

// Texto desenha a árvore com caracteres de caixa, um nó por linha, com a
// posição (linha:coluna) de cada nó.
func Texto(raiz No) string {
	var b strings.Builder
	b.WriteString(Rotulo(raiz) + "\n")
	textoFilhos(&b, raiz, "")
	return b.String()
}

func textoFilhos(b *strings.Builder, n No, prefixo string) {
	filhos := Filhos(n)
	for i, f := range filhos {
		ramo, continuacao := "├── ", "│   "
		if i == len(filhos)-1 {
			ramo, continuacao = "└── ", "    "
		}
		papel := ""
		if f.Papel != "" {
			papel = f.Papel + ": "
		}
		fmt.Fprintf(b, "%s%s%s%s  (%s)\n", prefixo, ramo, papel, Rotulo(f.No), PosicaoDe(f.No))
		textoFilhos(b, f.No, prefixo+continuacao)
	}
}

// SExpr escreve uma expressão em notação prefixa com parênteses, por exemplo
// (ou (e a b) c). É usada nos testes de precedência e associatividade.
func SExpr(e Expr) string {
	switch e := e.(type) {
	case *Binaria:
		return fmt.Sprintf("(%s %s %s)", e.Op, SExpr(e.Esq), SExpr(e.Dir))
	case *Unaria:
		return fmt.Sprintf("(%s %s)", e.Op, SExpr(e.Operando))
	case *Variavel:
		return e.Nome
	case *LiteralInteiro:
		return e.Texto
	case *LiteralLogico:
		return literalLogico(e.Valor)
	}
	return "?"
}

// DOT exporta a árvore no formato do Graphviz.
func DOT(raiz No) string {
	var b strings.Builder
	b.WriteString("digraph AST {\n")
	b.WriteString("  node [shape=box, style=\"rounded\", fontname=\"Helvetica\", fontsize=11];\n")
	b.WriteString("  edge [fontname=\"Helvetica\", fontsize=9];\n")
	id := 0
	var visitar func(n No) int
	visitar = func(n No) int {
		meu := id
		id++
		rotulo := Rotulo(n)
		if _, ok := n.(*Programa); !ok {
			rotulo += "\\n" + PosicaoDe(n).String()
		}
		fmt.Fprintf(&b, "  n%d [label=\"%s\"];\n", meu, strings.ReplaceAll(rotulo, `"`, `\"`))
		for _, f := range Filhos(n) {
			filho := visitar(f.No)
			if f.Papel != "" {
				fmt.Fprintf(&b, "  n%d -> n%d [label=\"%s\"];\n", meu, filho, f.Papel)
			} else {
				fmt.Fprintf(&b, "  n%d -> n%d;\n", meu, filho)
			}
		}
		return meu
	}
	visitar(raiz)
	b.WriteString("}\n")
	return b.String()
}

// literalLogico escreve um valor lógico como na linguagem.
func literalLogico(v bool) string {
	if v {
		return "verdadeiro"
	}
	return "falso"
}
