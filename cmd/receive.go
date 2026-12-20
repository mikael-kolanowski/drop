package cmd

import (
	"errors"
	"fmt"

	"charm.land/huh/v2"
	"github.com/mikael-kolanowski/drop/service"
	"github.com/spf13/cobra"
)

// receiveCmd represents the receive command
var receiveCmd = &cobra.Command{
	Use:   "receive",
	Short: "Receive data",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		var failures error
		err := service.Discover(func(peer *service.Peer) {
			offer, err := service.GetManifest(peer)
			if err == nil && prompt(cmd, offer, peer.Host) {
				err = service.AcceptOffer(peer, offer)
			}
			if err != nil {
				failures = errors.Join(failures, fmt.Errorf("%s: %w", peer.Host, err))
			}
		})
		return errors.Join(err, failures)
	},
}

func prompt(cmd *cobra.Command, offer service.Offer, host string) bool {
	var accepted bool

	title := fmt.Sprintf("%s is offering %s. Accept?", host, offer.String())
	err := huh.NewConfirm().
		Title(title).
		Affirmative("Yes").
		Negative("No").
		Value(&accepted).
		Run()

	// Treat Ctrl+C, Esc, or I/O errors as declining
	if err != nil {
		return false
	}

	return accepted
}

func init() {
	rootCmd.AddCommand(receiveCmd)
}
