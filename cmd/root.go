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
		cmd.SilenceUsage = true
		offer, r, err := createOffer(cmd, args)
		if err != nil {
			return err
		}
		defer r.Close()

		server, err := service.StartServer(offer, r)
		if err != nil {
			return err
		}
		defer server.Close()

		mdnsServer, err := service.Advertise(server.Port)
		if err != nil {
			return err
		}
		log.Infof("Sharing %s", offer)

		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Minute):
		case err = <-server.Done:
		}
		mdnsServer.Shutdown()
		log.Info("Shutting down.")
		if ctx.Err() != nil {
			return nil
		}
		// An offer can expire mid-transfer. Drain the handler and collect its result.
		if shutdownErr := server.Shutdown(ctx); shutdownErr != nil {
			return shutdownErr
		}
		select {
		case err = <-server.Done:
		default:
		}
		if err != nil {
			return fmt.Errorf("sharing offer: %w", err)
		}
		return nil
	},
}

func createOffer(cmd *cobra.Command, args []string) (service.Offer, io.ReadCloser, error) {
	textFlag := cmd.Flags().Lookup("text")
	if textFlag.Changed {
		content := textFlag.Value.String()
		return service.Offer{
			UUID: uuid.New(),
			Kind: service.OfferKindText,
			Size: int64(len(content)),
		}, io.NopCloser(strings.NewReader(content)), nil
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
	if hasStdin {
		return fmt.Errorf("--stdin is not supported yet")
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
	rootCmd.Flags().Bool("stdin", false, "Read from stdin (not yet supported)")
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
