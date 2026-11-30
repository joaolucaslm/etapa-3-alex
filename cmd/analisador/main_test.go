package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCodigosDeSaida(t *testing.T) {
	dir := t.TempDir()
	escrever := func(nome, conteudo string) string {
		caminho := filepath.Join(dir, nome)
		if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
		return caminho
	}
	valido := escrever("valido.alex", "inteiro x = 1;\nse (x > 0) { LIGAR LUZ SALA; }\n")
	comAviso := escrever("aviso.alex", "inteiro x = 1;\n")
	invalido := escrever("invalido.alex", "x = 1;\n")

	casos := []struct {
		nome    string
		args    []string
		entrada string
		codigo  int
		contem  string
	}{
		{"programa aceito", []string{valido}, "", saidaOK, "PROGRAMA ACEITO"},
		{"avisos não rejeitam", []string{comAviso}, "", saidaOK, "[A1]"},
		{"programa com erro", []string{invalido}, "", saidaRejeitada, "PROGRAMA REJEITADO"},
		{"entrada padrão", []string{"-"}, "LIGAR TV SALA;", saidaOK, "(entrada padrão)"},
		{"arquivo inexistente", []string{filepath.Join(dir, "nao_existe.alex")}, "", saidaUso, ""},
		{"sem argumentos", nil, "", saidaUso, ""},
		{"argumentos demais", []string{valido, valido}, "", saidaUso, ""},
		{"testar", []string{"testar"}, "", saidaOK, "12 de 12 programas conferem"},
		{"gramatica", []string{"gramatica"}, "", saidaOK, "G = (V, Σ, P, programa)"},
		{"tokens", []string{"tokens"}, "", saidaOK, "PONTO_VIRGULA"},
		{"ajuda", []string{"ajuda"}, "", saidaOK, "Uso: analisador"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var saida, erros strings.Builder
			codigo := executar(c.args, strings.NewReader(c.entrada), &saida, &erros)
			if codigo != c.codigo {
				t.Errorf("código %d, esperado %d\n%s%s", codigo, c.codigo, saida.String(), erros.String())
			}
			if c.contem != "" && !strings.Contains(saida.String(), c.contem) {
				t.Errorf("a saída deveria conter %q:\n%s", c.contem, saida.String())
			}
		})
	}
}
