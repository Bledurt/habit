// Command habit is a pretty little habit tracker for your terminal.
package main

import (
	"os"

	"github.com/Bledurt/habit/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
