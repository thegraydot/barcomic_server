package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var Version = "dev"
var Hash = "none"

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "barcomic %s-%s\n", Version, Hash)
		},
	}
}
