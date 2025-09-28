package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type PiStatus struct {
	CPUPercent []float64 `json:"cpu_percent_per_core"`
	TotalMem   uint64    `json:"total_memory"`
	UsedMem    uint64    `json:"used_memory"`
	DiskTotal  uint64    `json:"disk_total"`
	DiskUsed   uint64    `json:"disk_used"`
	Uptime     uint64    `json:"uptime_seconds"`
}

func getPiStatus() PiStatus {
	cpuPercent, _ := cpu.Percent(time.Second, true)
	vmem, _ := mem.VirtualMemory()
	diskStat, _ := disk.Usage("/")
	uptime, _ := host.Uptime()

	return PiStatus{
		CPUPercent: cpuPercent,
		TotalMem:   vmem.Total,
		UsedMem:    vmem.Used,
		DiskTotal:  diskStat.Total,
		DiskUsed:   diskStat.Used,
		Uptime:     uptime,
	}
}

// API handler
func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	status := getPiStatus()
	json.NewEncoder(w).Encode(status)
}

// Serve HTML page
func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Raspberry Pi Status</title>
<style>
  body { font-family: Arial, sans-serif; background: #f5f5f5; padding: 20px; }
  h1 { text-align: center; }
  .card { background: white; border-radius: 10px; padding: 20px; margin: 10px auto; max-width: 500px; box-shadow: 0 4px 8px rgba(0,0,0,0.1); }
  .core { margin-bottom: 5px; }
</style>
</head>
<body>
<h1>Raspberry Pi Status</h1>
<div class="card">
  <h2>CPU Usage per Core</h2>
  <div id="cpu"></div>
</div>
<div class="card">
  <h2>Memory</h2>
  <div id="memory"></div>
</div>
<div class="card">
  <h2>Disk</h2>
  <div id="disk"></div>
</div>
<div class="card">
  <h2>Uptime</h2>
  <div id="uptime"></div>
</div>

<script>
async function fetchStatus() {
  const res = await fetch('/status');
  const data = await res.json();

  // CPU per core
  const cpuDiv = document.getElementById('cpu');
  cpuDiv.innerHTML = '';
  data.cpu_percent_per_core.forEach((p, i) => {
    const div = document.createElement('div');
    div.className = 'core';
    div.textContent = 'Core ' + i + ': ' + p.toFixed(1) + '%';
    cpuDiv.appendChild(div);
  });

  // Memory
  const memDiv = document.getElementById('memory');
  memDiv.textContent = 'Used: ' + (data.used_memory / 1024 / 1024).toFixed(1) + ' MB / Total: ' + (data.total_memory / 1024 / 1024).toFixed(1) + ' MB';

  // Disk
  const diskDiv = document.getElementById('disk');
  diskDiv.textContent = 'Used: ' + (data.disk_used / 1024 / 1024 / 1024).toFixed(2) + ' GB / Total: ' + (data.disk_total / 1024 / 1024 / 1024).toFixed(2) + ' GB';

  // Uptime
  const uptimeDiv = document.getElementById('uptime');
  const hrs = Math.floor(data.uptime_seconds / 3600);
  const mins = Math.floor((data.uptime_seconds % 3600) / 60);
  const secs = data.uptime_seconds % 60;
  uptimeDiv.textContent = hrs + 'h ' + mins + 'm ' + secs + 's';
}

// Refresh every 2 seconds
setInterval(fetchStatus, 2000);
fetchStatus();
</script>
</body>
</html>
`))
}

func main() {
	http.HandleFunc("/status", statusHandler)
	http.HandleFunc("/", indexHandler)
	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
