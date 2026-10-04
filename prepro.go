package main

import (
	"regexp"
	"strings"
)

// PrePro representa a etapa de pré-processamento, executada antes
// da análise léxica. Trata comentários inline e a resolução de
// constantes ("define"), ambos via substituição textual.
type PrePro struct{}

var commentRegex = regexp.MustCompile(`//[^\n]*`)

// defineRegex captura "define NOME = VALOR" até o fim da linha.
// O valor é resolvido por substituição direta: o símbolo NOME
// desaparece completamente antes da etapa léxica.
var defineRegex = regexp.MustCompile(`\bdefine\b[ \t]+([A-Za-z_][A-Za-z0-9_]*)[ \t]*=[ \t]*([^\n]*)`)

// Filter remove comentários (//...) e resolve constantes (define ...),
// preservando as quebras de linha em ambos os casos.
func (PrePro) Filter(code string) string {
	code = commentRegex.ReplaceAllString(code, "")
	code = resolveConstants(code)
	return code
}

// resolveConstants processa cada "define NOME = VALOR" encontrado:
// remove a declaração do código (mantendo a quebra de linha) e
// substitui, por substituição direta, todas as ocorrências de NOME
// pelo texto de VALOR no restante do código.
func resolveConstants(code string) string {
	for {
		loc := defineRegex.FindStringSubmatchIndex(code)
		if loc == nil {
			break
		}

		name := code[loc[2]:loc[3]]
		value := strings.TrimSpace(code[loc[4]:loc[5]])

		// Remove a declaração em si, preservando o "\n" que vem depois.
		code = code[:loc[0]] + code[loc[1]:]

		// "$" tem significado especial em ReplaceAllString; escapamos por segurança.
		safeValue := strings.ReplaceAll(value, "$", "$$")

		nameRegex := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
		code = nameRegex.ReplaceAllString(code, safeValue)
	}
	return code
}
