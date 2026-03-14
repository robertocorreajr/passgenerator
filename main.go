package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	keyType := flag.String("type", "apikey", "Key type: apikey or hex")
	prefix := flag.String("prefix", "sk_live_", "Prefix for apikey type")
	nBytes := flag.Int("bytes", 32, "Number of random bytes")
	flag.Parse()

	var result string
	var err error

	switch *keyType {
	case "apikey":
		result, err = GenerateAPIKey(*prefix, *nBytes)
	case "hex":
		result, err = GenerateHex(*nBytes)
	default:
		fmt.Fprintf(os.Stderr, "invalid -type %q: must be \"apikey\" or \"hex\"\n", *keyType)
		flag.Usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}
