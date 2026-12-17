// Command cli is reserved for the TigerOS administrative CLI.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "tigeros-cli: implementation is planned for a later phase; no CLI is available yet")
	os.Exit(2)
}
