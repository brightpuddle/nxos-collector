// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Cisco Systems, Inc. and their affiliates

// gen_python generates nxos_collector.py from commands.yaml and a Python
// script template. Invoked via go:generate in pkg/commands.
//
// Usage: gen_python -commands <path> -output <path>
package main

import (
	_ "embed"
	"flag"
	"log"
	"os"
	"text/template"

	"gopkg.in/yaml.v3"
)

//go:embed nxos_collector.py.tmpl
var scriptTmpl string

type Command struct {
	Name    string `yaml:"name"`
	Command string `yaml:"command"`
}

func main() {
	commandsPath := flag.String("commands", "commands.yaml", "path to commands.yaml")
	outputPath := flag.String("output", "../../nxos_collector.py", "path to write generated script")
	flag.Parse()

	raw, err := os.ReadFile(*commandsPath)
	if err != nil {
		log.Fatalf("read %s: %v", *commandsPath, err)
	}

	var cmds []Command
	if err := yaml.Unmarshal(raw, &cmds); err != nil {
		log.Fatalf("parse commands.yaml: %v", err)
	}

	tmpl, err := template.New("script").Parse(scriptTmpl)
	if err != nil {
		log.Fatalf("parse template: %v", err)
	}

	out, err := os.Create(*outputPath)
	if err != nil {
		log.Fatalf("create %s: %v", *outputPath, err)
	}
	defer out.Close()

	if err := tmpl.Execute(out, cmds); err != nil {
		log.Fatalf("render template: %v", err)
	}

	log.Printf("generated %s", *outputPath)
}
