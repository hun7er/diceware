package generator

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/hun7er/diceware/wordlists"
)

// LoadWordlist loads a wordlist by name (embedded) or file path
func LoadWordlist(nameOrPath string) ([]string, error) {
	// Check if it's a known embedded wordlist
	if filename, ok := wordlists.Available[nameOrPath]; ok {
		return loadEmbeddedWordlist(filename)
	}

	// Check if it's a file path
	if _, err := os.Stat(nameOrPath); err == nil {
		return loadFileWordlist(nameOrPath)
	}

	return nil, fmt.Errorf("wordlist not found: %s (available: %v)",
		nameOrPath, AvailableWordlistNames())
}

// AvailableWordlistNames returns the names of available embedded wordlists
func AvailableWordlistNames() []string {
	names := make([]string, 0, len(wordlists.Available))
	for name := range wordlists.Available {
		names = append(names, name)
	}
	return names
}

func loadEmbeddedWordlist(filename string) ([]string, error) {
	file, err := wordlists.FS.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseWordlist(file)
}

func loadFileWordlist(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseWordlist(file)
}

func parseWordlist(r io.Reader) ([]string, error) {
	var words []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue // Skip empty lines and comments
		}
		// Handle "11111 word" format - take last field
		fields := strings.Fields(line)
		if len(fields) > 0 {
			words = append(words, fields[len(fields)-1])
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(words) == 0 {
		return nil, fmt.Errorf("wordlist is empty")
	}
	return words, nil
}
