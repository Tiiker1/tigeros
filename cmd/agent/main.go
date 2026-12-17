// Command agent is reserved for the TigerOS node agent.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "tigeros-agent: implementation begins in Phase 4; no agent service is available yet")
	os.Exit(2)
}
