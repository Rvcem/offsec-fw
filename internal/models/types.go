package models

import "time"

// Port represents a single discovered open port and its service info.
type Port struct {
	Number   int    `json:"number"`
	Protocol string `json:"protocol"` // tcp / udp
	State    string `json:"state"`    // open, filtered, closed
	Service  string `json:"service"`  // e.g. "http", "ssh"
	Product  string `json:"product"`  // e.g. "Apache httpd"
	Version  string `json:"version"`  // e.g. "2.4.41"
}

// Host represents a single scanned host and everything found on it.
type Host struct {
	IP       string `json:"ip"`
	Hostname string `json:"hostname,omitempty"`
	State    string `json:"state"` // up / down
	Ports    []Port `json:"ports"`
}

// ScanResult is the top-level result of a recon run, ready to be
// stored as JSON and later consumed by the report engine.
type ScanResult struct {
	Target    string    `json:"target"`
	StartedAt time.Time `json:"started_at"`
	Duration  string    `json:"duration"`
	Hosts     []Host    `json:"hosts"`
}
