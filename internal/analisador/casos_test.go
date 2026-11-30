package analisador

import (
	"slices"
	"strings"
	"testing"

	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

// Cada programa de exemplo produz exatamente os diagnósticos esperados
// (código e linha:coluna, na ordem do código).
func TestProgramasDeExemplo(t *testing.T) {
	for _, e := range ExecutarCasos() {
		t.Run(e.Caso.Arquivo, func(t *testing.T) {
			if !e.Confere {
				t.Errorf("diagnósticos\n obtidos:   %s\n esperados: %s\n%v",
					ListaEsperados(e.Obtidos), ListaEsperados(e.Caso.Esperados), e.Resultado.Diagnosticos)
			}
			if strings.HasPrefix(e.Caso.Arquivo, "validos/") != e.Caso.Valido() {
				t.Errorf("a pasta do arquivo não combina com o resultado esperado")
			}
			for _, d := range e.Resultado.Diagnosticos {
				if strings.TrimSpace(d.Mensagem) == "" || d.Pos.Linha < 1 || d.Pos.Coluna < 1 {
					t.Errorf("diagnóstico sem mensagem ou posição: %#v", d)
				}
			}
		})
	}
}

// Todo arquivo de exemplos/ está na bateria, e vice-versa.
func TestBateriaCobreTodosOsArquivos(t *testing.T) {
	var naBateria []string
	for _, c := range Casos {
		naBateria = append(naBateria, c.Arquivo)
	}
	slices.Sort(naBateria)
	if arquivos := ArquivosDeExemplo(); !slices.Equal(arquivos, naBateria) {
		t.Errorf("arquivos em exemplos/ e casos da bateria diferem:\n arquivos: %v\n bateria:  %v", arquivos, naBateria)
	}
}

// A bateria exercita todas as regras: cada código aparece em algum exemplo,
// e há exemplos válidos e inválidos.
func TestBateriaCobreTodasAsRegras(t *testing.T) {
	vistos := map[diagnostico.Codigo]bool{}
	validos, invalidos := 0, 0
	for _, c := range Casos {
		for _, e := range c.Esperados {
			vistos[e.Codigo] = true
		}
		if c.Valido() {
			validos++
		} else {
			invalidos++
		}
	}
	for _, r := range diagnostico.Regras {
		if !vistos[r.Codigo] {
			t.Errorf("nenhum exemplo cobre a regra %s (%s)", r.Codigo, r.Descricao)
		}
	}
	if validos < 3 || invalidos < 3 {
		t.Errorf("esperava ao menos 3 válidos e 3 inválidos; há %d e %d", validos, invalidos)
	}
}

func TestSemanticaSoRodaSemErrosAnteriores(t *testing.T) {
	casos := []struct {
		nome      string
		fonte     string
		semantica bool
	}{
		{"programa correto", "inteiro x = 1; x = x;", true},
		{"só erro semântico", "x = 1;", true},
		{"erro léxico", "inteiro x = 1 @; x = y;", false},
		{"erro sintático", "inteiro x = ; y = 1;", false},
	}
	for _, c := range casos {
		r := Analisar("teste", c.fonte)
		if r.SemanticaExecutada() != c.semantica {
			t.Errorf("%s: semântica executada = %v, esperado %v", c.nome, r.SemanticaExecutada(), c.semantica)
		}
		if !c.semantica && r.Diagnosticos.DaFase(diagnostico.Semantica) != 0 {
			t.Errorf("%s: não deveria haver erro semântico (o y não declarado não é relatado)", c.nome)
		}
	}
}

func TestSaidaTemTodasAsSecoes(t *testing.T) {
	casos := []struct {
		arquivo string
		trechos []string
	}{
		{"validos/03_escopos.alex", []string{
			"=== 1. TOKENS", "=== 2. ÁRVORE SINTÁTICA (anotada", "=== 3. TABELA DE SÍMBOLOS (5 símbolos em 7 escopos)",
			"NOME", "TIPO", "ESCOPO", "DECLARADA EM", "USADA", "brilho", "se@7:21", "Nenhum erro ou aviso.",
			"└── bloco@19:1: garagem_aberta", "Resultado: PROGRAMA ACEITO",
		}},
		{"invalidos/02_sintatico.alex", []string{
			"<erro sintático: trecho descartado>", "(não construída: a análise semântica só roda",
			"8:22: erro sintático [SIN]", "   8 |     DESLIGAR LUZ SALA", "Resultado: PROGRAMA REJEITADO (6 erros",
		}},
		{"invalidos/03_sintatico_fim.alex", []string{"(não construída: a recuperação de erros chegou ao fim"}},
		{"invalidos/06_semantico_tipos.alex", []string{"Variável ligado : logico", "[S3]"}},
	}
	for _, c := range casos {
		fonte, err := LerExemplo(c.arquivo)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		Escrever(&b, Analisar(c.arquivo, fonte))
		for _, trecho := range c.trechos {
			if !strings.Contains(b.String(), trecho) {
				t.Errorf("%s: a saída deveria conter %q\n%s", c.arquivo, trecho, b.String())
			}
		}
	}
}

func TestMarcadorDeColuna(t *testing.T) {
	var b strings.Builder
	EscreverDiagnosticos(&b, Analisar("t", "\tinteiro x = @;"))
	// Com a tabulação mostrada como um espaço, o ^ fica embaixo do @ (coluna 14).
	linhas := strings.Split(b.String(), "\n")
	codigo, marcador := linhas[1], linhas[2]
	if strings.IndexRune(codigo, '@') != strings.IndexRune(marcador, '^') {
		t.Errorf("marcador desalinhado:\n%s\n%s", codigo, marcador)
	}
}
