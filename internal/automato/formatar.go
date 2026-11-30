package automato

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"analise-lexica/internal/alfabeto"
)

// Quintupla devolve a definição formal M = (Q, Σ, δ, q0, F) em texto.
func (m *AFD) Quintupla() string {
	var b strings.Builder
	fmt.Fprintln(&b, "M = (Q, Σ, δ, q0, F), onde:")
	fmt.Fprintf(&b, "  Q  = {%s}\n", juntarEstados(m.Estados))
	fmt.Fprintf(&b, "  Σ  = {%s}\n", alfabeto.Juntar(m.Alfabeto, ", "))
	fmt.Fprintln(&b, "  δ  : Q × Σ → Q, dada pela tabela de transição")
	fmt.Fprintf(&b, "  q0 = %s (estado inicial)\n", m.Inicial)
	fmt.Fprintf(&b, "  F  = {%s}\n", juntarEstados(m.EstadosFinais()))
	fmt.Fprintf(&b, "  Estado de erro: %s (toda transição não listada leva a ele)\n", m.Erro)
	return b.String()
}

// EstadosFinais devolve F na ordem em que os estados aparecem em Q.
func (m *AFD) EstadosFinais() []Estado {
	var f []Estado
	for _, q := range m.Estados {
		if m.Finais[q] {
			f = append(f, q)
		}
	}
	return f
}

// RotuloEstado marca o estado inicial com "→" e os finais com "*".
func (m *AFD) RotuloEstado(q Estado) string {
	r := string(q)
	if m.Finais[q] {
		r = "*" + r
	}
	if q == m.Inicial {
		r = "→" + r
	}
	return r
}

// TabelaTexto devolve a tabela de transição completa (δ total) em texto.
func (m *AFD) TabelaTexto() string {
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)

	fmt.Fprint(w, "δ")
	for _, a := range m.Alfabeto {
		fmt.Fprintf(w, "\t%s", a)
	}
	fmt.Fprintln(w)

	for _, q := range m.Estados {
		fmt.Fprint(w, m.RotuloEstado(q))
		for _, a := range m.Alfabeto {
			fmt.Fprintf(w, "\t%s", m.Transicao(q, a))
		}
		fmt.Fprintln(w)
	}
	w.Flush()
	fmt.Fprintln(&b, "\nLegenda: → estado inicial, * estado final.")
	return b.String()
}

// DOT exporta o diagrama de estados no formato Graphviz DOT.
//
// Para o desenho ficar legível:
//   - símbolos com a mesma origem e o mesmo destino viram uma única seta;
//   - as transições para o estado de erro são tracejadas e resumidas como
//     "demais símbolos", e o estado de erro fica abaixo da fila de estados;
//   - setas "para trás" (como E: q3 → q0) não alteram a ordem da fila.
func (m *AFD) DOT() string {
	posicao := map[Estado]int{}
	var uteis []Estado
	for i, q := range m.Estados {
		posicao[q] = i
		if q != m.Erro {
			uteis = append(uteis, q)
		}
	}

	var b strings.Builder
	fmt.Fprintln(&b, "digraph AFD {")
	fmt.Fprintln(&b, "  rankdir=LR;")
	fmt.Fprintln(&b, `  node [shape=circle, fontname="Helvetica"];`)
	fmt.Fprintln(&b, `  edge [fontname="Helvetica", fontsize=11];`)
	fmt.Fprintln(&b, "  inicio [shape=point, width=0.15];")

	for _, q := range m.Estados {
		forma := "circle"
		if m.Finais[q] {
			forma = "doublecircle"
		}
		estilo := ""
		if q == m.Erro {
			estilo = `, style=dashed, color=gray40, fontcolor=gray40`
		}
		fmt.Fprintf(&b, "  %s [shape=%s%s];\n", q, forma, estilo)
	}
	fmt.Fprintf(&b, "  inicio -> %s;\n", m.Inicial)

	for _, q := range m.Estados {
		if q == m.Erro {
			fmt.Fprintf(&b, "  %s:s -> %s:s [label=\"Σ (todos)\", style=dashed, color=gray40, fontcolor=gray40];\n", q, q)
			continue
		}
		// agrupa os símbolos por destino, mantendo a ordem do alfabeto
		var destinos []Estado
		porDestino := map[Estado][]alfabeto.Simbolo{}
		for _, a := range m.Alfabeto {
			p := m.Transicao(q, a)
			if _, existe := porDestino[p]; !existe {
				destinos = append(destinos, p)
			}
			porDestino[p] = append(porDestino[p], a)
		}
		for _, p := range destinos {
			switch {
			case p == m.Erro:
				fmt.Fprintf(&b, "  %s -> %s [label=\"demais símbolos\", constraint=false, style=dashed, color=gray40, fontcolor=gray40];\n", q, p)
			case posicao[p] <= posicao[q]:
				fmt.Fprintf(&b, "  %s -> %s [label=\"%s\", constraint=false];\n", q, p, alfabeto.Juntar(porDestino[p], `\n`))
			default:
				fmt.Fprintf(&b, "  %s -> %s [label=\"%s\"];\n", q, p, alfabeto.Juntar(porDestino[p], `\n`))
			}
		}
	}
	if len(uteis) > 0 {
		// estado de erro na mesma coluna do estado do meio, ou seja, abaixo da fila
		fmt.Fprintf(&b, "  { rank=same; %s; %s; }\n", uteis[len(uteis)/2], m.Erro)
	}
	fmt.Fprintln(&b, "}")
	return b.String()
}

func juntarEstados(estados []Estado) string {
	partes := make([]string, len(estados))
	for i, q := range estados {
		partes[i] = string(q)
	}
	return strings.Join(partes, ", ")
}
