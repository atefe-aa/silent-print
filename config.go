package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// Config holds the application configuration
type Config struct {
	mu              sync.RWMutex
	Port            int               `json:"port"`
	PrinterMappings map[string]string `json:"printer_mappings"` // size -> printer name
	configPath      string
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		Port:            8123,
		PrinterMappings: make(map[string]string),
	}
}

// getConfigPath returns the path to the config file
func getConfigPath() string {
	exePath, err := os.Executable()
	if err != nil {
		return "config.json"
	}
	return filepath.Join(filepath.Dir(exePath), "config.json")
}

// LoadConfig loads configuration from file
func LoadConfig() *Config {
	configPath := getConfigPath()
	config := DefaultConfig()
	config.configPath = configPath

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			log.Println("Config file not found, using defaults")
			config.Save()
			return config
		}
		log.Printf("Error reading config: %v", err)
		return config
	}

	if err := json.Unmarshal(data, config); err != nil {
		log.Printf("Error parsing config: %v", err)
		return DefaultConfig()
	}

	if config.PrinterMappings == nil {
		config.PrinterMappings = make(map[string]string)
	}

	return config
}

// Save saves configuration to file
func (c *Config) Save() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(c.configPath, data, 0644)
}

// SetPrinterMapping sets a printer for a specific paper size
func (c *Config) SetPrinterMapping(size, printerName string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.PrinterMappings[size] = printerName
}

// GetPrinterForSize returns the printer configured for a paper size
func (c *Config) GetPrinterForSize(size string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	printer, ok := c.PrinterMappings[size]
	return printer, ok
}

// GetAllMappings returns all printer mappings
func (c *Config) GetAllMappings() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	// Return a copy to avoid race conditions
	mappings := make(map[string]string)
	for k, v := range c.PrinterMappings {
		mappings[k] = v
	}
	return mappings
}

// RemoveMapping removes a printer mapping
func (c *Config) RemoveMapping(size string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.PrinterMappings, size)
}