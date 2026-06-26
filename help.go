package main

import (
	"fmt"
	"io"
)

func printHelp(w io.Writer) {
	fmt.Fprint(w, `mws is a small CLI for profile management.

Usage:
  ./mws profile create --name=<name> --user=<user> --project=<project>
  ./mws profile get --name=<name>
  ./mws profile list
  ./mws profile delete --name=<name>
  ./mws help

Commands:
  profile create   Create or overwrite a profile YAML file in the current directory
  profile get      Print one profile by name
  profile list     List profile names from YAML files in the current directory
  profile delete   Delete one profile by name
  help             Show this help message

Examples:
  ./mws profile create --name=test --user=example --project=new-project
  ./mws profile get --name=test
  ./mws profile list
  ./mws profile delete --name=test
`)
}
