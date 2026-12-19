/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hashicorp/mdns"
	"github.com/mikael-kolanowski/drop/cmd/service"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "drop",
	Short: "Share files and data on the local network",
	Long: `A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,

	Args: validateInput,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("root called")

		host, err := os.Hostname()
		if err != nil {
			return err
		}
		info := []string{"PeerId goes here", "version info goes here"}
		entry, err := mdns.NewMDNSService(host, service.ServiceDNSName, "", "", 8000, nil, info)
		if err != nil {
			return err
		}

		server, err := mdns.NewServer(&mdns.Config{Zone: entry})
		if err != nil {
			return err
		}

		defer server.Shutdown()

		// Clean exit.
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		select {
		case <-sig:
			// Exit by user
		case <-time.After(time.Second * 120):
			// Exit by timeout
		}

		log.Println("Shutting down.")

		return nil
	},
}

func validateInput(cmd *cobra.Command, args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("accepts at most 1 filepath argument, received %d", len(args))
	}

	textFlag := cmd.Flags().Lookup("text")
	stdin, err := cmd.Flags().GetBool("stdin")
	if err != nil {
		return err
	}

	hasFile := len(args) == 1
	hasText := textFlag != nil && textFlag.Changed
	hasStdin := stdin

	count := 0
	for _, present := range []bool{hasFile, hasText, hasStdin} {
		if present {
			count++
		}
	}

	if count == 0 {
		return fmt.Errorf("must provide one of: a filepath argument, --text, or --stdin")
	}
	if count > 1 {
		return fmt.Errorf("provide only one of: a filepath argument, --text, or --stdin")
	}

	return nil
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringP("text", "t", "", "The text value to use instead of a file")
	rootCmd.Flags().Bool("stdin", false, "Whether to read the value from stdin")
}
