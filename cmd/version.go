package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tronbyt/pixlet/render/fidosix"
	"github.com/tronbyt/pixlet/runtime"
)

func NewVersionCmd() *cobra.Command {
	var notices bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show the version of Pixlet",
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if _, err := fmt.Fprintf(out, "Pixlet version: %s\n", runtime.Version); err != nil {
				return err
			}
			if notices {
				_, err := fmt.Fprint(out, fidosix.Notices())
				return err
			}
			return nil
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}
	cmd.Flags().BoolVar(&notices, "fido-notices", false, "Include the Fido Six font and layout licenses")
	return cmd
}
