package main

import (
	"engine5/internal/server"
	"fmt"
	"os"
)

func main() {
	// Docker healthcheck'i: broker başlatmaz, çalışan broker'ı kontrol eder.
	if len(os.Args) > 1 && (os.Args[1] == "--health-check" || os.Args[1] == "-health-check") {
		if err := server.HealthCheck(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	server.Run()
}
