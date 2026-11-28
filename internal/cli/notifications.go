package cli

import (
	"fmt"

	"github.com/IServify/iserv-go"
	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
)

func newNotificationsCmd(st *runtimeState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "notifications",
		Aliases: []string{"alerts"},
		Short:   "List and acknowledge IServ portal notifications",
		GroupID: "portal",
	}

	var unreadOnly bool
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List portal notifications",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				items, err := c.ListNotifications(cmd.Context())
				if err != nil {
					return err
				}
				filtered := make([]iserv.Notification, 0, len(items))
				rows := make([][]string, 0, len(items))
				for _, n := range items {
					if unreadOnly && n.Read {
						continue
					}
					filtered = append(filtered, n)
					state := "unread"
					if n.Read {
						state = "read"
					}
					ts := ""
					if !n.CreatedAt.IsZero() {
						ts = n.CreatedAt.Local().Format("2006-01-02 15:04")
					}
					rows = append(rows, []string{n.ID, state, n.Module, ts, n.Title})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, filtered, []string{"ID", "STATE", "MODULE", "CREATED", "TITLE"}, rows)
			})
		},
	}
	listCmd.Flags().BoolVar(&unreadOnly, "unread", false, "Show only unread notifications")

	var markAll bool
	readCmd := &cobra.Command{
		Use:   "read [notification-id]",
		Short: "Mark a single notification (or --all notifications) as read",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !markAll && len(args) == 0 {
				return usageErrorf("provide a notification ID or pass --all")
			}
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				if markAll {
					if err := c.MarkAllNotificationsRead(cmd.Context()); err != nil {
						return err
					}
					if st.format == output.FormatJSON {
						return output.WriteJSON(cmd.OutOrStdout(), map[string]any{"marked_all": true})
					}
					_, err := fmt.Fprintln(cmd.OutOrStdout(), "Marked all notifications as read.")
					return err
				}
				if err := c.MarkNotificationRead(cmd.Context(), args[0]); err != nil {
					return err
				}
				if st.format == output.FormatJSON {
					return output.WriteJSON(cmd.OutOrStdout(), map[string]any{"id": args[0], "read": true})
				}
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "Marked notification %s as read.\n", args[0])
				return err
			})
		},
	}
	readCmd.Flags().BoolVar(&markAll, "all", false, "Mark all notifications as read")

	cmd.AddCommand(listCmd, readCmd)
	return cmd
}
