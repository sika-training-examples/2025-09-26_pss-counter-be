package main

import (
	"os"

	"github.com/ondrejsika/counter/cmd"
)

func main() {
	os.Setenv("PORT", "8000")
	os.Setenv("EXTRA_TEXT", "PSS")
	cmd.Execute()
}
