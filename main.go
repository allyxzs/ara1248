package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1248 — Supplier Assistant (demo, 2026-12-17)",
		"pt": "ARA 1248 — Assistente de Fornecedores (demo, 2026-12-17)",
		"es": "ARA 1248 — Asistente de Proveedores (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, o := range s.Orders {
		fmt.Printf("- %-18s %-22s %-14s stock %g  reorder %g  order %g units  est. %.2f  order-by +%dd\n",
			o.Supplier, o.Name, o.Status, o.Stock, o.ReorderPoint, o.SuggestedQty, o.EstimatedCost, o.OrderByInDays)
	}
	fmt.Printf("%d items · %d in queue (%d urgent, %d due soon, %d recurring) · estimated total %.2f · %d supplier drafts (not sent)\n",
		s.Count, len(s.Orders), s.Urgent, s.DueSoon, s.RecurringDue, s.EstimatedCost, len(s.Drafts))
	for _, d := range s.Drafts {
		fmt.Printf("\n--- draft for %s (%d lines, est. %.2f) ---\n%s\n", d.Supplier, d.Lines, d.EstimatedCost, d.Message)
	}
}

type planRequest struct {
	Lang  string `json:"lang"`
	Items []Item `json:"items"`
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1248 1.0.0")
	case "demo":
		s, err := Plan(DemoItems(), lang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "plan", "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1248 plan exemplo/fornecedores.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req planRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if req.Lang == "" {
			req.Lang = lang
		}
		s, err := Plan(req.Items, req.Lang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoItems())), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
