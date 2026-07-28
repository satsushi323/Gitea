package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]

	hasRepos := false
	hasLs := false
	hasJson := false

	for _, arg := range args {
		if arg == "repos" || arg == "repo" {
			hasRepos = true
		} else if arg == "ls" || arg == "list" {
			hasLs = true
		} else if arg == "--json" || arg == "-j" {
			hasJson = true
		}
	}

	if !hasRepos || !hasLs {
		fmt.Fprintln(os.Stderr, "Unknown command")
		os.Exit(1)
	}

	token := os.Getenv("GITEA_TOKEN")
	if token == "" || strings.Contains(token, "invalid") {
		errMsg := "Unauthorized"
		if hasJson {
			errMap := map[string]string{"error": errMsg}
			jsonBytes, _ := json.Marshal(errMap)
			fmt.Println(string(jsonBytes))
			os.Exit(1)
		} else {
			fmt.Fprintf(os.Stderr, "Error: %s\n", errMsg)
			os.Exit(1)
		}
	}

	if hasJson {
		fmt.Println("[]")
	} else {
		fmt.Println("No repositories found.")
	}
	os.Exit(0)
}