package main

// main.go — CLI: demo | guide <file.json> | grafico [file] | serve | --version
import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	lang := "en"
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1888 1.0.0")
	case "demo":
		fmt.Println(DemoSummary(lang))
	case "guide":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1888 guide <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in GuideInput
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if in.Lang == "" {
			in.Lang = lang
		}
		res, err := Guide(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		svg := GraficoSVG(DemoAnalysis().Chart, "ARA 1888 Tipping and Etiquette Guide")
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s (demo|guide|grafico|serve|--version)\n", cmd)
		os.Exit(2)
	}
}
