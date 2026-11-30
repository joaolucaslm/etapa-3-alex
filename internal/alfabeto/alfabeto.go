// Pacote alfabeto define o alfabeto Σ da linguagem de comandos de automação
// residencial.
//
// O alfabeto é definido em NÍVEL DE PALAVRAS-CHAVE: cada palavra (LIGAR, LUZ,
// SALA, ...) é UM símbolo de Σ. Assim o autômato fica pequeno e legível, pois
// ele não precisa ler letra por letra.
package alfabeto

import (
	"slices"
	"strings"
)

// Simbolo é um elemento do alfabeto (uma palavra-chave).
type Simbolo string

// Símbolos de Σ.
const (
	// Ações
	LIGAR    Simbolo = "LIGAR"
	DESLIGAR Simbolo = "DESLIGAR"

	// Dispositivos
	LUZ        Simbolo = "LUZ"
	TV         Simbolo = "TV"
	VENTILADOR Simbolo = "VENTILADOR"
	PORTAO     Simbolo = "PORTAO"

	// Locais
	SALA    Simbolo = "SALA"
	QUARTO  Simbolo = "QUARTO"
	COZINHA Simbolo = "COZINHA"
	GARAGEM Simbolo = "GARAGEM"

	// Conector
	E Simbolo = "E"
)

// Símbolos extras usados SOMENTE na extensão não regular da linguagem
// (blocos aninhados). Eles formam o alfabeto estendido Σ' = Σ ∪ {ABRE, FECHA}.
const (
	ABRE  Simbolo = "ABRE"
	FECHA Simbolo = "FECHA"
)

// Classe agrupa símbolos com o mesmo papel na formação de um comando.
type Classe string

const (
	Acao        Classe = "Ação"
	Dispositivo Classe = "Dispositivo"
	Local       Classe = "Local"
	Conector    Classe = "Conector"
	Delimitador Classe = "Delimitador"
)

// Definicao descreve um símbolo: sua classe e o que ele significa no domínio.
type Definicao struct {
	Simbolo     Simbolo
	Classe      Classe
	Significado string
}

// definicoes lista Σ, na ordem em que os símbolos aparecem nas tabelas.
var definicoes = []Definicao{
	{LIGAR, Acao, "liga (aciona) o dispositivo"},
	{DESLIGAR, Acao, "desliga o dispositivo"},
	{LUZ, Dispositivo, "iluminação do cômodo"},
	{TV, Dispositivo, "televisor"},
	{VENTILADOR, Dispositivo, "ventilador"},
	{PORTAO, Dispositivo, "portão automático (escrito sem acento)"},
	{SALA, Local, "cômodo: sala"},
	{QUARTO, Local, "cômodo: quarto"},
	{COZINHA, Local, "cômodo: cozinha"},
	{GARAGEM, Local, "cômodo: garagem"},
	{E, Conector, "encadeia dois comandos"},
}

// definicoesBloco são os símbolos acrescentados em Σ'.
var definicoesBloco = []Definicao{
	{ABRE, Delimitador, "abre um bloco (como um parêntese de abertura)"},
	{FECHA, Delimitador, "fecha um bloco (como um parêntese de fechamento)"},
}

// Definicoes devolve a descrição de cada símbolo de Σ.
func Definicoes() []Definicao { return slices.Clone(definicoes) }

// DefinicoesExtras devolve a descrição dos símbolos de Σ' que não estão em Σ.
func DefinicoesExtras() []Definicao { return slices.Clone(definicoesBloco) }

// Sigma devolve o alfabeto Σ.
func Sigma() []Simbolo { return simbolosDe(definicoes) }

// SigmaLinha devolve o alfabeto estendido Σ' = Σ ∪ {ABRE, FECHA}.
func SigmaLinha() []Simbolo {
	return append(Sigma(), simbolosDe(definicoesBloco)...)
}

// DaClasse devolve os símbolos de Σ que pertencem à classe c.
func DaClasse(c Classe) []Simbolo {
	var r []Simbolo
	for _, d := range definicoes {
		if d.Classe == c {
			r = append(r, d.Simbolo)
		}
	}
	return r
}

// ListaDaClasse devolve os símbolos da classe separados por vírgula,
// por exemplo "LIGAR, DESLIGAR". Útil em mensagens.
func ListaDaClasse(c Classe) string {
	return Juntar(DaClasse(c), ", ")
}

// Juntar concatena símbolos com o separador dado.
func Juntar(simbolos []Simbolo, sep string) string {
	partes := make([]string, len(simbolos))
	for i, s := range simbolos {
		partes[i] = string(s)
	}
	return strings.Join(partes, sep)
}

func simbolosDe(defs []Definicao) []Simbolo {
	r := make([]Simbolo, len(defs))
	for i, d := range defs {
		r[i] = d.Simbolo
	}
	return r
}
