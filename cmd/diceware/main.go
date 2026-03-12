package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/hun7er/diceware/internal/generator"
	"github.com/hun7er/diceware/wordlists"
)

func main() {
	// Define flags
	numWords := flag.Int("n", 6, "Number of words in passphrase")
	flag.IntVar(numWords, "num", 6, "Number of words in passphrase")

	caps := flag.Bool("c", true, "Capitalize words")
	flag.BoolVar(caps, "caps", true, "Capitalize words")

	noCaps := flag.Bool("no-caps", false, "Don't capitalize words")

	specials := flag.Int("s", 0, "Number of special characters to insert")
	flag.IntVar(specials, "specials", 0, "Number of special characters to insert")

	digits := flag.Int("D", 0, "Number of digits to insert")
	flag.IntVar(digits, "digits", 0, "Number of digits to insert")

	delimiter := flag.String("d", "", "Word delimiter")
	flag.StringVar(delimiter, "delimiter", "", "Word delimiter")

	wordlist := flag.String("w", wordlists.DefaultWordlist, "Wordlist name or path to custom file")
	flag.StringVar(wordlist, "wordlist", wordlists.DefaultWordlist, "Wordlist name or path")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [custom-wordlist-file]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Generate secure diceware passphrases.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  -n, --num NUM         Number of words (default: 6)\n")
		fmt.Fprintf(os.Stderr, "  -c, --caps            Capitalize words (default: true)\n")
		fmt.Fprintf(os.Stderr, "  --no-caps             Don't capitalize words\n")
		fmt.Fprintf(os.Stderr, "  -s, --specials NUM    Insert N special characters\n")
		fmt.Fprintf(os.Stderr, "  -D, --digits NUM      Insert N random digits\n")
		fmt.Fprintf(os.Stderr, "  -d, --delimiter STR   Word delimiter\n")
		fmt.Fprintf(os.Stderr, "  -w, --wordlist NAME   Wordlist: %s, or file path\n",
			strings.Join(generator.AvailableWordlistNames(), ", "))
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s                       # 6 capitalized words\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -n 8 -d '-'           # 8 words with hyphen delimiter\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -s 2 -D 3             # 6 words + 2 specials + 3 digits\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -w en_orig            # Use original diceware wordlist\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s ./my-wordlist.txt     # Use custom wordlist file\n", os.Args[0])
	}

	flag.Parse()

	// Handle positional argument for custom wordlist
	if flag.NArg() > 0 {
		*wordlist = flag.Arg(0)
	}

	// Validate inputs
	if *numWords <= 0 {
		fmt.Fprintf(os.Stderr, "Error: number of words must be positive\n")
		os.Exit(1)
	}
	if *specials < 0 {
		fmt.Fprintf(os.Stderr, "Error: specials cannot be negative\n")
		os.Exit(1)
	}
	if *digits < 0 {
		fmt.Fprintf(os.Stderr, "Error: digits cannot be negative\n")
		os.Exit(1)
	}

	// Resolve caps (--no-caps overrides -c)
	capitalize := *caps && !*noCaps

	// Create config
	cfg := generator.Config{
		NumWords:   *numWords,
		Capitalize: capitalize,
		Specials:   *specials,
		Digits:     *digits,
		Delimiter:  *delimiter,
		Wordlist:   *wordlist,
	}

	// Generate passphrase
	passphrase, err := generator.Generate(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(passphrase)
}
