package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
	"github.com/IServify/iserv-cli/internal/safeio"
)

func newProfileCmd(st *runtimeState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "profile",
		Short:   "Show the authenticated user's IServ profile",
		GroupID: "portal",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				prof, err := c.GetProfile(cmd.Context())
				if err != nil {
					return err
				}
				rows := [][]string{
					{"Username", prof.Username},
					{"Full Name", prof.FullName},
					{"Email", prof.Email},
					{"School Domain", prof.SchoolDomain},
					{"Groups", strings.Join(prof.Groups, ", ")},
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, prof, []string{"FIELD", "VALUE"}, rows)
			})
		},
	}

	var outDir string
	avatarCmd := &cobra.Command{
		Use:   "avatar",
		Short: "Download the authenticated user's avatar image",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				av, err := c.GetAvatar(cmd.Context())
				if err != nil {
					return err
				}
				ext := ".bin"
				switch strings.ToLower(av.ContentType) {
				case "image/png":
					ext = ".png"
				case "image/jpeg":
					ext = ".jpg"
				case "image/webp":
					ext = ".webp"
				case "image/gif":
					ext = ".gif"
				}
				dir := outDir
				if dir == "" {
					dir = st.cfg.DownloadsDir
				}
				dest, err := safeio.WriteBytes(dir, c.Username()+"-avatar"+ext, av.Data)
				if err != nil {
					return err
				}
				if st.format == output.FormatJSON {
					return output.WriteJSON(cmd.OutOrStdout(), map[string]any{
						"path":         dest,
						"content_type": av.ContentType,
						"bytes":        len(av.Data),
					})
				}
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "Saved avatar to %s (%d bytes, %s)\n", dest, len(av.Data), av.ContentType)
				return err
			})
		},
	}
	avatarCmd.Flags().StringVar(&outDir, "dir", "", "Destination directory (defaults to --downloads-dir)")

	cmd.AddCommand(avatarCmd)
	return cmd
}
