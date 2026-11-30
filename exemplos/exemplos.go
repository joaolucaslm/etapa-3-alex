// Pacote exemplos embute os programas de exemplo da linguagem Alex, para que
// os testes, o comando "analisador testar" e o gerador do relatório usem os
// mesmos arquivos, qualquer que seja o diretório de trabalho.
//
// Os arquivos também podem ser analisados diretamente:
//
//	go run ./cmd/analisador exemplos/validos/01_termostato.alex
package exemplos

import "embed"

// Arquivos contém validos/*.alex e invalidos/*.alex.
//
//go:embed validos/*.alex invalidos/*.alex
var Arquivos embed.FS
