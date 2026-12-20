package cmd

import (
	"errors"
	"fmt"
	"os"
	"path"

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

		home, _ := os.UserHomeDir()
		dropDir := path.Join(home, ".drop")

		// Ensure .drop dir
		if _, err := os.Stat(dropDir); errors.Is(err, os.ErrNotExist) {
			os.Mkdir(dropDir, 0700)
		}

		// Ensure identity
		identityFile := path.Join(dropDir, "identity.pem")
		if _, err := os.Stat(identityFile); errors.Is(err, os.ErrNotExist) {
			fmt.Println("No identity found")
			identity := identity.Create()

			fmt.Println("Generated identity")
			fmt.Printf("%v\n", identity.Fingerprint())

			keyFile, _ := os.Create(identityFile)
			identity.EncodePEM(keyFile)
		} else {
			// Identity exists
			keyFile, _ := os.Open(identityFile)
			identity, _ := identity.DecodePEM(keyFile)

			fmt.Println("Found identity")
			fmt.Printf("%v\n", identity.Fingerprint())
		}

	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
}
