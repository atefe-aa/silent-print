package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/kardianos/service"
)

var logger service.Logger

// Program implements service.Interface
type Program struct {
	server *PrintServer
}

func (p *Program) Start(s service.Service) error {
	err := logger.Info("Starting Print Service...")
	if err != nil {
		return err
	}
	go p.run()
	return nil
}

func (p *Program) run() {
	p.server = NewPrintServer()
	if err := p.server.Start(); err != nil {
		logger.Errorf("Failed to start server: %v", err)
	}
}

func (p *Program) Stop(s service.Service) error {
	logger.Info("Stopping Print Service...")
	if p.server != nil {
		return p.server.Stop()
	}
	return nil
}

func main() {
	// Command line flags
	svcFlag := flag.String("service", "", "Control the system service (install, uninstall, start, stop, restart)")
	flag.Parse()

	// Get executable directory for config path
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	exeDir := filepath.Dir(exePath)

	// Service configuration
	svcConfig := &service.Config{
		Name:        "PrintService",
		DisplayName: "Print Service",
		Description: "Windows Print Service for managing printers and printing HTML content",
		Arguments:   []string{},
		Option: service.KeyValue{
			"StartType": "automatic",
		},
		WorkingDirectory: exeDir,
	}

	prg := &Program{}
	s, err := service.New(prg, svcConfig)
	if err != nil {
		log.Fatal(err)
	}

	logger, err = s.Logger(nil)
	if err != nil {
		log.Fatal(err)
	}

	// Handle service control commands
	if len(*svcFlag) != 0 {
		err := service.Control(s, *svcFlag)
		if err != nil {
			log.Printf("Valid actions: %q\n", service.ControlAction)
			log.Fatal(err)
		}
		fmt.Printf("Service command '%s' executed successfully\n", *svcFlag)
		return
	}

	// Run the service
	err = s.Run()
	if err != nil {
		logger.Error(err)
	}
}
