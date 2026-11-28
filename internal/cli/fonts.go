package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/fonts"
	"github.com/IServify/iserv-cli/internal/output"
)

func newInstallFontsCmd(st *runtimeState) *cobra.Command {
	var archiveURL string
	var destDir string

	cmd := &cobra.Command{
		Use:     "install-fonts",
		Short:   "Install Symbols Nerd Font fallback glyphs for the TUI",
		Long:    "Downloads and installs the official NerdFontsSymbolsOnly fallback font into your user font directory and saves icon_set=nerd.",
		GroupID: "diagnostics",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, err := fonts.InstallSymbolsNerdFontFrom(cmd.Context(), archiveURL, destDir, nil)
			if err != nil {
				return err
			}
			saved := st.saved
			saved.IconSet = "nerd"
			presetLabel := "nerd (saved)"
			if saveErr := st.deps.SaveSaved(saved); saveErr != nil {
				presetLabel = "nerd (not saved)"
			}

			if st.format == output.FormatJSON {
				return output.WriteJSON(cmd.OutOrStdout(), res)
			}
			names := make([]string, 0, len(res.Files))
			for _, f := range res.Files {
				names = append(names, filepath.Base(f))
			}
			rows := [][]string{
				{"Directory", res.Dir},
				{"Installed Files", fmt.Sprintf("%d (%s)", len(names), names[0])},
				{"Font Cache Updated", fmt.Sprintf("%v", res.CacheUpdated)},
				{"Icon Preset", presetLabel},
			}
			if res.FontconfigPath != "" {
				rows = append(rows, []string{"Fontconfig Rule", res.FontconfigPath})
			}
			if res.TerminalConfigPath != "" {
				rows = append(rows, []string{"Terminal Config", res.TerminalConfigPath})
			}
			if res.NeedsRestart {
				rows = append(rows, []string{"Next Step", "Close all terminal windows and reopen to load Symbols Nerd Font"})
			}
			return output.WriteRows(cmd.OutOrStdout(), st.format, res, []string{"Field", "Value"}, rows)
		},
	}

	cmd.Flags().StringVar(&archiveURL, "url", fonts.SymbolsFontArchiveURL, "Archive URL for NerdFontsSymbolsOnly.zip")
	cmd.Flags().StringVar(&destDir, "dir", "", "Override destination font directory")
	return cmd
}
