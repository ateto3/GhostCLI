// internal/fuzzer/wordlist.go
package fuzzer

import (
	"bufio"
	"os"
	"strings"
)

// LoadWordlist lee un archivo y devuelve las líneas no vacías como slice de strings.
func LoadWordlist(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") { // ignora comentarios
			words = append(words, line)
		}
	}
	return words, scanner.Err()
}
