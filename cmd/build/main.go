// Comando build: gera o relatório em PDF (substitui um Makefile).
//
// Uso (sempre a partir da raiz do projeto):
//
//	go run ./cmd/build gerar   # go vet/go test + fragmentos LaTeX e .dot
//	go run ./cmd/build pdf     # tudo acima + figura (dot) + PDF (pdflatex 2x)
//
// Tudo o que vem do programa (tabelas, gramática, exemplos, traços, saída dos
// testes) é gerado em relatorio/gerado/, e o .tex apenas inclui esses
// arquivos. Assim o relatório fica sempre consistente com o código.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Diretórios do relatório.
const dirRelatorio = "relatorio"

var (
	dirGerado  = filepath.Join(dirRelatorio, "gerado")
	dirFiguras = filepath.Join(dirRelatorio, "figuras")
)

// figura é um arquivo DOT gerado e o PDF desenhado a partir dele.
type figura struct {
	nome     string // sem extensão, dentro de figuras/
	conteudo string
}

func main() {
	prepararConsole()
	args := os.Args[1:]
	if len(args) != 1 || (args[0] != "gerar" && args[0] != "pdf") {
		fmt.Fprintln(os.Stderr, "uso: go run ./cmd/build gerar|pdf")
		os.Exit(2)
	}
	if err := executar(args[0]); err != nil {
		fmt.Fprintln(os.Stderr, "\nERRO:", err)
		os.Exit(1)
	}
}

func executar(alvo string) error {
	if _, err := os.Stat(filepath.Join(dirRelatorio, "relatorio.tex")); err != nil {
		return fmt.Errorf("execute a partir da raiz do projeto (não encontrei %s/relatorio.tex)", dirRelatorio)
	}
	for _, d := range []string{dirGerado, dirFiguras} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}

	etapa("1/5 Verificando o código (go vet e go test)")
	if err := gerarSaidaDosTestes(); err != nil {
		return err
	}

	etapa("2/5 Gerando fragmentos LaTeX a partir do programa")
	if err := gerarFragmentos(); err != nil {
		return err
	}

	etapa("3/5 Gerando os diagramas em Graphviz DOT")
	figuras, err := gerarFiguras()
	if err != nil {
		return err
	}
	for _, f := range figuras {
		arquivo := filepath.Join(dirFiguras, f.nome+".dot")
		if err := os.WriteFile(arquivo, []byte(f.conteudo), 0o644); err != nil {
			return err
		}
		fmt.Println("   ", arquivo)
	}

	if alvo == "gerar" {
		fmt.Println("\nFragmentos gerados. Use 'go run ./cmd/build pdf' para gerar o PDF.")
		return nil
	}

	etapa("4/5 Desenhando as figuras (dot -Tpdf)")
	dot, err := localizar("dot", caminhosGraphviz()...)
	if err != nil {
		return err
	}
	for _, f := range figuras {
		origem := filepath.Join(dirFiguras, f.nome+".dot")
		destino := filepath.Join(dirFiguras, f.nome+".pdf")
		if _, err := rodar("", dot, "-Tpdf", origem, "-o", destino); err != nil {
			return err
		}
		fmt.Println("   ", destino)
	}

	etapa("5/5 Compilando o relatório (pdflatex, até as referências estabilizarem)")
	pdflatex, err := localizar("pdflatex", caminhosMiKTeX()...)
	if err != nil {
		return err
	}
	// A segunda passada resolve sumário e referências; se a numeração das
	// páginas mudar nela, o LaTeX pede mais uma (no máximo 3 no total).
	for passada := 1; passada <= 3; passada++ {
		fmt.Printf("    passada %d...\n", passada)
		saida, err := rodar(dirRelatorio, pdflatex,
			"-interaction=nonstopmode", "-halt-on-error", "-file-line-error", "relatorio.tex")
		if err != nil {
			return fmt.Errorf("pdflatex falhou; veja %s/relatorio.log\n%w", dirRelatorio, err)
		}
		if passada >= 2 && !strings.Contains(saida, "Rerun to get") {
			break
		}
	}
	fmt.Printf("\nPronto: %s\n", filepath.Join(dirRelatorio, "relatorio.pdf"))
	return nil
}

// verificarCodigo roda go vet e go test e grava as saídas em go_test.txt.
// Se algo falhar, o PDF não é gerado.
func verificarCodigo() error {
	var log strings.Builder

	saida, err := rodar("", "go", "vet", "./...")
	if err != nil {
		return fmt.Errorf("go vet encontrou problemas:\n%s", saida)
	}
	if strings.TrimSpace(saida) == "" {
		saida = "(nenhum problema encontrado)\n"
	}
	log.WriteString("$ go vet ./...\n" + saida + "\n")

	saida, err = rodar("", "go", "test", "-count=1", "./...")
	if err != nil {
		return fmt.Errorf("go test falhou:\n%s", saida)
	}
	log.WriteString("$ go test -count=1 ./...\n" + saida)
	if err := escrever("go_test.txt", log.String()); err != nil {
		return err
	}
	fmt.Print(indentar(saida))
	return nil
}

// rodar executa um programa e devolve stdout+stderr.
func rodar(dir, programa string, args ...string) (string, error) {
	cmd := exec.Command(programa, args...)
	cmd.Dir = dir
	var saida bytes.Buffer
	cmd.Stdout = &saida
	cmd.Stderr = &saida
	err := cmd.Run()
	texto := strings.ReplaceAll(saida.String(), "\r\n", "\n")
	if err != nil {
		return texto, fmt.Errorf("%s: %w\n%s", filepath.Base(programa), err, ultimasLinhas(texto, 25))
	}
	return texto, nil
}

// localizar procura o programa no PATH e, se não achar, nos caminhos padrão de
// instalação no Windows (útil logo após instalar, antes de reabrir o terminal).
func localizar(nome string, candidatos ...string) (string, error) {
	if caminho, err := exec.LookPath(nome); err == nil {
		return caminho, nil
	}
	for _, c := range candidatos {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("programa %q não encontrado; instale-o conforme o README", nome)
}

func caminhosMiKTeX() []string {
	return []string{
		filepath.Join(os.Getenv("LOCALAPPDATA"), `Programs\MiKTeX\miktex\bin\x64\pdflatex.exe`),
		`C:\Program Files\MiKTeX\miktex\bin\x64\pdflatex.exe`,
	}
}

func caminhosGraphviz() []string {
	return []string{`C:\Program Files\Graphviz\bin\dot.exe`}
}

func escrever(nome, conteudo string) error {
	caminho := filepath.Join(dirGerado, nome)
	fmt.Println("   ", caminho)
	return os.WriteFile(caminho, []byte(conteudo), 0o644)
}

func etapa(texto string) { fmt.Println("==>", texto) }

func indentar(texto string) string {
	var b strings.Builder
	for _, linha := range strings.Split(strings.TrimRight(texto, "\n"), "\n") {
		b.WriteString("    " + linha + "\n")
	}
	return b.String()
}

func ultimasLinhas(texto string, n int) string {
	linhas := strings.Split(strings.TrimRight(texto, "\n"), "\n")
	if len(linhas) > n {
		linhas = linhas[len(linhas)-n:]
	}
	return strings.Join(linhas, "\n")
}
