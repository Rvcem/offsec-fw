package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "offsec-fw",
	Short: "offsec-fw is a modular offensive security automation framework",
	Long: `offsec-fw chains recon, vulnerability scanning, and reporting
into a single pipeline, for use against authorized lab/test targets only
(your own labs, DVWA, Metasploitable, HackTheBox, etc).

This tool does not perform any destructive or exploitative actions in
v0.1 — it currently covers reconnaissance only.`,
}

// Execute runs the root command. Called from main.go.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
