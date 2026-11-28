package cli

import (
	"fmt"
	"strings"

	"github.com/IServify/iserv-go"
	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
)

func newTasksCmd(st *runtimeState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "tasks",
		Short:   "Inspect IServ student exercises and assignments",
		GroupID: "portal",
	}

	var statusStr string
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List exercises filtered by status (current, past, all)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			status := iserv.TaskStatus(strings.ToLower(strings.TrimSpace(statusStr)))
			switch status {
			case "", iserv.TaskStatusCurrent:
				status = iserv.TaskStatusCurrent
			case iserv.TaskStatusPast, iserv.TaskStatusAll:
			default:
				return usageErrorf("invalid --status %q (expected current, past, or all)", statusStr)
			}
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				tasks, err := c.ListTasks(cmd.Context(), status)
				if err != nil {
					return err
				}
				rows := make([][]string, 0, len(tasks))
				for _, t := range tasks {
					state := "pending"
					if t.Done {
						state = "done"
					} else if t.Overdue {
						state = "overdue"
					}
					rows = append(rows, []string{t.ID, state, t.DueDate, t.Title, strings.Join(t.Tags, ", ")})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, tasks, []string{"ID", "STATE", "DUE", "TITLE", "TAGS"}, rows)
			})
		},
	}
	listCmd.Flags().StringVar(&statusStr, "status", "current", "Exercise filter: current, past, or all")

	showCmd := &cobra.Command{
		Use:   "show <task-id>",
		Short: "Display full details for an exercise",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				detail, err := c.GetTask(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				if st.format == output.FormatJSON {
					return output.WriteJSON(cmd.OutOrStdout(), detail)
				}
				w := cmd.OutOrStdout()
				_, _ = fmt.Fprintf(w, "Title:   %s (ID %s)\n", detail.Title, detail.ID)
				if detail.Author != "" {
					_, _ = fmt.Fprintf(w, "Author:  %s\n", detail.Author)
				}
				_, _ = fmt.Fprintf(w, "Due:     %s (done=%t, overdue=%t)\n", detail.DueDate, detail.Done, detail.Overdue)
				if detail.Description != "" {
					_, _ = fmt.Fprintf(w, "\n%s\n", detail.Description)
				}
				if detail.Feedback != "" {
					_, _ = fmt.Fprintf(w, "\nFeedback:\n%s\n", detail.Feedback)
				}
				return nil
			})
		},
	}

	cmd.AddCommand(listCmd, showCmd)
	return cmd
}
