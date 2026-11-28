package cli

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/config"
	"github.com/IServify/iserv-cli/internal/tui"
)

func newTUICmd(st *runtimeState) *cobra.Command {
	return &cobra.Command{
		Use:     "tui",
		Short:   "Launch the interactive Bubble Tea terminal interface",
		GroupID: "interactive",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.launchTUI(cmd.Context())
		},
	}
}

func (st *runtimeState) launchTUI(ctx context.Context) error {
	return st.deps.RunTUI(ctx, st.cfg, st.saved, st.connector(), st.deps.SaveSaved)
}

func defaultRunTUI(
	ctx context.Context,
	cfg config.AppConfig,
	saved config.SavedConfig,
	connect client.ConnectFunc,
	saveFn func(config.SavedConfig) error,
) error {
	model := tui.NewModel(tui.Options{
		Context:          ctx,
		Domain:           cfg.Domain,
		Username:         cfg.Username,
		Password:         cfg.Password,
		InitialTheme:     cfg.Theme,
		InitialIconSet:   cfg.IconSet,
		InitialLang:      cfg.Language,
		InitialBookmarks: saved.Bookmarks,
		DownloadsDir:     cfg.DownloadsDir,
		ExportsDir:       cfg.ExportsDir,
		Connect:          connect,
		SaveCfg:          saveFn,
	})
	defer model.Close()

	prog := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion(), tea.WithContext(ctx))
	_, err := prog.Run()
	return err
}
