package cli

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
)

func newGroupsCmd(st *runtimeState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "groups",
		Short:   "List school groups and inspect group rosters",
		GroupID: "portal",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List visible school groups and classes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				groups, err := c.ListGroups(cmd.Context())
				if err != nil {
					return err
				}
				rows := make([][]string, 0, len(groups))
				for _, g := range groups {
					rows = append(rows, []string{g.ID, g.Name, g.Owner, strconv.Itoa(g.MemberCount), g.FilesPath})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, groups, []string{"ID", "NAME", "OWNER", "MEMBERS", "FILES PATH"}, rows)
			})
		},
	}

	showCmd := &cobra.Command{
		Use:   "show <group-id>",
		Short: "Show metadata and member roster for a group",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				detail, err := c.GetGroup(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				rows := make([][]string, 0, len(detail.Members))
				for _, m := range detail.Members {
					rows = append(rows, []string{m.Username, m.FullName, m.Email, m.Role})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, detail, []string{"USERNAME", "FULL NAME", "EMAIL", "ROLE"}, rows)
			})
		},
	}

	cmd.AddCommand(listCmd, showCmd)
	return cmd
}
