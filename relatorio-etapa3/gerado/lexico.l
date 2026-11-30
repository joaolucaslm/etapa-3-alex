%{
// Especificação léxica da linguagem Alex para o golex (modernc.org/golex),
// um gerador no estilo do lex/flex. O analisador léxico gerado está em
// lexico.go; NÃO edite aquele arquivo: altere este e rode
//
//	go generate ./internal/sintatico
//
// O golex gera um AFD que trabalha com caracteres de 8 bits. Por isso o
// léxico entrega ao autômato a CLASSE de cada runa (ver fonte.go): os
// caracteres ASCII passam como são e qualquer runa fora do ASCII (á, ç, π...)
// vira o byte 0x80. O lexema guardado continua sendo o texto original.
//
// Macros usadas pelo código gerado:
//   %yyc  o caractere atual (lookahead), que fica no campo l.c;
//   %yyn  avança: anexa o caractere atual ao lexema e lê o próximo.
//
// Regras: o AFD sempre tenta o casamento mais longo; quando duas regras casam
// o mesmo texto, vale a que aparece primeiro. Por isso as palavras-chave vêm
// antes de {id}: "se" é a palavra-chave SE, mas "sensor" é um identificador.

package sintatico

func (l *Lexico) scan() int {
%}

%yyc l.c
%yyn l.c = l.proximo()

digito      [0-9]
letra       [a-zA-Z_]
id          {letra}({letra}|{digito})*

%%
	l.iniciarToken()

[ \t\r\n]+                  // espaços, tabulações e quebras de linha separam tokens
"//"[^\n]*                  // comentário até o fim da linha

inteiro                     return l.token(INTEIRO)
logico                      return l.token(LOGICO)
se                          return l.token(SE)
senao                       return l.token(SENAO)
enquanto                    return l.token(ENQUANTO)
e                           return l.token(E)
ou                          return l.token(OU)
nao                         return l.token(NAO)
verdadeiro                  return l.token(VERDADEIRO)
falso                       return l.token(FALSO)

LIGAR|DESLIGAR              return l.token(ACAO)
LUZ|TV|VENTILADOR|PORTAO    return l.token(DISPOSITIVO)
SALA|QUARTO|COZINHA|GARAGEM return l.token(LOCAL)
E                           return l.token(CONECTOR)

{id}                        return l.token(ID)
{digito}+                   return l.numero()
{digito}+{letra}({letra}|{digito})*  return l.numeroMalformado()

"=="                        return l.token(IGUAL)
"!="                        return l.token(DIFERENTE)
"<="                        return l.token(MENOR_IGUAL)
">="                        return l.token(MAIOR_IGUAL)
"<"                         return l.token(MENOR)
">"                         return l.token(MAIOR)
"="                         return l.token(ATRIB)
"+"                         return l.token(MAIS)
"-"                         return l.token(MENOS)
"*"                         return l.token(VEZES)
"/"                         return l.token(DIVIDIDO)
"("                         return l.token(ABRE_PAR)
")"                         return l.token(FECHA_PAR)
"{"                         return l.token(ABRE_CHAVE)
"}"                         return l.token(FECHA_CHAVE)
";"                         return l.token(PONTO_VIRGULA)

"&&"                        return l.operadorEstrangeiro(E)
"||"                        return l.operadorEstrangeiro(OU)
"!"                         return l.operadorEstrangeiro(NAO)

\0                          return l.fim()
.                           l.caractereInvalido()

%%
	// O AFD só chega aqui se nenhuma regra reconhecer o caractere atual.
	// Como a regra "." cobre todos os caracteres, isso não deveria acontecer;
	// mesmo assim, o caractere é consumido para o léxico nunca entrar em laço.
	l.c = l.proximo()
	l.caractereInvalido()
	goto yystate0
}
