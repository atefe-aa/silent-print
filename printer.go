package main

// PaperSize represents paper dimensions
type PaperSize struct {
	Name   string
	Width  int // in mm
	Height int // in mm
}

// Common paper sizes
var PaperSizes = map[string]PaperSize{
	"A3":     {Name: "A3", Width: 297, Height: 420},
	"A4":     {Name: "A4", Width: 210, Height: 297},
	"A5":     {Name: "A5", Width: 148, Height: 210},
	"A6":     {Name: "A6", Width: 105, Height: 148},
	"Letter": {Name: "Letter", Width: 216, Height: 279},
	"Legal":  {Name: "Legal", Width: 216, Height: 356},
}

// PrinterInfo contains printer information
type PrinterInfo struct {
	Name       string `json:"name"`
	DriverName string `json:"driver_name"`
	PortName   string `json:"port_name"`
	Status     string `json:"status"`
	IsDefault  bool   `json:"is_default"`
}