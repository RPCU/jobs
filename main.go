package main

import (
	"os"

	"github.com/RPCU/jobs/cmd"
)

func main() {
	os.Exit(cmd.Execute(os.Args[1:]))
}
