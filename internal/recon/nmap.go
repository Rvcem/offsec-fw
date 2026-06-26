// Package recon wraps external scanning tools (currently nmap) and
// normalizes their output into the models.ScanResult shape used by
// the rest of the framework.
package recon

import (
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"time"

	"offsec-fw/internal/models"
)

// --- structs matching nmap's -oX XML schema (only the fields we need) ---

type nmapRun struct {
	XMLName xml.Name   `xml:"nmaprun"`
	Hosts   []nmapHost `xml:"host"`
}

type nmapHost struct {
	Status    nmapStatus     `xml:"status"`
	Addresses []nmapAddress  `xml:"address"`
	Hostnames nmapHostnames  `xml:"hostnames"`
	Ports     nmapPortsBlock `xml:"ports"`
}

type nmapStatus struct {
	State string `xml:"state,attr"`
}

type nmapAddress struct {
	Addr     string `xml:"addr,attr"`
	AddrType string `xml:"addrtype,attr"`
}

type nmapHostnames struct {
	Hostname []struct {
		Name string `xml:"name,attr"`
	} `xml:"hostname"`
}

type nmapPortsBlock struct {
	Port []nmapPort `xml:"port"`
}

type nmapPort struct {
	Protocol string         `xml:"protocol,attr"`
	PortID   int            `xml:"portid,attr"`
	State    nmapPortState  `xml:"state"`
	Service  nmapPortSvc    `xml:"service"`
}

type nmapPortState struct {
	State string `xml:"state,attr"`
}

type nmapPortSvc struct {
	Name    string `xml:"name,attr"`
	Product string `xml:"product,attr"`
	Version string `xml:"version,attr"`
}

// Options controls how the nmap scan is run.
type Options struct {
	Target string // IP, hostname, or CIDR range
	Ports  string // e.g. "1-1000", "22,80,443", or "" for nmap default
	Fast   bool   // use -F (fast scan, fewer ports) when true
}

// Run executes nmap against the given target and returns a normalized
// ScanResult. It requires nmap to be installed and on PATH.
func Run(opts Options) (*models.ScanResult, error) {
	if _, err := exec.LookPath("nmap"); err != nil {
		return nil, fmt.Errorf("nmap not found on PATH — install it first (https://nmap.org/download.html): %w", err)
	}

	tmpFile, err := os.CreateTemp("", "offsec-fw-scan-*.xml")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file for nmap output: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	args := []string{"-sV", "-oX", tmpPath}
	if opts.Ports != "" {
		args = append(args, "-p", opts.Ports)
	}
	if opts.Fast {
		args = append(args, "-F")
	}
	args = append(args, opts.Target)

	start := time.Now()
	cmd := exec.Command("nmap", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("nmap execution failed: %w\noutput: %s", err, string(output))
	}
	duration := time.Since(start)

	xmlData, err := os.ReadFile(tmpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read nmap XML output: %w", err)
	}

	var run nmapRun
	if err := xml.Unmarshal(xmlData, &run); err != nil {
		return nil, fmt.Errorf("failed to parse nmap XML output: %w", err)
	}

	result := &models.ScanResult{
		Target:    opts.Target,
		StartedAt: start,
		Duration:  duration.String(),
	}

	for _, h := range run.Hosts {
		host := models.Host{
			State: h.Status.State,
		}
		for _, a := range h.Addresses {
			if a.AddrType == "ipv4" || a.AddrType == "ipv6" {
				host.IP = a.Addr
			}
		}
		if len(h.Hostnames.Hostname) > 0 {
			host.Hostname = h.Hostnames.Hostname[0].Name
		}
		for _, p := range h.Ports.Port {
			host.Ports = append(host.Ports, models.Port{
				Number:   p.PortID,
				Protocol: p.Protocol,
				State:    p.State.State,
				Service:  p.Service.Name,
				Product:  p.Service.Product,
				Version:  p.Service.Version,
			})
		}
		result.Hosts = append(result.Hosts, host)
	}

	return result, nil
}
