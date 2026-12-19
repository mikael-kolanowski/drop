package cmd

import (
	"fmt"

	"github.com/hashicorp/mdns"
	"github.com/mikael-kolanowski/drop/cmd/service"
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
		entriesCh := make(chan *mdns.ServiceEntry, 4)
		done := make(chan struct{})
		go func() {
			defer close(done)
			for entry := range entriesCh {
				fmt.Printf("Discovered peer: %v\n", entry)
			}
		}()

		err := mdns.Lookup(service.ServiceDNSName, entriesCh)
		close(entriesCh)
		<-done
		return err
	},
}

func init() {
	rootCmd.AddCommand(receiveCmd)
}
