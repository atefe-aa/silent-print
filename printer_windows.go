//go:build windows
// +build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	winspool      = windows.NewLazySystemDLL("winspool.drv")
	enumPrintersW = winspool.NewProc("EnumPrintersW")
)

const (
	PRINTER_ENUM_LOCAL       = 0x00000002
	PRINTER_ENUM_CONNECTIONS = 0x00000004
)

// PRINTER_INFO_2 structure
type PRINTER_INFO_2 struct {
	ServerName         *uint16
	PrinterName        *uint16
	ShareName          *uint16
	PortName           *uint16
	DriverName         *uint16
	Comment            *uint16
	Location           *uint16
	DevMode            uintptr
	SepFile            *uint16
	PrintProcessor     *uint16
	Datatype           *uint16
	Parameters         *uint16
	SecurityDescriptor uintptr
	Attributes         uint32
	Priority           uint32
	DefaultPriority    uint32
	StartTime          uint32
	UntilTime          uint32
	Status             uint32
	Jobs               uint32
	AveragePPM         uint32
}

// ListPrinters returns a list of available printers on Windows
func ListPrinters() ([]PrinterInfo, error) {
	var needed, returned uint32

	// First call to get required buffer size
	enumPrintersW.Call(
		uintptr(PRINTER_ENUM_LOCAL|PRINTER_ENUM_CONNECTIONS),
		0,
		2,
		0,
		0,
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)

	if needed == 0 {
		return []PrinterInfo{}, nil
	}

	buffer := make([]byte, needed)
	ret, _, _ := enumPrintersW.Call(
		uintptr(PRINTER_ENUM_LOCAL|PRINTER_ENUM_CONNECTIONS),
		0,
		2,
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(needed),
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)

	if ret == 0 {
		return nil, fmt.Errorf("EnumPrinters failed")
	}

	printers := make([]PrinterInfo, 0, returned)
	structSize := unsafe.Sizeof(PRINTER_INFO_2{})

	for i := uint32(0); i < returned; i++ {
		info := (*PRINTER_INFO_2)(unsafe.Pointer(&buffer[uintptr(i)*structSize]))

		printerInfo := PrinterInfo{
			Name:       utf16PtrToString(info.PrinterName),
			DriverName: utf16PtrToString(info.DriverName),
			PortName:   utf16PtrToString(info.PortName),
			Status:     getPrinterStatus(info.Status),
		}
		printers = append(printers, printerInfo)
	}

	return printers, nil
}

// utf16PtrToString converts a UTF-16 pointer to a Go string
func utf16PtrToString(ptr *uint16) string {
	if ptr == nil {
		return ""
	}

	var length int
	for p := ptr; *p != 0; p = (*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 2)) {
		length++
	}

	slice := unsafe.Slice(ptr, length)
	return windows.UTF16ToString(slice)
}

// getPrinterStatus converts status code to string
func getPrinterStatus(status uint32) string {
	if status == 0 {
		return "Ready"
	}

	statuses := []string{}
	statusMap := map[uint32]string{
		0x00000001: "Paused",
		0x00000002: "Error",
		0x00000004: "Pending Deletion",
		0x00000008: "Paper Jam",
		0x00000010: "Paper Out",
		0x00000020: "Manual Feed",
		0x00000040: "Paper Problem",
		0x00000080: "Offline",
		0x00000100: "IO Active",
		0x00000200: "Busy",
		0x00000400: "Printing",
		0x00000800: "Output Bin Full",
		0x00001000: "Not Available",
		0x00002000: "Waiting",
		0x00004000: "Processing",
		0x00008000: "Initializing",
		0x00010000: "Warming Up",
		0x00020000: "Toner Low",
		0x00040000: "No Toner",
		0x00080000: "Page Punt",
		0x00100000: "User Intervention",
		0x00200000: "Out of Memory",
		0x00400000: "Door Open",
		0x00800000: "Server Unknown",
		0x01000000: "Power Save",
	}

	for code, name := range statusMap {
		if status&code != 0 {
			statuses = append(statuses, name)
		}
	}

	if len(statuses) == 0 {
		return "Unknown"
	}
	return strings.Join(statuses, ", ")
}

// PrintHTML prints HTML content to a specific printer
func PrintHTML(printerName, htmlContent, paperSize string) error {
	return PrintHTMLAdvanced(printerName, htmlContent, paperSize)
}

// PrintHTMLAdvanced uses a more robust printing method
func PrintHTMLAdvanced(printerName, htmlContent, paperSize string) error {
	// Create temp file
	tempDir := os.TempDir()
	htmlFile := filepath.Join(tempDir, fmt.Sprintf("print_%d.html", os.Getpid()))

	size, ok := PaperSizes[paperSize]
	if !ok {
		size = PaperSizes["A4"]
	}

	if err := os.WriteFile(htmlFile, []byte(htmlContent), 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	defer os.Remove(htmlFile)

	// Escape single quotes in printer name for PowerShell safety
	safePrinter := strings.ReplaceAll(printerName, "'", "''")
	safeFile := filepath.ToSlash(htmlFile)

	psScript := `
$htmlFile  = '` + safeFile + `'
$printer   = '` + safePrinter + `'

# Verify the printer exists before attempting to print
$found = Get-Printer -Name $printer -ErrorAction SilentlyContinue
if ($null -eq $found) {
    Write-Error "Printer not found: $printer"
    exit 1
}

try {
    # Create Internet Explorer COM object
    $ie = New-Object -ComObject InternetExplorer.Application
    $ie.Visible = $false
    $ie.Silent = $true
    
    # Navigate to the HTML file
    $ie.Navigate($htmlFile)
    
    # Wait for the page to fully load
    while ($ie.Busy) {
        Start-Sleep -Milliseconds 100
    }
    
    # Additional wait for rendering
    Start-Sleep -Milliseconds 500
    
    # Print without prompting user
    # 6 = OLECMDID_PRINT, 2 = OLECMDEXECOPT_DONTPROMPTUSER
    $ie.ExecWB(6, 2)
    
    Write-Host "Print command sent successfully"
    
    # Give it time to send to printer
    Start-Sleep -Seconds 3
    
    # Clean up
    $ie.Quit()
    [System.Runtime.Interopservices.Marshal]::ReleaseComObject($ie) | Out-Null
    
    exit 0
} catch {
    Write-Error "Print failed: $_"
    exit 1
}
`

	cmd := exec.Command("powershell",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-Command", psScript,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("print failed: %w, output: %s", err, string(output))
	}

	return nil
}
