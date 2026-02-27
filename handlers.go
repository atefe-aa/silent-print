package main

import (
	"encoding/json"
	"log"
	"net/http"
	"runtime"
	"time"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
	Uptime    string    `json:"uptime"`
	Platform  string    `json:"platform"`
}

type PrintRequest struct {
	HTML      string `json:"html"`
	PaperSize string `json:"paper_size"`
}

type ConfigRequest struct {
	Mappings map[string]string `json:"mappings"`
}

var startTime = time.Now()

// HealthCheckHandler handles GET /api/health
func (ps *PrintServer) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	health := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Uptime:    time.Since(startTime).String(),
		Platform:  runtime.GOOS + "/" + runtime.GOARCH,
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    health,
	})
}

// ListPrintersHandler handles GET /api/printers
func (ps *PrintServer) ListPrintersHandler(w http.ResponseWriter, r *http.Request) {
	printers, err := ListPrinters()
	if err != nil {
		log.Printf("Error listing printers: %v", err)
		sendJSON(w, http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Failed to list printers: " + err.Error(),
		})
		return
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    printers,
	})
}

// GetConfigHandler handles GET /api/config
func (ps *PrintServer) GetConfigHandler(w http.ResponseWriter, r *http.Request) {
	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"port":     ps.config.Port,
			"mappings": ps.config.GetAllMappings(),
		},
	})
}

// SetConfigHandler handles POST /api/config
func (ps *PrintServer) SetConfigHandler(w http.ResponseWriter, r *http.Request) {
	var req ConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Invalid request body: " + err.Error(),
		})
		return
	}

	// Update mappings
	for size, printer := range req.Mappings {
		if printer == "" {
			ps.config.RemoveMapping(size)
		} else {
			ps.config.SetPrinterMapping(size, printer)
		}
	}

	// Save configuration
	if err := ps.config.Save(); err != nil {
		log.Printf("Error saving config: %v", err)
		sendJSON(w, http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Failed to save configuration: " + err.Error(),
		})
		return
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Configuration updated successfully",
		Data:    ps.config.GetAllMappings(),
	})
}

// PrintHandler handles POST /api/print
func (ps *PrintServer) PrintHandler(w http.ResponseWriter, r *http.Request) {
	var req PrintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Invalid request body: " + err.Error(),
		})
		return
	}

	// Validate request
	if req.HTML == "" {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "HTML content is required",
		})
		return
	}

	if req.PaperSize == "" {
		req.PaperSize = "A4" // Default to A4
	}

	// Get printer for the specified paper size
	printerName, ok := ps.config.GetPrinterForSize(req.PaperSize)
	if !ok {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "No printer configured for paper size: " + req.PaperSize,
		})
		return
	}

	// Print the document
	if err := PrintHTMLAdvanced(printerName, req.HTML, req.PaperSize); err != nil {
		log.Printf("Print error: %v", err)
		sendJSON(w, http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Print failed: " + err.Error(),
		})
		return
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Print job sent successfully",
		Data: map[string]string{
			"printer":    printerName,
			"paper_size": req.PaperSize,
		},
	})
}

// SettingsPageHandler serves the settings HTML page
func (ps *PrintServer) SettingsPageHandler(w http.ResponseWriter, r *http.Request) {
	printers, _ := ListPrinters()

	data := struct {
		Printers   []PrinterInfo
		Mappings   map[string]string
		PaperSizes []string
		Port       int
	}{
		Printers:   printers,
		Mappings:   ps.config.GetAllMappings(),
		PaperSizes: []string{"A3", "A4", "A5", "A6", "Letter", "Legal"},
		Port:       ps.config.Port,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := ps.templates.ExecuteTemplate(w, "settings.html", data); err != nil {
		log.Printf("Template error: %v", err)
		// Fallback to inline HTML
		serveInlineSettingsPage(w, data)
	}
}

// serveInlineSettingsPage serves a fallback settings page
func serveInlineSettingsPage(w http.ResponseWriter, data interface{}) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Print Service Settings</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body { 
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container { max-width: 900px; margin: 0 auto; }
        .card {
            background: white;
            border-radius: 12px;
            box-shadow: 0 10px 40px rgba(0,0,0,0.2);
            padding: 30px;
            margin-bottom: 20px;
        }
        h1 { color: #333; margin-bottom: 10px; }
        h2 { color: #555; margin: 20px 0 15px; font-size: 1.2em; }
        .subtitle { color: #666; margin-bottom: 30px; }
        .status { 
            display: inline-flex; 
            align-items: center; 
            padding: 8px 16px; 
            border-radius: 20px; 
            font-size: 0.9em;
            margin-bottom: 20px;
        }
        .status.healthy { background: #d4edda; color: #155724; }
        .status.error { background: #f8d7da; color: #721c24; }
        .status-dot {
            width: 8px; height: 8px;
            border-radius: 50%;
            margin-right: 8px;
            animation: pulse 2s infinite;
        }
        .healthy .status-dot { background: #28a745; }
        .error .status-dot { background: #dc3545; }
        @keyframes pulse {
            0%, 100% { opacity: 1; }
            50% { opacity: 0.5; }
        }
        table { width: 100%; border-collapse: collapse; margin: 15px 0; }
        th, td { 
            padding: 12px; 
            text-align: left; 
            border-bottom: 1px solid #eee; 
        }
        th { background: #f8f9fa; font-weight: 600; color: #555; }
        tr:hover { background: #f8f9fa; }
        select, input, button {
            padding: 10px 15px;
            border: 1px solid #ddd;
            border-radius: 6px;
            font-size: 14px;
        }
        select { min-width: 200px; background: white; }
        button {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            cursor: pointer;
            font-weight: 600;
            transition: transform 0.2s, box-shadow 0.2s;
        }
        button:hover { 
            transform: translateY(-2px);
            box-shadow: 0 5px 20px rgba(102, 126, 234, 0.4);
        }
        .mapping-row { display: flex; gap: 10px; margin-bottom: 10px; align-items: center; }
        .mapping-row label { min-width: 80px; font-weight: 500; }
        .btn-group { display: flex; gap: 10px; margin-top: 20px; }
        .btn-secondary {
            background: #6c757d;
        }
        .btn-danger {
            background: linear-gradient(135deg, #dc3545 0%, #c82333 100%);
        }
        .alert {
            padding: 15px;
            border-radius: 6px;
            margin-bottom: 20px;
            display: none;
        }
        .alert.success { background: #d4edda; color: #155724; display: block; }
        .alert.error { background: #f8d7da; color: #721c24; display: block; }
        .printer-status {
            display: inline-block;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 0.85em;
        }
        .printer-status.ready { background: #d4edda; color: #155724; }
        .printer-status.error { background: #f8d7da; color: #721c24; }
        .test-print { margin-top: 30px; padding-top: 20px; border-top: 1px solid #eee; }
        textarea {
            width: 100%;
            min-height: 100px;
            padding: 10px;
            border: 1px solid #ddd;
            border-radius: 6px;
            font-family: monospace;
            resize: vertical;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="card">
            <h1>🖨️ Print Service Settings</h1>
            <p class="subtitle">Configure printer mappings for different paper sizes</p>
            
            <div id="healthStatus" class="status healthy">
                <span class="status-dot"></span>
                <span id="statusText">Checking...</span>
            </div>

            <div id="alert" class="alert"></div>

            <h2>📋 Available Printers</h2>
            <table id="printersTable">
                <thead>
                    <tr>
                        <th>Printer Name</th>
                        <th>Driver</th>
                        <th>Port</th>
                        <th>Status</th>
                    </tr>
                </thead>
                <tbody id="printersList">
                    <tr><td colspan="4">Loading...</td></tr>
                </tbody>
            </table>

            <h2>⚙️ Paper Size to Printer Mappings</h2>
            <p style="color: #666; margin-bottom: 15px;">
                Define which printer should be used for each paper size.
            </p>
            
            <div id="mappingsForm">
                <div class="mapping-row">
                    <label>A3:</label>
                    <select id="mapping_A3"><option value="">-- Select Printer --</option></select>
                </div>
                <div class="mapping-row">
                    <label>A4:</label>
                    <select id="mapping_A4"><option value="">-- Select Printer --</option></select>
                </div>
                <div class="mapping-row">
                    <label>A5:</label>
                    <select id="mapping_A5"><option value="">-- Select Printer --</option></select>
                </div>
                <div class="mapping-row">
                    <label>A6:</label>
                    <select id="mapping_A6"><option value="">-- Select Printer --</option></select>
                </div>
                <div class="mapping-row">
                    <label>Letter:</label>
                    <select id="mapping_Letter"><option value="">-- Select Printer --</option></select>
                </div>
                <div class="mapping-row">
                    <label>Legal:</label>
                    <select id="mapping_Legal"><option value="">-- Select Printer --</option></select>
                </div>
            </div>

            <div class="btn-group">
                <button onclick="saveConfig()">💾 Save Configuration</button>
                <button class="btn-secondary" onclick="loadConfig()">🔄 Reload</button>
            </div>

            <div class="test-print">
                <h2>🧪 Test Print</h2>
                <div class="mapping-row">
                    <label>Paper Size:</label>
                    <select id="testPaperSize">
                        <option value="A3">A3</option>
                        <option value="A4" selected>A4</option>
                        <option value="A5">A5</option>
                        <option value="A6">A6</option>
                        <option value="Letter">Letter</option>
                        <option value="Legal">Legal</option>
                    </select>
                </div>
                <div style="margin: 10px 0;">
                    <label>HTML Content:</label>
                    <textarea id="testHtml"><h1>Test Print</h1><p>This is a test print from the Print Service.</p><p>Time: <strong id="time"></strong></p></textarea>
                </div>
                <button onclick="testPrint()">🖨️ Test Print</button>
            </div>
        </div>
    </div>

    <script>
        const API_BASE = '';
        let printers = [];

        async function checkHealth() {
            try {
                const response = await fetch(API_BASE + '/api/health');
                const data = await response.json();
                const statusEl = document.getElementById('healthStatus');
                const statusText = document.getElementById('statusText');
                
                if (data.success && data.data.status === 'healthy') {
                    statusEl.className = 'status healthy';
                    statusText.textContent = 'Service Healthy - Uptime: ' + data.data.uptime;
                } else {
                    statusEl.className = 'status error';
                    statusText.textContent = 'Service Unhealthy';
                }
            } catch (e) {
                document.getElementById('healthStatus').className = 'status error';
                document.getElementById('statusText').textContent = 'Service Unavailable';
            }
        }

        async function loadPrinters() {
            try {
                const response = await fetch(API_BASE + '/api/printers');
                const data = await response.json();
                
                if (data.success) {
                    printers = data.data;
                    renderPrinters();
                    populatePrinterSelects();
                }
            } catch (e) {
                showAlert('Failed to load printers', 'error');
            }
        }

        function renderPrinters() {
            const tbody = document.getElementById('printersList');
            if (printers.length === 0) {
                tbody.innerHTML = '<tr><td colspan="4">No printers found</td></tr>';
                return;
            }
            
            tbody.innerHTML = printers.map(p => {
                const statusClass = p.status === 'Ready' ? 'ready' : 'error';
                return '<tr>' +
                    '<td><strong>' + escapeHtml(p.name) + '</strong></td>' +
                    '<td>' + escapeHtml(p.driver_name) + '</td>' +
                    '<td>' + escapeHtml(p.port_name) + '</td>' +
                    '<td><span class="printer-status ' + statusClass + '">' + escapeHtml(p.status) + '</span></td>' +
                    '</tr>';
            }).join('');
        }

        function populatePrinterSelects() {
            const sizes = ['A3', 'A4', 'A5', 'A6', 'Letter', 'Legal'];
            sizes.forEach(size => {
                const select = document.getElementById('mapping_' + size);
                select.innerHTML = '<option value="">-- Select Printer --</option>' +
                    printers.map(p => '<option value="' + escapeHtml(p.name) + '">' + escapeHtml(p.name) + '</option>').join('');
            });
        }

        async function loadConfig() {
            try {
                const response = await fetch(API_BASE + '/api/config');
                const data = await response.json();
                
                if (data.success && data.data.mappings) {
                    Object.entries(data.data.mappings).forEach(([size, printer]) => {
                        const select = document.getElementById('mapping_' + size);
                        if (select) select.value = printer;
                    });
                }
            } catch (e) {
                showAlert('Failed to load configuration', 'error');
            }
        }

        async function saveConfig() {
            const sizes = ['A3', 'A4', 'A5', 'A6', 'Letter', 'Legal'];
            const mappings = {};
            
            sizes.forEach(size => {
                const select = document.getElementById('mapping_' + size);
                if (select && select.value) {
                    mappings[size] = select.value;
                }
            });

            try {
                const response = await fetch(API_BASE + '/api/config', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ mappings })
                });
                
                const data = await response.json();
                if (data.success) {
                    showAlert('Configuration saved successfully!', 'success');
                } else {
                    showAlert(data.error || 'Failed to save', 'error');
                }
            } catch (e) {
                showAlert('Failed to save configuration', 'error');
            }
        }

        async function testPrint() {
            const paperSize = document.getElementById('testPaperSize').value;
            let html = document.getElementById('testHtml').value;
            html = html.replace('<strong id="time"></strong>', '<strong>' + new Date().toLocaleString() + '</strong>');

            try {
                const response = await fetch(API_BASE + '/api/print', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ html, paper_size: paperSize })
                });
                
                const data = await response.json();
                if (data.success) {
                    showAlert('Print job sent to ' + data.data.printer, 'success');
                } else {
                    showAlert(data.error || 'Print failed', 'error');
                }
            } catch (e) {
                showAlert('Failed to send print job', 'error');
            }
        }

        function showAlert(message, type) {
            const alert = document.getElementById('alert');
            alert.textContent = message;
            alert.className = 'alert ' + type;
            setTimeout(() => { alert.className = 'alert'; }, 5000);
        }

        function escapeHtml(text) {
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        }

        // Initialize
        checkHealth();
        loadPrinters().then(loadConfig);
        setInterval(checkHealth, 30000);
    </script>
</body>
</html>`

	w.Write([]byte(html))
}

// sendJSON sends a JSON response
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
