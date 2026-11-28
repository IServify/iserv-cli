package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/buildinfo"
	"github.com/IServify/iserv-cli/internal/output"
)

func newVersionCmd(st *runtimeState) *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Short:   "Print build version, commit, and Go runtime information",
		GroupID: "diagnostics",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			info := buildinfo.Current()
			if st.format == output.FormatJSON {
				return output.WriteJSON(cmd.OutOrStdout(), info)
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), info.String())
			return err
		},
	}
}
