package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"offsec-fw/internal/recon"
	"offsec-fw/internal/storage"
)

var (
	scanTarget string
	scanPorts  string
	scanFast   bool
	scanOutput string
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Run a recon scan (nmap) against a target",
	Long: `Runs an nmap-based reconnaissance scan against the given target
and saves the structured results to a JSON file.

Example:
  offsec-fw scan --target 192.168.1.10 --ports 1-1000 --output scan.json
  offsec-fw scan --target scanme.nmap.org --fast`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if scanTarget == "" {
			return fmt.Errorf("--target is required")
		}

		fmt.Printf("[*] Scanning %s ...\n", scanTarget)

		result, err := recon.Run(recon.Options{
			Target: scanTarget,
			Ports:  scanPorts,
			Fast:   scanFast,
		})
		if err != nil {
			return err
		}

		fmt.Printf("[+] Scan complete in %s — %d host(s) found\n", result.Duration, len(result.Hosts))
		for _, h := range result.Hosts {
			fmt.Printf("    Host: %s (%s) — %d open port(s)\n", h.IP, h.State, len(h.Ports))
			for _, p := range h.Ports {
				fmt.Printf("      %d/%s  %-8s %s %s\n", p.Number, p.Protocol, p.State, p.Service, p.Version)
			}
		}

		if err := storage.Save(result, scanOutput); err != nil {
			return err
		}
		fmt.Printf("[+] Results saved to %s\n", scanOutput)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)

	scanCmd.Flags().StringVarP(&scanTarget, "target", "t", "", "Target IP, hostname, or CIDR range (required)")
	scanCmd.Flags().StringVarP(&scanPorts, "ports", "p", "", "Port range, e.g. 1-1000 or 22,80,443 (default: nmap default)")
	scanCmd.Flags().BoolVarP(&scanFast, "fast", "f", false, "Use nmap's fast scan mode (-F, fewer ports)")
	scanCmd.Flags().StringVarP(&scanOutput, "output", "o", "scan.json", "Path to save JSON results")
}
