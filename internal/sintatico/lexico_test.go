package sintatico

import (
	"slices"
	"strings"
	"testing"

	"github.com/joaolucaslm/etapa-3-alex/internal/alfabeto"
	"github.com/joaolucaslm/etapa-3-alex/internal/diagnostico"
)

// nomes devolve "NOME:lexema" de cada token, sem o FIM final.
func nomes(ts []Token) []string {
	var r []string
	for _, t := range ts {
		if t.Codigo == FIM {
			continue
		}
		r = append(r, t.Nome()+":"+t.Lexema)
	}
	return r
}

func TestTokens(t *testing.T) {
	casos := []struct {
		nome    string
		entrada string
		tokens  string // "NOME:lexema" separados por espaço
	}{
		{"declaração", "inteiro x = 10;", "INTEIRO:inteiro ID:x ATRIB:= NUM:10 PONTO_VIRGULA:;"},
		{"palavra-chave é prefixo de identificador", "se sensor senao senaox e eu",
			"SE:se ID:sensor SENAO:senao ID:senaox E:e ID:eu"},
		{"operadores de dois caracteres (casamento mais longo)", "== = != <= < >= > ",
			"IGUAL:== ATRIB:= DIFERENTE:!= MENOR_IGUAL:<= MENOR:< MAIOR_IGUAL:>= MAIOR:>"},
		{"sem espaços entre tokens", "x=(a+b)*-2;",
			"ID:x ATRIB:= ABRE_PAR:( ID:a MAIS:+ ID:b FECHA_PAR:) VEZES:* MENOS:- NUM:2 PONTO_VIRGULA:;"},
		{"comandos da etapa 2", "LIGAR LUZ SALA E DESLIGAR TV QUARTO",
			"ACAO:LIGAR DISPOSITIVO:LUZ LOCAL:SALA CONECTOR:E ACAO:DESLIGAR DISPOSITIVO:TV LOCAL:QUARTO"},
		{"maiúsculas e minúsculas são diferentes", "ligar Se E e", "ID:ligar ID:Se CONECTOR:E E:e"},
		{"comentário até o fim da linha", "x // comentário com acentos e { ; }\ny", "ID:x ID:y"},
		{"divisão não é comentário", "a / b", "ID:a DIVIDIDO:/ ID:b"},
		{"literais lógicos", "verdadeiro falso nao ou", "VERDADEIRO:verdadeiro FALSO:falso NAO:nao OU:ou"},
		{"identificador com _ e dígitos", "_temp1 garagem_aberta", "ID:_temp1 ID:garagem_aberta"},
		{"entrada vazia", "", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ts, diags := Tokens(c.entrada)
			if len(diags) != 0 {
				t.Fatalf("erros léxicos inesperados: %v", diags)
			}
			if got := strings.Join(nomes(ts), " "); got != c.tokens {
				t.Errorf("tokens\n obtidos:  %s\n esperados: %s", got, c.tokens)
			}
			if last := ts[len(ts)-1]; last.Codigo != FIM {
				t.Errorf("o último token deveria ser FIM, foi %s", last.Nome())
			}
		})
	}
}

func TestPosicoes(t *testing.T) {
	// Colunas contam runas: os acentos do comentário não deslocam nada, e o
	// 'ç' ocupa uma coluna, embora tenha dois bytes.
	fonte := "inteiro x;\n// ação\n\tlogico ok = nao x;\r\n  z"
	ts, _ := Tokens(fonte)
	esperado := []string{"1:1", "1:9", "1:10", "3:2", "3:9", "3:12", "3:14", "3:18", "3:19", "4:3", "4:4"}
	var obtido []string
	for _, tk := range ts {
		obtido = append(obtido, tk.Pos.String())
	}
	if !slices.Equal(obtido, esperado) {
		t.Errorf("posições\n obtidas:   %v\n esperadas: %v", obtido, esperado)
	}
}

func TestBOMIgnorado(t *testing.T) {
	ts, diags := Tokens(string(rune(0xFEFF)) + "inteiro x;")
	if len(diags) != 0 || ts[0].Pos.String() != "1:1" || ts[0].Codigo != INTEIRO {
		t.Errorf("BOM deveria ser ignorado: %v %v", ts, diags)
	}
}

func TestErrosLexicos(t *testing.T) {
	casos := []struct {
		nome    string
		entrada string
		erros   []string // "CÓDIGO linha:coluna"
		tokens  string   // tokens entregues depois da recuperação léxica
	}{
		{"caractere inválido é descartado", "x @ y", []string{"L1 1:3"}, "ID:x ID:y"},
		{"vários caracteres inválidos", "#x$", []string{"L1 1:1", "L1 1:3"}, "ID:x"},
		{"letra acentuada", "ação", []string{"L1 1:2", "L1 1:3"}, "ID:a ID:o"},
		{"caractere fora do BMP conta como uma coluna", "😀x ?", []string{"L1 1:1", "L1 1:4"}, "ID:x"},
		{"número seguido de letras", "x = 30graus;", []string{"L2 1:5"}, "ID:x ATRIB:= NUM:30graus PONTO_VIRGULA:;"},
		{"número grande demais", "99999999999999999999", []string{"L3 1:1"}, "NUM:99999999999999999999"},
		{"operadores de outras linguagens", "a && b || !c", []string{"L4 1:3", "L4 1:8", "L4 1:11"},
			"ID:a E:&& ID:b OU:|| NAO:! ID:c"},
		{"& isolado", "a & b", []string{"L1 1:3"}, "ID:a ID:b"},
		{"NUL no meio do arquivo", "a\x00b", []string{"L1 1:2"}, "ID:a ID:b"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ts, diags := Tokens(c.entrada)
			var obtidos []string
			for _, d := range diags {
				if d.Fase != diagnostico.Lexica {
					t.Errorf("fase errada: %v", d)
				}
				obtidos = append(obtidos, string(d.Codigo)+" "+d.Pos.String())
			}
			if !slices.Equal(obtidos, c.erros) {
				t.Errorf("erros\n obtidos:   %v\n esperados: %v", obtidos, c.erros)
			}
			if got := strings.Join(nomes(ts), " "); got != c.tokens {
				t.Errorf("tokens\n obtidos:  %s\n esperados: %s", got, c.tokens)
			}
		})
	}
}

func TestValorDosNumeros(t *testing.T) {
	ts, _ := Tokens("0 42 9223372036854775807 30graus")
	esperado := []int64{0, 42, 9223372036854775807, 30}
	for i, v := range esperado {
		if ts[i].Valor != v {
			t.Errorf("token %d (%s): valor %d, esperado %d", i, ts[i].Lexema, ts[i].Valor, v)
		}
	}
}

// Os comandos de Alex são exatamente o alfabeto Σ da etapa 2: cada símbolo
// de Σ vira o token da sua classe.
func TestAlfabetoDaEtapa2(t *testing.T) {
	classe := map[alfabeto.Classe]int{
		alfabeto.Acao: ACAO, alfabeto.Dispositivo: DISPOSITIVO, alfabeto.Local: LOCAL, alfabeto.Conector: CONECTOR,
	}
	for _, d := range alfabeto.Definicoes() {
		ts, diags := Tokens(string(d.Simbolo))
		if len(diags) != 0 || len(ts) != 2 || ts[0].Codigo != classe[d.Classe] {
			t.Errorf("%s (%s) deveria ser o token %s; obtido %v %v", d.Simbolo, d.Classe,
				NomeDoToken(classe[d.Classe]), nomes(ts), diags)
		}
	}
}

// A tabela InfoTokens (usada no relatório e nas mensagens) precisa cobrir
// exatamente os tokens declarados em sintatico.y, e cada token de lexema fixo
// precisa ser reconhecido pelo léxico a partir do seu padrão.
func TestInfoTokensConfereComEspecificacao(t *testing.T) {
	var declarados, descritos []string
	declarados = append(declarados, Gramatica().Terminais...)
	for _, i := range InfoTokens {
		descritos = append(descritos, i.Nome)
		if NomeDoToken(i.Codigo) != i.Nome {
			t.Errorf("código de %s não confere", i.Nome)
		}
		if !i.Fixo() || i.Codigo == FIM {
			continue
		}
		ts, diags := Tokens(i.Padrao)
		if len(diags) != 0 || len(ts) != 2 || ts[0].Codigo != i.Codigo {
			t.Errorf("o padrão %q deveria produzir o token %s; obtido %v %v", i.Padrao, i.Nome, nomes(ts), diags)
		}
	}
	if !slices.Equal(declarados, descritos) {
		t.Errorf("tokens de sintatico.y e de InfoTokens diferem:\n .y:     %v\n tabela: %v", declarados, descritos)
	}
}
