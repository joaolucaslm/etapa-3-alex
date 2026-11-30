package sintatico

import (
	"fmt"
	"strconv"
	"unicode"

	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

// Classes de caracteres entregues ao AFD gerado pelo golex, que só trabalha
// com 8 bits (ver lexico.l). Todo caractere ASCII é a sua própria classe; o
// fim do arquivo é o byte 0.
const (
	classeNaoASCII byte = 0x80 // qualquer runa fora do ASCII (á, ç, π, emoji...)
	classeNUL      byte = 0x81 // um caractere NUL de verdade dentro do arquivo
)

// Posicao é a posição de um caractere no código-fonte.
type Posicao = diagnostico.Posicao

// Token é um token reconhecido pelo léxico.
type Token struct {
	Codigo int     // código do token, gerado pelo goyacc (INTEIRO, ID, MAIS...)
	Lexema string  // texto original
	Pos    Posicao // posição do primeiro caractere
	Valor  int64   // valor numérico, só para NUM
}

// Nome devolve o nome do token, como declarado em sintatico.y.
func (t Token) Nome() string { return NomeDoToken(t.Codigo) }

// Fim devolve a posição logo depois do último caractere do token.
func (t Token) Fim() Posicao {
	return Posicao{Linha: t.Pos.Linha, Coluna: t.Pos.Coluna + len([]rune(t.Lexema))}
}

// Lexico é o analisador léxico. O método scan é gerado pelo golex a partir de
// lexico.l; este arquivo implementa o que o código gerado usa: leitura de
// runas, controle de linha e coluna, registro dos tokens e dos erros.
//
// Lexico também implementa a interface que o parser do goyacc espera (Lex e
// Error), então o mesmo objeto liga as duas ferramentas.
type Lexico struct {
	fonte []rune
	i     int     // índice da runa atual (o lookahead do AFD)
	c     byte    // classe da runa atual; 0 no fim do arquivo
	pos   Posicao // posição da runa atual

	inicio Posicao // posição do primeiro caractere do token em reconhecimento
	buf    []rune  // lexema do token em reconhecimento

	tokens       []Token
	anterior     Token // penúltimo token entregue ao parser
	ultimo       Token // último token entregue ao parser (o lookahead)
	chaves       int   // '{' abertas e ainda não fechadas, para mensagens
	fimEntregue  bool
	diagnosticos diagnostico.Lista

	raiz    *ast.Programa // preenchida pela ação da produção inicial
	posErro Posicao       // posição do último erro sintático relatado
}

// NovoLexico prepara o léxico para ler fonte. Uma marca BOM no início do
// arquivo (comum em editores do Windows) é ignorada.
func NovoLexico(fonte string) *Lexico {
	l := &Lexico{fonte: []rune(fonte), pos: Posicao{Linha: 1, Coluna: 1}}
	if len(l.fonte) > 0 && l.fonte[0] == 0xFEFF {
		l.fonte = l.fonte[1:]
	}
	l.c = l.classe()
	return l
}

// classe devolve a classe da runa atual.
func (l *Lexico) classe() byte {
	if l.i >= len(l.fonte) {
		return 0
	}
	switch r := l.fonte[l.i]; {
	case r == 0:
		return classeNUL
	case r < 0x80:
		return byte(r)
	}
	return classeNaoASCII
}

// proximo implementa a macro %yyn: consome a runa atual (anexando-a ao
// lexema), atualiza linha e coluna e devolve a classe da runa seguinte.
func (l *Lexico) proximo() byte {
	if l.i >= len(l.fonte) {
		return 0
	}
	r := l.fonte[l.i]
	l.buf = append(l.buf, r)
	l.i++
	if r == '\n' {
		l.pos.Linha++
		l.pos.Coluna = 1
	} else {
		l.pos.Coluna++
	}
	return l.classe()
}

// iniciarToken é a ação do estado inicial: roda antes de cada token.
func (l *Lexico) iniciarToken() {
	l.inicio = l.pos
	l.buf = l.buf[:0]
}

// token registra o token reconhecido e devolve o seu código ao parser.
func (l *Lexico) token(codigo int) int {
	t := Token{Codigo: codigo, Lexema: string(l.buf), Pos: l.inicio}
	switch codigo {
	case ABRE_CHAVE:
		l.chaves++
	case FECHA_CHAVE:
		l.chaves--
	}
	l.registrar(t)
	return codigo
}

func (l *Lexico) registrar(t Token) {
	l.tokens = append(l.tokens, t)
	l.anterior, l.ultimo = l.ultimo, t
}

// numero reconhece um literal inteiro e calcula o seu valor.
func (l *Lexico) numero() int {
	codigo := l.token(NUM)
	t := &l.tokens[len(l.tokens)-1]
	v, err := strconv.ParseInt(t.Lexema, 10, 64)
	if err != nil {
		l.erro(diagnostico.L3, fmt.Sprintf("o número %s não cabe em um inteiro de 64 bits (máximo 9223372036854775807)", t.Lexema))
	}
	t.Valor = v
	l.ultimo = *t
	return codigo
}

// numeroMalformado trata textos como 30graus: relata o erro e devolve um NUM
// com o valor dos dígitos iniciais, para que a análise sintática continue.
func (l *Lexico) numeroMalformado() int {
	lexema := string(l.buf)
	digitos := 0
	for digitos < len(lexema) && lexema[digitos] >= '0' && lexema[digitos] <= '9' {
		digitos++
	}
	l.erro(diagnostico.L2, fmt.Sprintf("número malformado '%s': depois dos dígitos vem uma letra "+
		"(um identificador não pode começar com dígito)", lexema))
	codigo := l.token(NUM)
	t := &l.tokens[len(l.tokens)-1]
	t.Valor, _ = strconv.ParseInt(lexema[:digitos], 10, 64)
	l.ultimo = *t
	return codigo
}

// operadorEstrangeiro trata &&, || e !: relata o erro, sugere o operador da
// linguagem e devolve o token equivalente (recuperação no nível léxico).
func (l *Lexico) operadorEstrangeiro(equivalente int) int {
	sugestao := map[int]string{E: "e", OU: "ou", NAO: "nao"}[equivalente]
	l.erro(diagnostico.L4, fmt.Sprintf("'%s' não é um operador de Alex; use '%s'", string(l.buf), sugestao))
	return l.token(equivalente)
}

// dicas para caracteres inválidos comuns.
var dicas = map[rune]string{
	'&':  "o E lógico é escrito por extenso: e",
	'|':  "o OU lógico é escrito por extenso: ou",
	'"':  "a linguagem não tem textos entre aspas",
	'\'': "a linguagem não tem textos entre aspas",
	'%':  "a linguagem não tem o operador de resto",
	',':  "declare uma variável por vez: inteiro a; inteiro b;",
}

// caractereInvalido relata um caractere que não inicia nenhum token. O
// caractere é descartado e a análise continua no seguinte.
func (l *Lexico) caractereInvalido() {
	r := l.buf[len(l.buf)-1]
	var msg string
	switch {
	case r == 0:
		msg = "caractere NUL (código 0) no meio do arquivo"
	case unicode.IsLetter(r):
		msg = fmt.Sprintf("caractere inválido '%c': identificadores usam apenas letras sem acento (a-z, A-Z), dígitos e _", r)
	case unicode.IsPrint(r):
		msg = fmt.Sprintf("caractere inválido '%c'", r)
		if d, ok := dicas[r]; ok {
			msg += " (" + d + ")"
		}
	default:
		msg = fmt.Sprintf("caractere inválido %U", r)
	}
	l.erro(diagnostico.L1, msg)
}

// fim entrega o token FIM uma vez e, depois dele, o fim da entrada (0) que o
// goyacc espera. FIM é um terminal explícito da gramática (ver sintatico.y).
func (l *Lexico) fim() int {
	if l.fimEntregue {
		return 0
	}
	l.fimEntregue = true
	l.registrar(Token{Codigo: FIM, Pos: l.inicio})
	return FIM
}

// erro registra um erro léxico na posição do token atual.
func (l *Lexico) erro(codigo diagnostico.Codigo, msg string) {
	l.diagnosticos = append(l.diagnosticos, diagnostico.Diagnostico{
		Pos: l.inicio, Fase: diagnostico.Lexica, Severidade: diagnostico.Erro, Codigo: codigo, Mensagem: msg,
	})
}

// Lex é chamado pelo parser gerado pelo goyacc a cada token.
func (l *Lexico) Lex(lval *yySymType) int {
	codigo := l.scan()
	lval.tok = l.ultimo
	return codigo
}

// Tokens executa somente a análise léxica e devolve os tokens (terminando em
// FIM) e os erros léxicos.
func Tokens(fonte string) ([]Token, diagnostico.Lista) {
	l := NovoLexico(fonte)
	for l.scan() != 0 {
	}
	return l.tokens, l.diagnosticos
}
