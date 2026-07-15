package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func hashSHA256(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func main() {
	inPath := flag.String("in", "users.json", "input users json file")
	outPath := flag.String("out", "users_hashed.json", "output file (will be created/overwritten)")
	flag.Parse()

	data, err := os.ReadFile(*inPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input failed: %v\n", err)
		os.Exit(1)
	}

	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		fmt.Fprintf(os.Stderr, "invalid JSON format: %v\n", err)
		os.Exit(1)
	}

	for i := range users {
		// اگر پسورد خالی بود دست نزن
		if users[i].Password == "" {
			continue
		}
		users[i].Password = hashSHA256(users[i].Password)
	}

	out, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal output failed: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(*outPath, out, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write output failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("OK: wrote %d users to %s (input left unchanged: %s)\n", len(users), *outPath, *inPath)
}
