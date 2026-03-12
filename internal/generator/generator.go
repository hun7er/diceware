package generator

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"unicode"
)

// Config holds the configuration for passphrase generation
type Config struct {
	NumWords   int
	Capitalize bool
	Specials   int
	Digits     int
	Delimiter  string
	Wordlist   string
}

// DefaultConfig returns the default configuration
func DefaultConfig() Config {
	return Config{
		NumWords:   6,
		Capitalize: true,
		Specials:   0,
		Digits:     0,
		Delimiter:  "",
		Wordlist:   "en_eff",
	}
}

// Generate creates a passphrase based on the configuration
func Generate(cfg Config) (string, error) {
	// Load wordlist
	words, err := LoadWordlist(cfg.Wordlist)
	if err != nil {
		return "", fmt.Errorf("loading wordlist: %w", err)
	}

	// Select random words
	selected, err := selectRandomWords(words, cfg.NumWords)
	if err != nil {
		return "", fmt.Errorf("selecting words: %w", err)
	}

	// Apply capitalization
	if cfg.Capitalize {
		for i, word := range selected {
			selected[i] = capitalizeWord(word)
		}
	}

	// Build passphrase with distributed specials and digits
	passphrase, err := buildPassphrase(selected, cfg.Specials, cfg.Digits, cfg.Delimiter)
	if err != nil {
		return "", fmt.Errorf("building passphrase: %w", err)
	}

	return passphrase, nil
}

// secureRandomInt returns a cryptographically secure random integer in [0, max)
func secureRandomInt(max int) (int, error) {
	if max <= 0 {
		return 0, fmt.Errorf("max must be positive")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, fmt.Errorf("crypto/rand failed: %w", err)
	}
	return int(n.Int64()), nil
}

// selectRandomWords picks n random words from the wordlist
func selectRandomWords(words []string, n int) ([]string, error) {
	selected := make([]string, n)
	for i := 0; i < n; i++ {
		idx, err := secureRandomInt(len(words))
		if err != nil {
			return nil, err
		}
		selected[i] = words[idx]
	}
	return selected, nil
}

// capitalizeWord capitalizes the first letter of a word
func capitalizeWord(word string) string {
	if len(word) == 0 {
		return word
	}
	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// generateSpecialChars generates n random special characters
func generateSpecialChars(n int) (string, error) {
	if n <= 0 {
		return "", nil
	}
	specials := "!@#$%^&*()-_=+[]{}|;:,.<>?"
	result := make([]byte, n)
	for i := 0; i < n; i++ {
		idx, err := secureRandomInt(len(specials))
		if err != nil {
			return "", err
		}
		result[i] = specials[idx]
	}
	return string(result), nil
}

// generateDigits generates n random digits
func generateDigits(n int) (string, error) {
	if n <= 0 {
		return "", nil
	}
	digits := "0123456789"
	result := make([]byte, n)
	for i := 0; i < n; i++ {
		idx, err := secureRandomInt(len(digits))
		if err != nil {
			return "", err
		}
		result[i] = digits[idx]
	}
	return string(result), nil
}

// shuffleString randomly shuffles the characters in a string
func shuffleString(s string) (string, error) {
	runes := []rune(s)
	for i := len(runes) - 1; i > 0; i-- {
		j, err := secureRandomInt(i + 1)
		if err != nil {
			return "", err
		}
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes), nil
}

// buildPassphrase constructs the passphrase with randomly distributed specials and digits
func buildPassphrase(words []string, specials, digits int, delimiter string) (string, error) {
	if len(words) == 0 {
		return "", fmt.Errorf("no words provided")
	}

	// If no specials or digits, just join words
	if specials == 0 && digits == 0 {
		return strings.Join(words, delimiter), nil
	}

	// Create pool of characters to insert
	specialChars, err := generateSpecialChars(specials)
	if err != nil {
		return "", err
	}
	digitChars, err := generateDigits(digits)
	if err != nil {
		return "", err
	}
	pool := specialChars + digitChars

	// Shuffle the pool
	shuffledPool, err := shuffleString(pool)
	if err != nil {
		return "", err
	}

	// Randomly assign each character to a position (0 to len(words)-1)
	// Each position is "after word[i]"
	insertions := make(map[int]string)
	for _, char := range shuffledPool {
		pos, err := secureRandomInt(len(words))
		if err != nil {
			return "", err
		}
		insertions[pos] += string(char)
	}

	// Build result: word + insertions[i] + delimiter
	var result strings.Builder
	for i, word := range words {
		result.WriteString(word)
		if chars, ok := insertions[i]; ok {
			result.WriteString(chars)
		}
		if i < len(words)-1 {
			result.WriteString(delimiter)
		}
	}

	return result.String(), nil
}
