package sintatico

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// A especificação do goyacc é embutida no executável para que a gramática
// formal (impressa pela CLI e pelo relatório) seja lida do MESMO arquivo que
// gera o parser: não existe uma segunda cópia da gramática para desatualizar.
//
//go:embed sintatico.y
var especificacao string

// TokenErro é o terminal especial do yacc usado nas produções de recuperação.
const TokenErro = "error"

// Producao é uma regra A → α da gramática.
type Producao struct {
	Numero   int // número da regra no parser gerado (1, 2, ...)
	Esquerda string
	Direita  []string // vazio representa ε
}

// Recuperacao diz se a produção usa o token error. Essas produções guiam a
// recuperação de erros do parser e não fazem parte da linguagem gerada.
func (p Producao) Recuperacao() bool { return slices.Contains(p.Direita, TokenErro) }

// GLC é a gramática livre de contexto G = (V, Σ, P, S) da linguagem Alex.
type GLC struct {
	Inicial      string
	NaoTerminais []string // V, na ordem em que aparecem em sintatico.y
	Terminais    []string // Σ, nomes dos tokens na ordem de declaração
	Producoes    []Producao
}

// Gramatica devolve a gramática lida de sintatico.y.
var Gramatica = sync.OnceValue(func() GLC {
	g, err := lerGramatica(especificacao)
	if err != nil {
		panic("sintatico.y inválido: " + err.Error())
	}
	return g
})

// EhNaoTerminal diz se s pertence a V.
func (g GLC) EhNaoTerminal(s string) bool { return slices.Contains(g.NaoTerminais, s) }

// ProducoesDe devolve as produções com o não terminal à esquerda, incluindo
// as de recuperação somente se incluirRecuperacao for verdadeiro.
func (g GLC) ProducoesDe(a string, incluirRecuperacao bool) []Producao {
	var r []Producao
	for _, p := range g.Producoes {
		if p.Esquerda == a && (incluirRecuperacao || !p.Recuperacao()) {
			r = append(r, p)
		}
	}
	return r
}

// Linguagem devolve P sem as produções de recuperação.
func (g GLC) Linguagem() []Producao {
	var r []Producao
	for _, p := range g.Producoes {
		if !p.Recuperacao() {
			r = append(r, p)
		}
	}
	return r
}

// Recuperacoes devolve só as produções com o token error.
func (g GLC) Recuperacoes() []Producao {
	var r []Producao
	for _, p := range g.Producoes {
		if p.Recuperacao() {
			r = append(r, p)
		}
	}
	return r
}

// SimboloTexto escreve um símbolo da gramática em texto: terminais de lexema
// fixo entre aspas ('se', ';'), classes de tokens em MAIÚSCULAS (ID, NUM) e
// não terminais em minúsculas.
func SimboloTexto(s string) string {
	if info, ok := InfoPorNome(s); ok {
		if info.Fixo() {
			return "'" + info.Simbolo + "'"
		}
		return info.Simbolo
	}
	return s
}

// DireitaTexto escreve o lado direito de uma produção (ε se vazio).
func (p Producao) DireitaTexto() string {
	if len(p.Direita) == 0 {
		return "ε"
	}
	partes := make([]string, len(p.Direita))
	for i, s := range p.Direita {
		partes[i] = SimboloTexto(s)
	}
	return strings.Join(partes, " ")
}

func (p Producao) String() string { return p.Esquerda + " → " + p.DireitaTexto() }

// Formal escreve a gramática completa em texto.
func (g GLC) Formal() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Gramática livre de contexto da linguagem Alex (lida de internal/sintatico/sintatico.y)\n\n")
	fmt.Fprintf(&b, "G = (V, Σ, P, %s)\n\n", g.Inicial)
	fmt.Fprintf(&b, "V = { %s }\n    (%d não terminais)\n\n", strings.Join(g.NaoTerminais, ", "), len(g.NaoTerminais))
	var sigma []string
	for _, t := range g.Terminais {
		sigma = append(sigma, SimboloTexto(t))
	}
	fmt.Fprintf(&b, "Σ = { %s }\n    (%d terminais)\n\n", strings.Join(sigma, ", "), len(sigma))
	fmt.Fprintf(&b, "P (%d produções):\n", len(g.Linguagem()))
	largura := 0
	for _, a := range g.NaoTerminais {
		largura = max(largura, len(a))
	}
	escrever := func(ps []Producao) {
		ultima := ""
		for _, p := range ps {
			if p.Esquerda != ultima {
				fmt.Fprintf(&b, "  %-*s → %s\n", largura, p.Esquerda, p.DireitaTexto())
			} else {
				fmt.Fprintf(&b, "  %-*s | %s\n", largura, "", p.DireitaTexto())
			}
			ultima = p.Esquerda
		}
	}
	escrever(g.Linguagem())
	fmt.Fprintf(&b, "\nProduções de recuperação de erros (token especial error; não fazem parte de L(G)):\n")
	escrever(g.Recuperacoes())
	return b.String()
}

// ---------------------------------------------------------------------------
// Leitura de sintatico.y

// lerGramatica extrai de uma especificação do yacc os tokens declarados
// (%token), o símbolo inicial (%start) e as regras da seção entre os dois %%.
// O código das ações ({ ... }) é ignorado.
func lerGramatica(y string) (GLC, error) {
	secoes := strings.Split(strings.ReplaceAll(y, "\r\n", "\n"), "\n%%")
	if len(secoes) < 2 {
		return GLC{}, fmt.Errorf("não encontrei a seção de regras (%%%%)")
	}
	var g GLC
	for _, linha := range strings.Split(secoes[0], "\n") {
		campos := strings.Fields(linha)
		if len(campos) == 0 {
			continue
		}
		switch campos[0] {
		case "%token":
			for _, c := range campos[1:] {
				if !strings.HasPrefix(c, "<") {
					g.Terminais = append(g.Terminais, c)
				}
			}
		case "%start":
			if len(campos) > 1 {
				g.Inicial = campos[1]
			}
		}
	}

	itens, err := separarRegras(secoes[1])
	if err != nil {
		return GLC{}, err
	}
	numero := 1
	for i := 0; i < len(itens); {
		if i+1 >= len(itens) || itens[i+1] != ":" || !ehNome(itens[i]) {
			return GLC{}, fmt.Errorf("esperava 'nome :' perto de %q", strings.Join(itens[i:min(i+4, len(itens))], " "))
		}
		esquerda := itens[i]
		if !slices.Contains(g.NaoTerminais, esquerda) {
			g.NaoTerminais = append(g.NaoTerminais, esquerda)
		}
		i += 2
		direita := []string{}
		for ; i < len(itens); i++ {
			switch s := itens[i]; s {
			case "|", ";":
				g.Producoes = append(g.Producoes, Producao{Numero: numero, Esquerda: esquerda, Direita: direita})
				numero++
				direita = []string{}
				if s == ";" {
					i++
					goto proxima
				}
			default:
				direita = append(direita, s)
			}
		}
		return GLC{}, fmt.Errorf("regra de %s sem ';' no final", esquerda)
	proxima:
	}
	if g.Inicial == "" && len(g.NaoTerminais) > 0 {
		g.Inicial = g.NaoTerminais[0]
	}
	for _, p := range g.Producoes {
		for _, s := range p.Direita {
			if s != TokenErro && !slices.Contains(g.NaoTerminais, s) && !slices.Contains(g.Terminais, s) {
				return GLC{}, fmt.Errorf("símbolo %q não é token declarado nem não terminal", s)
			}
		}
	}
	return g, nil
}

func ehNome(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		letra := r == '_' || r == '.' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !letra && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// separarRegras quebra a seção de regras em nomes, ':', '|' e ';', pulando
// comentários e o código das ações.
func separarRegras(s string) ([]string, error) {
	var itens []string
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case strings.HasPrefix(s[i:], "/*"):
			fim := strings.Index(s[i+2:], "*/")
			if fim < 0 {
				return nil, fmt.Errorf("comentário /* sem */")
			}
			i += fim + 4
		case strings.HasPrefix(s[i:], "//"):
			if fim := strings.IndexByte(s[i:], '\n'); fim >= 0 {
				i += fim
			} else {
				i = len(s)
			}
		case c == '{':
			fim, err := fimDaAcao(s, i)
			if err != nil {
				return nil, err
			}
			i = fim
		case c == ':' || c == '|' || c == ';':
			itens = append(itens, string(c))
			i++
		case c == '%' && strings.HasPrefix(s[i:], "%prec"):
			return nil, fmt.Errorf("%%prec não é usado nesta gramática (a precedência está nos não terminais)")
		default:
			j := i
			for j < len(s) && ehNome(s[i:j+1]) {
				j++
			}
			if j == i {
				return nil, fmt.Errorf("caractere inesperado %q na seção de regras", c)
			}
			itens = append(itens, s[i:j])
			i = j
		}
	}
	return itens, nil
}

// fimDaAcao devolve o índice logo depois do '}' que fecha a ação iniciada em
// s[i] == '{', respeitando chaves aninhadas e literais de texto do Go.
func fimDaAcao(s string, i int) (int, error) {
	nivel := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '{':
			nivel++
		case '}':
			nivel--
			if nivel == 0 {
				return j + 1, nil
			}
		case '"', '\'', '`':
			delim := s[j]
			for j++; j < len(s) && s[j] != delim; j++ {
				if s[j] == '\\' && delim != '`' {
					j++
				}
			}
		}
	}
	return 0, fmt.Errorf("ação iniciada com '{' sem '}'")
}
