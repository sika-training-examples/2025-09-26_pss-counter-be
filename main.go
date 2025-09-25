package main

import (
	"os"

	"github.com/ondrejsika/counter/cmd"
)

func main() {
	os.Setenv("EXTRA_TEXT", "PSS")
	cmd.Execute()
}
