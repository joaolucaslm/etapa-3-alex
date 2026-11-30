package sintatico

import (
	"fmt"
	"strings"
)

// Categoria agrupa os tokens para tabelas e mensagens.
type Categoria string

const (
	PalavraChave  Categoria = "palavra-chave"
	ComandoEtapa2 Categoria = "comando (etapa 2)"
	Identificador Categoria = "identificador"
	Literal       Categoria = "literal"
	Operador      Categoria = "operador"
	Delimitador   Categoria = "delimitador"
	Especial      Categoria = "especial"
)

// InfoToken descreve um token para o relatório, para a CLI e para as
// mensagens de erro sintático.
type InfoToken struct {
	Codigo    int
	Nome      string    // nome declarado em sintatico.y (%token)
	Categoria Categoria //
	Padrao    string    // padrão em lexico.l
	Simbolo   string    // como o terminal aparece na GLC
	Descricao string    // como o terminal aparece em "esperava ..."
}

// Fixo diz se o token tem um único lexema possível (palavra-chave, operador
// ou delimitador). Tokens como ID e NUM representam muitos lexemas.
func (i InfoToken) Fixo() bool {
	return i.Categoria == PalavraChave || i.Categoria == Operador || i.Categoria == Delimitador ||
		i.Codigo == CONECTOR
}

// InfoTokens lista todos os tokens na ordem das tabelas do relatório.
var InfoTokens = []InfoToken{
	{INTEIRO, "INTEIRO", PalavraChave, `inteiro`, "inteiro", "'inteiro'"},
	{LOGICO, "LOGICO", PalavraChave, `logico`, "logico", "'logico'"},
	{SE, "SE", PalavraChave, `se`, "se", "'se'"},
	{SENAO, "SENAO", PalavraChave, `senao`, "senao", "'senao'"},
	{ENQUANTO, "ENQUANTO", PalavraChave, `enquanto`, "enquanto", "'enquanto'"},
	{E, "E", PalavraChave, `e`, "e", "'e'"},
	{OU, "OU", PalavraChave, `ou`, "ou", "'ou'"},
	{NAO, "NAO", PalavraChave, `nao`, "nao", "'nao'"},
	{VERDADEIRO, "VERDADEIRO", PalavraChave, `verdadeiro`, "verdadeiro", "'verdadeiro'"},
	{FALSO, "FALSO", PalavraChave, `falso`, "falso", "'falso'"},
	{ACAO, "ACAO", ComandoEtapa2, `LIGAR|DESLIGAR`, "ACAO", "uma ação (LIGAR ou DESLIGAR)"},
	{DISPOSITIVO, "DISPOSITIVO", ComandoEtapa2, `LUZ|TV|VENTILADOR|PORTAO`, "DISPOSITIVO",
		"um dispositivo (LUZ, TV, VENTILADOR ou PORTAO)"},
	{LOCAL, "LOCAL", ComandoEtapa2, `SALA|QUARTO|COZINHA|GARAGEM`, "LOCAL",
		"um local (SALA, QUARTO, COZINHA ou GARAGEM)"},
	{CONECTOR, "CONECTOR", ComandoEtapa2, `E`, "E", "o conector 'E'"},
	{ID, "ID", Identificador, `[a-zA-Z_][a-zA-Z0-9_]*`, "ID", "um identificador"},
	{NUM, "NUM", Literal, `[0-9]+`, "NUM", "um número"},
	{MAIS, "MAIS", Operador, `+`, "+", "'+'"},
	{MENOS, "MENOS", Operador, `-`, "-", "'-'"},
	{VEZES, "VEZES", Operador, `*`, "*", "'*'"},
	{DIVIDIDO, "DIVIDIDO", Operador, `/`, "/", "'/'"},
	{IGUAL, "IGUAL", Operador, `==`, "==", "'=='"},
	{DIFERENTE, "DIFERENTE", Operador, `!=`, "!=", "'!='"},
	{MENOR, "MENOR", Operador, `<`, "<", "'<'"},
	{MENOR_IGUAL, "MENOR_IGUAL", Operador, `<=`, "<=", "'<='"},
	{MAIOR, "MAIOR", Operador, `>`, ">", "'>'"},
	{MAIOR_IGUAL, "MAIOR_IGUAL", Operador, `>=`, ">=", "'>='"},
	{ATRIB, "ATRIB", Operador, `=`, "=", "'='"},
	{ABRE_PAR, "ABRE_PAR", Delimitador, `(`, "(", "'('"},
	{FECHA_PAR, "FECHA_PAR", Delimitador, `)`, ")", "')'"},
	{ABRE_CHAVE, "ABRE_CHAVE", Delimitador, `{`, "{", "'{'"},
	{FECHA_CHAVE, "FECHA_CHAVE", Delimitador, `}`, "}", "'}'"},
	{PONTO_VIRGULA, "PONTO_VIRGULA", Delimitador, `;`, ";", "';'"},
	{FIM, "FIM", Especial, `\0`, "FIM", "o fim do arquivo"},
}

var (
	porCodigo = map[int]InfoToken{}
	porNome   = map[string]InfoToken{}
)

func init() {
	for _, i := range InfoTokens {
		porCodigo[i.Codigo] = i
		porNome[i.Nome] = i
	}
}

// Info devolve a descrição do token com o código dado.
func Info(codigo int) (InfoToken, bool) {
	i, ok := porCodigo[codigo]
	return i, ok
}

// InfoPorNome devolve a descrição do token com o nome dado (como em sintatico.y).
func InfoPorNome(nome string) (InfoToken, bool) {
	i, ok := porNome[nome]
	return i, ok
}

// NomeDoToken devolve o nome declarado em sintatico.y.
func NomeDoToken(codigo int) string {
	if i, ok := porCodigo[codigo]; ok {
		return i.Nome
	}
	if codigo == 0 {
		return "$end"
	}
	return fmt.Sprintf("token-%d", codigo)
}

// operadores e delimitadores depois dos quais uma expressão é obrigatória;
// usados para explicar erros como "x = ;" ou "a + * b".
func esperaExpressaoDepois(codigo int) bool {
	switch codigo {
	case MAIS, MENOS, VEZES, DIVIDIDO, IGUAL, DIFERENTE, MENOR, MENOR_IGUAL, MAIOR, MAIOR_IGUAL,
		ATRIB, ABRE_PAR, E, OU, NAO:
		return true
	}
	return false
}

// descricaoLista junta descrições no estilo "A, B ou C".
func descricaoLista(itens []string) string {
	switch len(itens) {
	case 0:
		return ""
	case 1:
		return itens[0]
	}
	return strings.Join(itens[:len(itens)-1], ", ") + " ou " + itens[len(itens)-1]
}
