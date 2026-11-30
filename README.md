# ALEX - Linguagem formal de comandos de automação residencial

Linguagem inspirada na Alexa da Amazon

Trabalho de **Linguagens Formais e Autômatos** (etapa 3), em Go. **Alex** é uma
linguagem *livre de contexto* com variáveis, expressões, `se`/`senao` e
`enquanto`, e o analisador léxico, sintático e semântico é gerado com
**golex + goyacc**, que equivalem em Go a JFlex + JCup (ou Flex + Bison).

A linguagem está ligada à etapa 2 do trabalho: os comandos de automação dela
(`LIGAR LUZ SALA E DESLIGAR TV QUARTO`) são uma das instruções de Alex. O código
da etapa 2 continua no repositório (`cmd/reconhecedor`, com o relatório em
[relatorio/](relatorio)), porque o analisador reaproveita o alfabeto dela.

Relatório da etapa 3: [relatorio-etapa3/relatorio.pdf](relatorio-etapa3/relatorio.pdf),
gerado por `go run ./cmd/build pdf etapa3`.

```sh
git clone https://github.com/joaolucaslm/etapa-3-alex.git
cd etapa-3-alex
go run ./cmd/analisador exemplos/validos/01_termostato.alex
```

## A linguagem Alex

```text
// Termostato: liga o ventilador quando a sala está quente e ocupada.
inteiro temperatura = 28;
inteiro limite = 25;
logico presenca = verdadeiro;

se (temperatura > limite e presenca) {
    LIGAR VENTILADOR SALA E DESLIGAR LUZ SALA;
} senao {
    DESLIGAR VENTILADOR SALA;
}
```

- **Tipos**: `inteiro` e `logico` (`verdadeiro`/`falso`); uma variável por declaração.
- **Expressões**: `+ - * /`, `-` unário, `== != < <= > >=`, `e ou nao` e parênteses.
  Precedência, da mais fraca para a mais forte: `ou` < `e` < `nao` < relacionais
  < `+ -` < `* /` < `-` unário. Os relacionais não associam (`a < b < c` é erro).
- **Controle**: `se (...) { }`, `senao { }`, `senao se (...) { }`, `enquanto (...) { }`
  e blocos `{ }` soltos. As chaves são obrigatórias, e cada bloco abre um escopo.
- **Acionamento**: `LIGAR LUZ SALA E DESLIGAR TV QUARTO;`. A sequência de
  comandos é exatamente uma cadeia da linguagem da etapa 2.
- Palavras-chave em minúsculas e comandos em MAIÚSCULAS; comentários com `//`.

## Analisador

```sh
go run ./cmd/analisador exemplos/validos/01_termostato.alex   # analisa um programa ("-" = entrada padrão)
go run ./cmd/analisador testar      # roda os 12 programas de exemplo e compara com o esperado
go run ./cmd/analisador gramatica   # GLC G = (V, Σ, P, S), lida do próprio sintatico.y
go run ./cmd/analisador tokens      # tokens e padrões do lexico.l
```

A análise de um programa imprime:

1. os **tokens**, com linha:coluna e lexema;
2. a **árvore sintática**, anotada com os tipos das expressões;
3. a **tabela de símbolos** (nome, tipo, escopo, nível, linha:coluna da
   declaração, se é usada) e a árvore de escopos;
4. os **erros e avisos** léxicos, sintáticos e semânticos, com linha:coluna e um
   `^` embaixo do ponto do erro.

Códigos de saída: `0` = programa aceito (avisos são
permitidos), `1` = programa com erros ou exemplo divergente, `2` = uso incorreto
ou arquivo ilegível.

| Código | Fase | Regra |
|---|---|---|
| `L1` | léxica | caractere inválido (`@`, `#`, letras acentuadas fora de comentários) |
| `L2` | léxica | número seguido de letras (`30graus`) |
| `L3` | léxica | literal inteiro fora de 64 bits |
| `L4` | léxica | `&&`, `\|\|` ou `!` (o léxico sugere `e`, `ou`, `nao`) |
| `SIN` | sintática | token inesperado; o parser se recupera com o token `error` e relata vários erros por execução |
| `S1` | semântica | variável não declarada |
| `S2` | semântica | variável redeclarada no mesmo escopo (sombreamento em bloco interno é permitido) |
| `S3` | semântica | tipos incompatíveis (inicialização, atribuição, operadores) |
| `S4` | semântica | condição de `se`/`enquanto` que não é `logico` |
| `A1` | semântica (aviso) | variável declarada e nunca lida |

A análise semântica só roda quando não há erros léxicos nem sintáticos.

## Geradores (golex e goyacc)

As especificações estão em [internal/sintatico/lexico.l](internal/sintatico/lexico.l)
(golex) e [internal/sintatico/sintatico.y](internal/sintatico/sintatico.y) (goyacc).
As versões das duas ferramentas estão fixadas no `go.mod` pela diretiva `tool`,
então não há nada para instalar. Depois de alterar uma especificação:

```sh
go generate ./internal/sintatico
```

Isso regenera `lexico.go`, `sintatico.go` e `sintatico.output` (os estados do
autômato LALR). Esses arquivos estão no repositório, então o projeto compila sem
as ferramentas. O parser LALR(1) tem 89 estados e nenhum conflito.

## Programas de exemplo

[exemplos/validos/](exemplos/validos) tem 5 programas aceitos (um deles com
avisos). [exemplos/invalidos/](exemplos/invalidos) tem 7 programas: erros léxicos,
erros sintáticos com recuperação, um bloco sem `}` e um programa para cada regra
semântica. A bateria em [internal/analisador/casos.go](internal/analisador/casos.go)
diz quais diagnósticos (código e linha:coluna) cada arquivo deve produzir. Ela é
usada pelos testes, pelo `analisador testar` e pelo relatório.

O executável também pode ser compilado com `go build -o analisador ./cmd/analisador`.

## Requisitos

| Ferramenta | Para quê | Windows (winget) | Linux (Debian/Ubuntu) |
|---|---|---|---|
| Go (versão estável recente; o `go.mod` pede 1.27.2) | código e testes | `winget install GoLang.Go` | <https://go.dev/dl> |
| Graphviz | figura da árvore sintática | `winget install Graphviz.Graphviz` | `sudo apt install graphviz` |
| LaTeX (pdflatex) | PDF do relatório | `winget install MiKTeX.MiKTeX` | `sudo apt install texlive-latex-extra texlive-lang-portuguese` |

O código do analisador usa só a biblioteca padrão do Go. O golex e o goyacc
são ferramentas de desenvolvimento: aparecem no `go.mod` só por causa da
diretiva `tool` e só são baixadas ao rodar `go generate`. Não é preciso `make`,
`latexmk` nem Perl.

**MiKTeX:** depois de instalar, habilite a instalação automática de pacotes
LaTeX que estiverem faltando (só precisa fazer uma vez). O relatório usa
também `fvextra` e `pmboxdraw`.

```powershell
initexmf --set-config-value=[MPM]AutoInstall=1
```

Se o terminal foi aberto antes da instalação, `dot` e `pdflatex` podem ainda não
estar no `PATH`. O comando de build também procura esses programas nos caminhos
padrão de instalação do Windows.

## Testes

```sh
go vet ./...
go test ./...
```

Os testes são table-driven e cobrem:

- léxico: tokens, posições, Unicode e cada erro léxico;
- parser: precedência, associatividade, erros, recuperação e a gramática do
  `.y` conferida contra as tabelas geradas;
- semântica: cada regra, os escopos e a anotação de tipos;
- os 12 programas de `exemplos/`, com a garantia de que todo arquivo está na
  bateria e de que toda regra é exercitada;
- os códigos de saída da CLI.

O mesmo comando também roda os testes da etapa 2.

## Gerar o relatório em PDF

```sh
go run ./cmd/build pdf etapa3   # → relatorio-etapa3/relatorio.pdf
```

O comando de build:

1. roda `go vet` e `go test` (se algo falhar, o PDF não é gerado);
2. gera em `relatorio-etapa3/gerado/` os trechos do relatório que vêm do
   programa: tokens, GLC lida do `sintatico.y`, regras com as mensagens
   reais, tipagem dos operadores, rastreio do autômato com pilha, estados LALR,
   saídas do analisador, bateria de exemplos e a saída dos testes;
3. exporta a árvore sintática em DOT;
4. desenha a figura com `dot -Tpdf`;
5. roda `pdflatex` duas vezes (a segunda resolve referências e sumário).

Para gerar só os fragmentos e os `.dot`, sem compilar o PDF, use
`go run ./cmd/build gerar etapa3`. Não edite `gerado/` à mão: o texto fica em
[relatorio-etapa3/relatorio.tex](relatorio-etapa3/relatorio.tex). Sem argumento,
o `cmd/build` gera o relatório da etapa 2.

## Estrutura

```
cmd/analisador/         CLI: analisador léxico, sintático e semântico
cmd/build/              gera fragmentos LaTeX, figuras e PDFs (substitui o Makefile)
exemplos/               programas Alex válidos e inválidos (embutidos com go:embed)

internal/sintatico/     lexico.l + sintatico.y → lexico.go + sintatico.go (gerados);
                        tokens, mensagens de erro, GLC lida do .y, rastreio LR
internal/ast/           árvore sintática abstrata, impressão em texto e DOT
internal/semantico/     tabela de símbolos com escopos, tipos e regras S1–S4, A1
internal/analisador/    integra as fases, formata a saída, bateria de exemplos
internal/diagnostico/   posições linha:coluna, erros e avisos
relatorio-etapa3/       relatório (tex, fragmentos, figuras, PDF)

cmd/reconhecedor/, relatorio/ e internal/{alfabeto,lexico,automato,gramatica,
reconhecedor,blocos}/   código e relatório da etapa 2
```
