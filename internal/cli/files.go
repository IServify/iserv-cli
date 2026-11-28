package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
	"github.com/IServify/iserv-cli/internal/safeio"
)

func newFilesCmd(st *runtimeState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "files",
		Short:   "Browse and download IServ WebDAV files",
		GroupID: "portal",
	}

	lsCmd := &cobra.Command{
		Use:   "ls [path]",
		Short: "List files and directories at a WebDAV path (defaults to /)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "/"
			if len(args) == 1 {
				target = args[0]
			}
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				entries, err := c.ListFiles(cmd.Context(), target)
				if err != nil {
					return err
				}
				rows := make([][]string, 0, len(entries))
				for _, e := range entries {
					kind := "file"
					if e.IsDir {
						kind = "dir"
					}
					mod := ""
					if e.ModifiedAt != nil {
						mod = e.ModifiedAt.Local().Format("2006-01-02 15:04")
					}
					rows = append(rows, []string{kind, strconv.FormatInt(e.Size, 10), mod, e.Path})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, entries, []string{"TYPE", "SIZE", "MODIFIED", "PATH"}, rows)
			})
		},
	}

	var destDir string
	dlCmd := &cobra.Command{
		Use:   "download <remote-path>",
		Short: "Download a file from IServ WebDAV into a confined local directory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				dl, err := c.DownloadFile(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				defer func() { _ = dl.Body.Close() }()

				dir := destDir
				if dir == "" {
					dir = st.cfg.DownloadsDir
				}
				dest, n, err := safeio.WriteStream(dir, dl.FileName, dl.Body)
				if err != nil {
					return err
				}
				if st.format == output.FormatJSON {
					return output.WriteJSON(cmd.OutOrStdout(), map[string]any{
						"path":         dest,
						"bytes":        n,
						"content_type": dl.ContentType,
					})
				}
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "Downloaded %s (%d bytes)\n", dest, n)
				return err
			})
		},
	}
	dlCmd.Flags().StringVar(&destDir, "dir", "", "Destination directory (defaults to --downloads-dir)")

	cmd.AddCommand(lsCmd, dlCmd)
	return cmd
}
