package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}

	switch args[0] {
	case "help", "--help", "-h":
		printHelp(stdout)
		return 0
	case "profile":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "error: missing profile command")
			fmt.Fprintln(stderr, "run: ./mws help")
			return 1
		}
		return runProfile(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "error: unknown command %q\n", args[0])
		fmt.Fprintln(stderr, "run: ./mws help")
		return 1
	}
}

func runProfile(args []string, stdout, stderr io.Writer) int {
	switch args[0] {
	case "create":
		return profileCreate(args[1:], stdout, stderr)
	case "get":
		return profileGet(args[1:], stdout, stderr)
	case "list":
		return profileList(args[1:], stdout, stderr)
	case "delete":
		return profileDelete(args[1:], stdout, stderr)
	case "help", "--help", "-h":
		printHelp(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "error: unknown profile command %q\n", args[0])
		fmt.Fprintln(stderr, "run: ./mws help")
		return 1
	}
}

func profileCreate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile create", flag.ContinueOnError)
	fs.SetOutput(stderr)

	name := fs.String("name", "", "profile name")
	user := fs.String("user", "", "user name")
	project := fs.String("project", "", "project name")

	if err := fs.Parse(args); err != nil {
		return 1
	}
	if err := validateRequired("name", *name); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := validateRequired("user", *user); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := validateRequired("project", *project); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := validateProfileName(*name); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	profile := Profile{User: *user, Project: *project}
	path := profilePath(*name)
	if err := writeProfile(path, profile); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	fmt.Fprintf(stdout, "profile %q created in %s\n", *name, path)
	return 0
}

func profileGet(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile get", flag.ContinueOnError)
	fs.SetOutput(stderr)

	name := fs.String("name", "", "profile name")

	if err := fs.Parse(args); err != nil {
		return 1
	}
	if err := validateRequired("name", *name); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := validateProfileName(*name); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	path, err := findProfilePath(*name)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	profile, err := readProfile(path)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	fmt.Fprintf(stdout, "name: %s\nuser: %s\nproject: %s\n", *name, profile.User, profile.Project)
	return 0
}

func profileList(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile list", flag.ContinueOnError)
	fs.SetOutput(stderr)

	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "error: profile list does not accept positional arguments")
		return 1
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	profiles := make([]string, 0)
	seen := make(map[string]struct{})
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filename := entry.Name()
		var name string
		switch {
		case strings.HasSuffix(filename, ".yaml"):
			name = strings.TrimSuffix(filename, ".yaml")
		case strings.HasSuffix(filename, ".yml"):
			name = strings.TrimSuffix(filename, ".yml")
		default:
			continue
		}

		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		profiles = append(profiles, name)
	}

	sort.Strings(profiles)
	if len(profiles) == 0 {
		fmt.Fprintln(stdout, "no profiles found")
		return 0
	}

	for _, name := range profiles {
		fmt.Fprintln(stdout, name)
	}
	return 0
}

func profileDelete(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile delete", flag.ContinueOnError)
	fs.SetOutput(stderr)

	name := fs.String("name", "", "profile name")

	if err := fs.Parse(args); err != nil {
		return 1
	}
	if err := validateRequired("name", *name); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := validateProfileName(*name); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	path, err := findProfilePath(*name)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := os.Remove(path); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	fmt.Fprintf(stdout, "profile %q deleted\n", *name)
	return 0
}
