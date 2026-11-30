package analisador

import (
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/joaolucaslm/etapa-3-alex/exemplos"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

// Esperado é um diagnóstico esperado: o código da regra e a posição.
type Esperado struct {
	Codigo diagnostico.Codigo
	Pos    string // "linha:coluna"
}

func (e Esperado) String() string { return fmt.Sprintf("%s %s", e.Codigo, e.Pos) }

// Caso é um programa de exemplo e os diagnósticos que ele deve produzir, na
// ordem do código. Um caso sem nenhum Esperado de erro deve ser aceito.
type Caso struct {
	Arquivo   string // caminho dentro de exemplos/
	Descricao string
	Esperados []Esperado
}

// Valido diz se o programa deve ser aceito (só avisos, ou nada).
func (c Caso) Valido() bool {
	for _, e := range c.Esperados {
		if e.Codigo != diagnostico.A1 {
			return false
		}
	}
	return true
}

// Casos é a bateria de programas de exemplo. Ela é definida uma única vez e
// usada pelos testes automatizados, pelo comando "analisador testar" e pelas
// tabelas do relatório.
var Casos = []Caso{
	{"validos/01_termostato.alex", "declarações, se/senao com e, comandos encadeados com E", nil},
	{"validos/02_resfriamento.alex", "enquanto, aritmética e relacionais", nil},
	{"validos/03_escopos.alex", "escopos aninhados, sombreamento, senao se, bloco solto", nil},
	{"validos/04_expressoes.alex", "precedência, associatividade, - unário, nao, == entre logicos", nil},
	{"validos/05_aviso_nao_usada.alex", "aceito com avisos A1 (variáveis nunca lidas)", []Esperado{
		{diagnostico.A1, "3:9"},
		{diagnostico.A1, "4:8"},
	}},
	{"invalidos/01_lexico.alex", "erros léxicos L2, L4, L1 (dois) e L3", []Esperado{
		{diagnostico.L2, "3:18"},
		{diagnostico.L4, "5:26"},
		{diagnostico.L1, "6:28"},
		{diagnostico.L1, "8:9"},
		{diagnostico.L3, "9:18"},
	}},
	{"invalidos/02_sintatico.alex", "seis erros sintáticos com recuperação por error", []Esperado{
		{diagnostico.SIN, "3:18"},
		{diagnostico.SIN, "5:7"},
		{diagnostico.SIN, "7:21"},
		{diagnostico.SIN, "8:22"},
		{diagnostico.SIN, "10:15"},
		{diagnostico.SIN, "11:29"},
	}},
	{"invalidos/03_sintatico_fim.alex", "blocos sem '}': análise interrompida, sem árvore", []Esperado{
		{diagnostico.SIN, "8:1"},
	}},
	{"invalidos/04_semantico_nao_declarada.alex", "S1: uso, atribuição, autoinicialização e fora do escopo", []Esperado{
		{diagnostico.S1, "3:19"},
		{diagnostico.S1, "6:1"},
		{diagnostico.A1, "7:9"},
		{diagnostico.S1, "7:17"},
		{diagnostico.A1, "9:13"},
		{diagnostico.S1, "11:15"},
	}},
	{"invalidos/05_semantico_redeclaracao.alex", "S2: redeclaração no global e no bloco; sombreamento permitido", []Esperado{
		{diagnostico.S2, "3:8"},
		{diagnostico.S2, "7:13"},
	}},
	{"invalidos/06_semantico_tipos.alex", "S3: inicialização, atribuição, +, e, ==, nao", []Esperado{
		{diagnostico.S3, "2:23"},
		{diagnostico.S3, "3:17"},
		{diagnostico.S3, "4:15"},
		{diagnostico.S3, "5:28"},
		{diagnostico.S3, "6:28"},
		{diagnostico.S3, "7:28"},
		{diagnostico.S3, "8:17"},
	}},
	{"invalidos/07_semantico_condicao.alex", "S4: condições inteiras em se, enquanto e senao se", []Esperado{
		{diagnostico.S4, "4:5"},
		{diagnostico.S4, "7:11"},
		{diagnostico.S4, "12:13"},
	}},
}

// ExecucaoCaso é o resultado de analisar um caso.
type ExecucaoCaso struct {
	Numero    int
	Caso      Caso
	Resultado Resultado
	Obtidos   []Esperado
	Confere   bool
}

// LerExemplo devolve o conteúdo de um programa de exemplo.
func LerExemplo(arquivo string) (string, error) {
	dados, err := fs.ReadFile(exemplos.Arquivos, arquivo)
	return string(dados), err
}

// ArquivosDeExemplo lista todos os programas em exemplos/.
func ArquivosDeExemplo() []string {
	var r []string
	_ = fs.WalkDir(exemplos.Arquivos, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".alex") {
			r = append(r, p)
		}
		return nil
	})
	slices.Sort(r)
	return r
}

// ExecutarCasos analisa todos os casos da bateria.
func ExecutarCasos() []ExecucaoCaso {
	var r []ExecucaoCaso
	for i, c := range Casos {
		fonte, err := LerExemplo(c.Arquivo)
		if err != nil {
			panic(err) // os casos apontam para arquivos embutidos
		}
		res := Analisar("exemplos/"+c.Arquivo, fonte)
		var obtidos []Esperado
		for _, d := range res.Diagnosticos {
			obtidos = append(obtidos, Esperado{d.Codigo, d.Pos.String()})
		}
		r = append(r, ExecucaoCaso{
			Numero: i + 1, Caso: c, Resultado: res, Obtidos: obtidos,
			Confere: slices.Equal(obtidos, c.Esperados) && res.Aceito() == c.Valido(),
		})
	}
	return r
}

// ListaEsperados descreve uma lista de diagnósticos em uma linha.
func ListaEsperados(es []Esperado) string {
	if len(es) == 0 {
		return "nenhum"
	}
	partes := make([]string, len(es))
	for i, e := range es {
		partes[i] = e.String()
	}
	return strings.Join(partes, ", ")
}

// EscreverCasos imprime a tabela da bateria e devolve true se todos os casos
// conferem com o esperado.
func EscreverCasos(w io.Writer) bool {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tARQUIVO\tRESULTADO\tDIAGNÓSTICOS (código linha:coluna)\tCONFERE")
	ok, total := 0, 0
	for _, e := range ExecutarCasos() {
		total++
		veredito := "ACEITO"
		if !e.Resultado.Aceito() {
			veredito = "REJEITADO"
		}
		marca := "ok"
		if e.Confere {
			ok++
		} else {
			marca = "DIVERGE (esperado: " + ListaEsperados(e.Caso.Esperados) + ")"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", e.Numero, e.Caso.Arquivo, veredito, ListaEsperados(e.Obtidos), marca)
	}
	tw.Flush()
	fmt.Fprintf(w, "\n%d de %d programas conferem com o esperado.\n", ok, total)
	return ok == total
}
