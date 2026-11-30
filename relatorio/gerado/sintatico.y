%{
// Especificação sintática da linguagem Alex para o goyacc
// (golang.org/x/tools/cmd/goyacc), um gerador de parsers LALR(1) no estilo do
// yacc/bison. O parser gerado está em sintatico.go e a descrição dos estados
// do autômato LALR em sintatico.output; NÃO edite esses arquivos: altere este
// e rode
//
//	go generate ./internal/sintatico
//
// As ações entre chaves constroem a árvore sintática abstrata (pacote ast).
// As regras que só fixam precedência (expr_e, expr_soma...) não têm ação: o
// goyacc copia o valor de $1 para $$, então o nó do filho sobe sem criar um nó
// intermediário.
//
// Precedência, da mais fraca para a mais forte:
//   ou  <  e  <  nao  <  relacionais (== != < <= > >=)  <  + -  <  * /  <  - unário
// "ou", "e", "+ -" e "* /" associam à esquerda; os relacionais não associam
// (a < b < c é erro sintático). A gramática é estratificada, sem %left/%right:
// cada nível de precedência é um não terminal, e o goyacc não relata conflitos.
//
// Recuperação de erros: as produções com o token especial error descartam
// tokens até um ';' ou um '}' e permitem relatar vários erros sintáticos em
// uma única execução.

package sintatico

import "github.com/joaolucaslm/etapa-3-alex/internal/ast"
%}

%union {
	tok   Token
	cmd   ast.Cmd
	cmds  []ast.Cmd
	expr  ast.Expr
	bloco *ast.Bloco
	acion *ast.Acionamento
	coman *ast.Comando
}

/* Palavras-chave */
%token <tok> INTEIRO LOGICO SE SENAO ENQUANTO E OU NAO VERDADEIRO FALSO
/* Comandos de automação (a linguagem da etapa 2) */
%token <tok> ACAO DISPOSITIVO LOCAL CONECTOR
/* Identificadores e literais */
%token <tok> ID NUM
/* Operadores */
%token <tok> MAIS MENOS VEZES DIVIDIDO
%token <tok> IGUAL DIFERENTE MENOR MENOR_IGUAL MAIOR MAIOR_IGUAL ATRIB
/* Delimitadores e fim do arquivo */
%token <tok> ABRE_PAR FECHA_PAR ABRE_CHAVE FECHA_CHAVE PONTO_VIRGULA FIM

%type <cmds>  lista_cmd
%type <cmd>   cmd declaracao atribuicao condicional senao_opt repeticao
%type <acion> acionamento
%type <coman> comando
%type <bloco> bloco
%type <tok>   tipo op_rel
%type <expr>  expr expr_e expr_nao expr_rel expr_soma expr_mult expr_unaria primario

%start programa

%%

programa
	: lista_cmd FIM
		{ yylex.(*Lexico).raiz = &ast.Programa{Cmds: $1} }
	| lista_cmd error FIM
		{ l := yylex.(*Lexico); l.raiz = &ast.Programa{Cmds: append($1, l.noErro())} }
	;

lista_cmd
	: /* vazio */
		{ $$ = nil }
	| lista_cmd cmd
		{ $$ = append($1, $2) }
	;

cmd
	: declaracao PONTO_VIRGULA
	| atribuicao PONTO_VIRGULA
	| acionamento PONTO_VIRGULA
		{ $$ = $1 }
	| condicional
	| repeticao
	| bloco
		{ $$ = $1 }
	| error PONTO_VIRGULA
		{ $$ = yylex.(*Lexico).noErro() }
	;

declaracao
	: tipo ID
		{ $$ = declaracao($1, $2, nil) }
	| tipo ID ATRIB expr
		{ $$ = declaracao($1, $2, $4) }
	;

tipo
	: INTEIRO
	| LOGICO
	;

atribuicao
	: ID ATRIB expr
		{ $$ = &ast.Atribuicao{Nome: $1.Lexema, NomePos: $1.Pos, Valor: $3} }
	;

acionamento
	: comando
		{ $$ = &ast.Acionamento{Comandos: []*ast.Comando{$1}} }
	| acionamento CONECTOR comando
		{ $1.Comandos = append($1.Comandos, $3); $$ = $1 }
	;

comando
	: ACAO DISPOSITIVO LOCAL
		{ $$ = &ast.Comando{Pos: $1.Pos, Acao: $1.Lexema, Dispositivo: $2.Lexema, Local: $3.Lexema} }
	;

condicional
	: SE ABRE_PAR expr FECHA_PAR bloco senao_opt
		{ $$ = &ast.Se{Pos: $1.Pos, Cond: $3, Entao: $5, Senao: $6} }
	;

senao_opt
	: /* vazio */
		{ $$ = nil }
	| SENAO bloco
		{ $$ = $2 }
	| SENAO condicional
		{ $$ = $2 }
	;

repeticao
	: ENQUANTO ABRE_PAR expr FECHA_PAR bloco
		{ $$ = &ast.Enquanto{Pos: $1.Pos, Cond: $3, Corpo: $5} }
	;

bloco
	: ABRE_CHAVE lista_cmd FECHA_CHAVE
		{ $$ = &ast.Bloco{Abre: $1.Pos, Cmds: $2, Fecha: $3.Pos} }
	| ABRE_CHAVE lista_cmd error FECHA_CHAVE
		{ $$ = &ast.Bloco{Abre: $1.Pos, Cmds: append($2, yylex.(*Lexico).noErro()), Fecha: $4.Pos} }
	;

expr
	: expr OU expr_e
		{ $$ = binaria($1, $2, $3) }
	| expr_e
	;

expr_e
	: expr_e E expr_nao
		{ $$ = binaria($1, $2, $3) }
	| expr_nao
	;

expr_nao
	: NAO expr_nao
		{ $$ = unaria($1, $2) }
	| expr_rel
	;

expr_rel
	: expr_soma
	| expr_soma op_rel expr_soma
		{ $$ = binaria($1, $2, $3) }
	;

op_rel
	: IGUAL
	| DIFERENTE
	| MENOR
	| MENOR_IGUAL
	| MAIOR
	| MAIOR_IGUAL
	;

expr_soma
	: expr_soma MAIS expr_mult
		{ $$ = binaria($1, $2, $3) }
	| expr_soma MENOS expr_mult
		{ $$ = binaria($1, $2, $3) }
	| expr_mult
	;

expr_mult
	: expr_mult VEZES expr_unaria
		{ $$ = binaria($1, $2, $3) }
	| expr_mult DIVIDIDO expr_unaria
		{ $$ = binaria($1, $2, $3) }
	| expr_unaria
	;

expr_unaria
	: MENOS expr_unaria
		{ $$ = unaria($1, $2) }
	| primario
	;

primario
	: ID
		{ $$ = &ast.Variavel{Nome: $1.Lexema, Pos: $1.Pos} }
	| NUM
		{ $$ = &ast.LiteralInteiro{Valor: $1.Valor, Texto: $1.Lexema, Pos: $1.Pos} }
	| VERDADEIRO
		{ $$ = &ast.LiteralLogico{Valor: true, Pos: $1.Pos} }
	| FALSO
		{ $$ = &ast.LiteralLogico{Valor: false, Pos: $1.Pos} }
	| ABRE_PAR expr FECHA_PAR
		{ $$ = $2 }
	;

%%
