package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
)

func newDirectoryCmd(st *runtimeState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "directory",
		Aliases: []string{"users"},
		Short:   "Search the school user directory",
		GroupID: "portal",
	}

	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search users by name, username, or email",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.TrimSpace(strings.Join(args, " "))
			if query == "" {
				return usageErrorf("search query must not be empty")
			}
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				users, err := c.SearchUsers(cmd.Context(), query)
				if err != nil {
					return err
				}
				rows := make([][]string, 0, len(users))
				for _, u := range users {
					rows = append(rows, []string{u.Account, u.FullName, u.Email, u.Role, u.Department})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, users, []string{"ACCOUNT", "NAME", "EMAIL", "ROLE", "DEPARTMENT"}, rows)
			})
		},
	}

	cmd.AddCommand(searchCmd)
	return cmd
}
