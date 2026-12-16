package main

// CLI do ARA 968: demo, monitorar, grafico, serve, --version.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

const versao = "1.0.0"
const portaPadrao = 9680

func ajuda() {
	fmt.Println("ARA 968 — Oceanos Inteligentes (carta náutica com boias amarelas)")
	fmt.Println("Boias fictícias simuladas e rotuladas. Sem rede.")
	fmt.Println()
	fmt.Println("Uso: ara968 <comando>")
	fmt.Println("  demo                    mar fictício da demo (seed 968, 8 boias)")
	fmt.Println("  monitorar [boias.json]  parâmetros do JSON e/ou flags:")
	fmt.Println("      --seed N --boias N --aquecimento-c N")
	fmt.Println("      --acidificacao-ph N --correnteza N")
	fmt.Println("  grafico [arquivo.svg]   carta náutica SVG (padrão: stdout)")
	fmt.Printf("  serve [--porta N]       carta web em 127.0.0.1:%d\n", portaPadrao)
	fmt.Println("  --version | --help")
}

func executar(args []string) error {
	if len(args) == 0 {
		ajuda()
		return nil
	}
	switch args[0] {
	case "--help", "-h", "ajuda":
		ajuda()
	case "--version", "-V":
		fmt.Println("ara968 " + versao)
	case "demo":
		r, err := monitorar(paramsDemo())
		if err != nil {
			return err
		}
		fmt.Print(r.resumoTexto())
	case "monitorar":
		p := paramsDemo()
		restante := args[1:]
		if len(restante) > 0 && restante[0][0] != '-' {
			dados, err := os.ReadFile(restante[0])
			if err != nil {
				return err
			}
			if err := json.Unmarshal(dados, &p); err != nil {
				return fmt.Errorf("JSON inválido: %w", err)
			}
			restante = restante[1:]
		}
		fs := flag.NewFlagSet("monitorar", flag.ContinueOnError)
		seed := fs.Int("seed", p.Seed, "")
		boias := fs.Int("boias", p.Boias, "")
		aq := fs.Float64("aquecimento-c", p.AquecimentoC, "")
		ac := fs.Float64("acidificacao-ph", p.AcidificacaoPH, "")
		co := fs.Float64("correnteza", p.Correnteza, "")
		if err := fs.Parse(restante); err != nil {
			return err
		}
		p = Params{Seed: *seed, Boias: *boias, AquecimentoC: *aq,
			AcidificacaoPH: *ac, Correnteza: *co}
		r, err := monitorar(p)
		if err != nil {
			return err
		}
		fmt.Print(r.resumoTexto())
	case "grafico":
		svg := graficoSVG()
		if len(args) > 1 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		porta := fs.Int("porta", portaPadrao, "")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return servir(*porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
	return nil
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
