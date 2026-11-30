package semantico

import (
	"fmt"
	"slices"

	"github.com/joaolucaslm/etapa-3-alex/internal/ast"
)

// RegraOperador define a tipagem de um grupo de operadores. A mesma tabela é
// usada pela verificação e pelo relatório.
type RegraOperador struct {
	Operadores []string
	Unario     bool
	// Operando é o tipo exigido de cada operando. Indefinido significa "os dois
	// operandos precisam ter o mesmo tipo, qualquer que seja" (== e !=).
	Operando  ast.Tipo
	Resultado ast.Tipo
	Descricao string
}

// RegrasOperadores lista a tipagem de todos os operadores.
var RegrasOperadores = []RegraOperador{
	{[]string{"+", "-", "*", "/"}, false, ast.Inteiro, ast.Inteiro, "aritméticos"},
	{[]string{"<", "<=", ">", ">="}, false, ast.Inteiro, ast.Logico, "relacionais"},
	{[]string{"==", "!="}, false, ast.Indefinido, ast.Logico, "igualdade"},
	{[]string{"e", "ou"}, false, ast.Logico, ast.Logico, "lógicos"},
	{[]string{"-"}, true, ast.Inteiro, ast.Inteiro, "negação aritmética"},
	{[]string{"nao"}, true, ast.Logico, ast.Logico, "negação lógica"},
}

func regraDe(op string, unario bool) RegraOperador {
	for _, r := range RegrasOperadores {
		if r.Unario == unario && slices.Contains(r.Operadores, op) {
			return r
		}
	}
	panic(fmt.Sprintf("operador sem regra de tipo: %q (unário: %v)", op, unario))
}

// OperandosTexto descreve os operandos exigidos, por exemplo "inteiro × inteiro".
func (r RegraOperador) OperandosTexto() string {
	if r.Unario {
		return r.Operando.String()
	}
	if r.Operando == ast.Indefinido {
		return "T × T (mesmo tipo)"
	}
	return r.Operando.String() + " × " + r.Operando.String()
}
