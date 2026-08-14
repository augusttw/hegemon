package main

import (
	"flag"
	"fmt"
	"hegemon/internal/app"
	"hegemon/internal/sim"
	"hegemon/internal/tui"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {
	headlessFlag := flag.Bool("headless", false, "Run automated headless multi-decade simulation benchmark")
	yearsFlag := flag.Int("years", 100, "Number of years to simulate in headless benchmark mode")
	seedFlag := flag.Uint64("seed", 424242, "Deterministic PRNG seed")
	flag.Parse()

	// 1. Headless Simulation Mode
	if *headlessFlag {
		if err := sim.RunHeadless(*yearsFlag, *seedFlag); err != nil {
			fmt.Fprintf(os.Stderr, "Headless simulation error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// 2. Interactive Terminal UI Mode (Bubble Tea v2)
	application, err := app.NewApp()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Initialization error: %v\n", err)
		os.Exit(1)
	}

	model := tui.NewModel(application)
	program := tea.NewProgram(model)

	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Terminal runtime error: %v\n", err)
		os.Exit(1)
	}
}
