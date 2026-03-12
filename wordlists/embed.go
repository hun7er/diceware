package wordlists

import "embed"

//go:embed en_eff.txt en_orig.txt
var FS embed.FS

// Available maps wordlist names to their filenames
var Available = map[string]string{
	"en_eff":  "en_eff.txt",
	"en_orig": "en_orig.txt",
}

// DefaultWordlist is the default wordlist to use
const DefaultWordlist = "en_eff"
