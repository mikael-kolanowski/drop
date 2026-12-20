package cmd

import (
	"fmt"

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
		fmt.Println("receive called")
		return service.Discover(func(peer *service.Peer) {
			fmt.Printf("Discovered peer: %s\n", peer.Host)
			offer, host := service.GetManifest(peer)

			fmt.Printf("%s is offering %d bytes\n", host, offer.Size)

			service.AcceptOffer(peer, offer)
		})
	},
}

func init() {






	rootCmd.AddCommand(receiveCmd)
}
