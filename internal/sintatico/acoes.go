package sintatico

import "github.com/joaolucaslm/etapa-3-alex/internal/ast"

// Funções auxiliares usadas nas ações semânticas de sintatico.y.

// declaracao cria o nó de "tipo nome" ou "tipo nome = valor" (valor pode ser nil).
func declaracao(tipo, nome Token, valor ast.Expr) ast.Cmd {
	t := ast.Inteiro
	if tipo.Codigo == LOGICO {
		t = ast.Logico
	}
	return &ast.Declaracao{Pos: tipo.Pos, Tipo: t, Nome: nome.Lexema, NomePos: nome.Pos, Valor: valor}
}

func binaria(esq ast.Expr, op Token, dir ast.Expr) ast.Expr {
	return &ast.Binaria{Op: op.Lexema, OpPos: op.Pos, Esq: esq, Dir: dir}
}

func unaria(op Token, operando ast.Expr) ast.Expr {
	return &ast.Unaria{Op: op.Lexema, OpPos: op.Pos, Operando: operando}
}

// noErro cria o nó que marca, na árvore, o trecho descartado pela recuperação
// de erros.
func (l *Lexico) noErro() ast.Cmd {
	return &ast.ErroSintatico{Pos: l.posErro}
}
