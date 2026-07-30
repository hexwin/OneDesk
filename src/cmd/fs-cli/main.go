package main

import (
	"os"

	"file-server/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
