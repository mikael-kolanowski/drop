package cmd

import (
	"fmt"

	"github.com/mikael-kolanowski/drop/identity"
	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("setup called")
		keypair := identity.GenerateKeypair()

		fmt.Println(identity.Fingerprint(keypair))
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
}
