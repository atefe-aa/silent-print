//go:build !windows
// +build !windows

package main

import (
	"fmt"
)

// ListPrinters returns a list of available printers (stub for non-Windows)
func ListPrinters() ([]PrinterInfo, error) {
	// Return mock data for development on Linux
	return []PrinterInfo{
		{
			Name:       "Mock Printer 1",
			DriverName: "Mock Driver",
			PortName:   "USB001",
			Status:     "Ready",
			IsDefault:  true,
		},
		{
			Name:       "Mock Printer 2",
			DriverName: "Mock Driver",
			PortName:   "USB002",
			Status:     "Ready",
			IsDefault:  false,
		},
	}, nil
}

// PrintHTML prints HTML content (stub for non-Windows)
func PrintHTML(printerName, htmlContent, paperSize string) error {
	return fmt.Errorf("printing is only supported on Windows")
}

// PrintHTMLAdvanced prints HTML content (stub for non-Windows)
func PrintHTMLAdvanced(printerName, htmlContent, paperSize string) error {
	return fmt.Errorf("printing is only supported on Windows")
}