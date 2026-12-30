// Command keygen prints one base64-encoded 32-byte application data key for
// DATA_ENCRYPTION_KEY. It does not write to disk or alter any configuration.
package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		fmt.Fprintln(os.Stderr, "keygen: secure random source unavailable")
		os.Exit(1)
	}
	fmt.Println(base64.StdEncoding.EncodeToString(key))
}
