package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func usage() {
	fmt.Println("ARA 1664 Archaeology Dating Lab " + versao)
	fmt.Println("Usage: ara1664 [demo|analyze <file.json>|grafico [file.svg]|serve|--version] [--lang en|pt|es]")
}

func main() {
	args := []string{}
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--lang" && i+1 < len(os.Args) {
			i++
			continue
		}
		args = append(args, os.Args[i])
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1664 " + versao)
	case "--help", "-h", "help":
		usage()
	case "demo":
		fmt.Println("ARA 1664 — Archaeology Dating Lab (demo, 2026-12-18)")
		fmt.Println(resultJSON(demoResult()))
	case "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1664 analyze exemplo/input.json")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(resultJSON(res))
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}
