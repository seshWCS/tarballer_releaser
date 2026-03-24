package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

// demoTree simulates a be-srv directory structure for testing.
var demoTree = map[string]string{
	"/README.md": `# Demo Project

This is a sample project served by the built-in demo file server.
It simulates a Beagle repository for testing the Tarballer/Releaser.

## Structure

- src/  — source code
- docs/ — documentation
`,
	"/Makefile": `all: build

build:
	gcc -o main src/main.c src/util.c

clean:
	rm -f main

.PHONY: all build clean
`,
	"/src/main.c": `#include <stdio.h>
#include "util.h"

int main(int argc, char **argv) {
    printf("Hello from demo project v%s\n", VERSION);
    int result = add(40, 2);
    printf("40 + 2 = %d\n", result);
    return 0;
}
`,
	"/src/util.h": `#ifndef UTIL_H
#define UTIL_H

#define VERSION "1.0.0"

int add(int a, int b);
int multiply(int a, int b);

#endif
`,
	"/src/util.c": `#include "util.h"

int add(int a, int b) {
    return a + b;
}

int multiply(int a, int b) {
    return a * b;
}
`,
	"/docs/guide.md": `# User Guide

## Building

Run ` + "`make build`" + ` to compile the project.

## Running

Execute ` + "`./main`" + ` after building.
`,
	"/docs/api.md": `# API Reference

## Functions

### add(a, b)
Returns the sum of a and b.

### multiply(a, b)
Returns the product of a and b.
`,
	"/.gitignore": `*.o
main
*.swp
`,
}

// demoDirs returns directory listing for a given path.
func demoDirs(dirPath string) string {
	if !strings.HasSuffix(dirPath, "/") {
		dirPath += "/"
	}

	seen := make(map[string]bool)
	var entries []string

	for filePath := range demoTree {
		if !strings.HasPrefix(filePath, dirPath) && dirPath != "/" {
			continue
		}

		rel := strings.TrimPrefix(filePath, dirPath)
		if dirPath == "/" {
			rel = strings.TrimPrefix(filePath, "/")
		}
		if rel == "" {
			continue
		}

		// If there's a slash, it's a subdirectory — take only the first component
		if idx := strings.Index(rel, "/"); idx != -1 {
			dirName := rel[:idx+1]
			if !seen[dirName] {
				seen[dirName] = true
				entries = append(entries, dirName)
			}
		} else {
			if !seen[rel] {
				seen[rel] = true
				entries = append(entries, rel)
			}
		}
	}

	return strings.Join(entries, "\n") + "\n"
}

func startDemoServer(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path

		// Directory listing
		if strings.HasSuffix(p, "/") {
			listing := demoDirs(p)
			if listing == "\n" {
				http.Error(w, "not found", 404)
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, listing)
			return
		}

		// File content
		content, ok := demoTree[p]
		if !ok {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(content)))
		fmt.Fprint(w, content)
	})

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("demo server: %v", err)
	}
}
