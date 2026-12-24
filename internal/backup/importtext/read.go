// Package importtext validates and normalizes configuration exports before masking.
package importtext

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Rejection is the reason a file is refused. Its value is the API error code.
type Rejection string

// Reasons to refuse a file.
const (
	Binary   Rejection = "arquivo_binario"
	MikroTik Rejection = "backup_mikrotik"
	Empty    Rejection = "arquivo_vazio"
	TooLarge Rejection = "muito_grande"
)

func (r Rejection) Error() string {
	switch r {
	case MikroTik:
		return "Arquivo .backup do MikroTik. Gere o texto com /export file=nome e envie o arquivo de texto."
	case Empty:
		return "O arquivo está vazio. Confira a exportação."
	case TooLarge:
		return "O arquivo ultrapassa o limite de envio."
	default:
		return "Arquivo binário ou codificação inválida. Envie texto em UTF-8 ou Windows-1252."
	}
}

var terminal = regexp.MustCompile("\x1b" + `\[[0-?]*[ -/]*[@-~]|----[ \t]*More[ \t]*----`)

// Normalize preserves blank lines, indentation and the final newline.
// The caller must also limit the HTTP request body before buffering it.
func Normalize(filename string, data []byte, maxBytes int64) (string, error) {
	if int64(len(data)) > maxBytes {
		return "", TooLarge
	}
	if strings.EqualFold(filepath.Ext(filename), ".backup") {
		return "", MikroTik
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if bytes.IndexByte(data, 0) >= 0 {
		return "", Binary
	}
	if !utf8.Valid(data) {
		for _, b := range data {
			if charmap.Windows1252.DecodeByte(b) == utf8.RuneError {
				return "", Binary
			}
		}
		decoded, err := charmap.Windows1252.NewDecoder().Bytes(data)
		if err != nil {
			return "", Binary
		}
		data = decoded
	}
	s := terminal.ReplaceAllString(string(data), "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return "", Binary
		}
	}
	if strings.TrimSpace(s) == "" {
		return "", Empty
	}
	return s, nil
}
