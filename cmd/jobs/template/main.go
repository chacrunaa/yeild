package main

import (
	"template-service/internal/jobs"
	"os"
)

func main() {
	os.Exit(jobs.RunTemplate())
}
