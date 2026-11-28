package cli

import (
	"fmt"
	"strconv"

	"github.com/IServify/iserv-go"
	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
)

func newMailCmd(st *runtimeState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "mail",
		Short:   "Inspect IServ mail folders and messages",
		GroupID: "portal",
	}

	foldersCmd := &cobra.Command{
		Use:   "folders",
		Short: "List available mail folders",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				folders, err := c.ListFolders(cmd.Context())
				if err != nil {
					return err
				}
				rows := make([][]string, 0, len(folders))
				for _, f := range folders {
					rows = append(rows, []string{f.Path, f.Name, strconv.Itoa(f.UnreadCount), strconv.Itoa(f.TotalCount)})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, folders, []string{"PATH", "NAME", "UNREAD", "TOTAL"}, rows)
			})
		},
	}

	var (
		folder   string
		limit    int
		offset   int
		orderBy  string
		orderDir string
	)
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List messages in a mail folder",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				page, err := c.ListEmails(cmd.Context(), iserv.EmailListOptions{
					Folder:   folder,
					Limit:    limit,
					Offset:   offset,
					OrderBy:  orderBy,
					OrderDir: orderDir,
				})
				if err != nil {
					return err
				}
				rows := make([][]string, 0, len(page.Items))
				for _, m := range page.Items {
					dateStr := ""
					if !m.Date.IsZero() {
						dateStr = m.Date.Local().Format("2006-01-02 15:04")
					}
					from := m.From.Email
					if m.From.Name != "" {
						from = m.From.Name
					}
					seen := "unread"
					if m.Seen {
						seen = "read"
					}
					rows = append(rows, []string{m.UID, seen, dateStr, from, m.Subject})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, page, []string{"UID", "STATE", "DATE", "FROM", "SUBJECT"}, rows)
			})
		},
	}
	listCmd.Flags().StringVar(&folder, "folder", "INBOX", "Mailbox folder path")
	listCmd.Flags().IntVar(&limit, "limit", 20, "Maximum number of messages to fetch")
	listCmd.Flags().IntVar(&offset, "offset", 0, "Pagination offset")
	listCmd.Flags().StringVar(&orderBy, "order", "date", "Sort field: date, subject, from, or size")
	listCmd.Flags().StringVar(&orderDir, "dir", "desc", "Sort direction: asc or desc")

	var showFolder string
	showCmd := &cobra.Command{
		Use:   "show <uid>",
		Short: "Display a single email message",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				detail, err := c.GetEmail(cmd.Context(), showFolder, args[0])
				if err != nil {
					return err
				}
				if st.format == output.FormatJSON {
					return output.WriteJSON(cmd.OutOrStdout(), detail)
				}
				w := cmd.OutOrStdout()
				_, _ = fmt.Fprintf(w, "Subject: %s\n", detail.Subject)
				_, _ = fmt.Fprintf(w, "From:    %s <%s>\n", detail.From.Name, detail.From.Email)
				if !detail.Date.IsZero() {
					_, _ = fmt.Fprintf(w, "Date:    %s\n", detail.Date.Local().Format("2006-01-02 15:04"))
				}
				_, _ = fmt.Fprintf(w, "Folder:  %s (UID %s)\n", detail.Folder, detail.UID)
				_, _ = fmt.Fprintln(w, "----------------------------------------")
				body := detail.TextBody
				if body == "" {
					body = detail.HTMLBody
				}
				_, err = fmt.Fprintln(w, body)
				return err
			})
		},
	}
	showCmd.Flags().StringVar(&showFolder, "folder", "INBOX", "Mailbox folder path")

	cmd.AddCommand(foldersCmd, listCmd, showCmd)
	return cmd
}
