/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"uuid"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
	"github.com/mikael-kolanowski/drop/service"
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
		offer, r := createOffer(cmd, args)

		server, err := service.NewServer(offer, r)
		go server.Serve()
		log.Infof("Sharing %s", offer)

		mdnsServer, err := service.Advertise(server.Port)
		if err != nil {
			return err
		}
		defer mdnsServer.Shutdown()

		// Clean exit.
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		select {
		// Exit by user
		case <-sig:
		// Exit by timeout
		case <-time.After(time.Second * 120):
		// Exit upon receipt
		case <-server.Done:
		}

		log.Info("Shutting down.")

		return nil
	},
}

func createOffer(cmd *cobra.Command, args []string) (service.Offer, io.Reader) {
	textFlag := cmd.Flags().Lookup("text")
	if textFlag.Changed {
		content := textFlag.Value.String()
		size := len(content)
		return service.Offer{
			UUID: uuid.New(),
			Kind: service.OfferKindText,
			Size: size,
		}, strings.NewReader(content)
	}

	filename := args[0]
	return service.NewFileOffer(filename)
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
	configureLogging()
	rootCmd.Flags().StringP("text", "t", "", "The text value to use instead of a file")
	rootCmd.Flags().Bool("stdin", false, "Whether to read the value from stdin")
}

func configureLogging() {
	level := func(name, color string) lipgloss.Style {
		return lipgloss.NewStyle().
			SetString(name).
			Bold(true).
			Width(5).
			Foreground(lipgloss.Color(color))
	}

	log.SetTimeFormat("15:04:05")
	log.SetStyles(&log.Styles{
		Timestamp: lipgloss.NewStyle().Foreground(lipgloss.Color("#9399b2")),
		Caller:    lipgloss.NewStyle().Faint(true).Foreground(lipgloss.Color("#9399b2")),
		Prefix:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#cba6f7")),
		Message:   lipgloss.NewStyle().Foreground(lipgloss.Color("#cdd6f4")),
		Key:       lipgloss.NewStyle().Foreground(lipgloss.Color("#89b4fa")),
		Value:     lipgloss.NewStyle().Foreground(lipgloss.Color("#f5c2e7")),
		Separator: lipgloss.NewStyle().Faint(true).Foreground(lipgloss.Color("#9399b2")),
		Levels: map[log.Level]lipgloss.Style{
			log.DebugLevel: level("DEBUG", "#89b4fa"),
			log.InfoLevel:  level("INFO", "#a6e3a1"),
			log.WarnLevel:  level("WARN", "#f9e2af"),
			log.ErrorLevel: level("ERROR", "#f38ba8"),
			log.FatalLevel: level("FATAL", "#cba6f7"),
		},
	})
}
