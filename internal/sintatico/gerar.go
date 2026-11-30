// Pacote sintatico contém os analisadores léxico e sintático da linguagem
// Alex, gerados por ferramentas a partir de arquivos de especificação:
//
//	lexico.l     → lexico.go     (golex: AFD do analisador léxico)
//	sintatico.y  → sintatico.go  (goyacc: parser LALR(1) com pilha)
//	               sintatico.output (estados e ações do autômato LALR)
//
// Os arquivos gerados fazem parte do repositório, então o projeto compila sem
// as ferramentas. Para gerar de novo, depois de alterar uma especificação:
//
//	go generate ./internal/sintatico
//
// As versões do golex e do goyacc estão fixadas no go.mod (diretiva tool) e
// são baixadas automaticamente pelo "go tool"; não há instalação manual.
package sintatico

//go:generate go tool golex -o lexico.go lexico.l
//go:generate go tool goyacc -o sintatico.go -v sintatico.output sintatico.y
