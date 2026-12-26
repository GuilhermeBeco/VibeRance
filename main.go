package main

import (
	"flag"
	"log"
)

func main() {
	trayMode := flag.Bool("tray", false, "start in the system tray (hide the window)")
	flag.Parse()

	cfg, err := LoadConfig()
	if err != nil {
		log.Printf("could not load config: %v (starting with empty)", err)
		cfg = &Config{}
	}
	if err := ApplyWrapperDefaults(cfg); err != nil {
		log.Printf("could not generate enable/disable wrappers: %v", err)
	}
	monitor := NewMonitor(cfg)
	stop := make(chan struct{})
	go monitor.Run(stop)
	defer close(stop)

	ui := NewUI(cfg, monitor)
	ui.Run(*trayMode)
}
