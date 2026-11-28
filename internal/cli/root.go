// Package cli implements the Cobra command tree for iserv-cli, supporting both
// scriptable non-interactive subcommands and the interactive Bubble Tea TUI.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/IServify/iserv-go"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/IServify/iserv-cli/internal/buildinfo"
	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/config"
	"github.com/IServify/iserv-cli/internal/output"
	"github.com/IServify/iserv-cli/internal/safeio"
)

// Exit codes following POSIX / Go CLI conventions.
const (
	ExitOK        = 0
	ExitError     = 1
	ExitUsage     = 2
	ExitInterrupt = 130
)

// UsageError marks invalid CLI arguments or missing required credentials (exit code 2).
type UsageError struct {
	Err error
}

// Error implements the error interface.
func (e *UsageError) Error() string { return e.Err.Error() }

// Unwrap returns the underlying usage error.
func (e *UsageError) Unwrap() error { return e.Err }

func usageErrorf(format string, args ...any) error {
	return &UsageError{Err: fmt.Errorf(format, args...)}
}

// ExitCode maps an error returned by [Execute] to a standard process exit code.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	if errors.Is(err, context.Canceled) {
		return ExitInterrupt
	}
	if _, ok := errors.AsType[*UsageError](err); ok {
		return ExitUsage
	}
	return ExitError
}

// Dependencies injects external boundaries (I/O, SDK factory, config persistence,
// TUI runner) into [NewRootCmd] for clean testing and zero global state.
type Dependencies struct {
	Stdin         io.Reader
	Stdout        io.Writer
	Stderr        io.Writer
	Connect       client.ConnectFunc
	LoadSaved     func() config.SavedConfig
	SaveSaved     func(config.SavedConfig) error
	RunTUI        func(ctx context.Context, cfg config.AppConfig, saved config.SavedConfig, connect client.ConnectFunc, saveFn func(config.SavedConfig) error) error
	DefaultCfgDir string
}

type runtimeState struct {
	deps      Dependencies
	cfgFile   string
	cfg       config.AppConfig
	saved     config.SavedConfig
	format    output.Format
	logger    *slog.Logger
	logCloser io.Closer
}

// NewRootCmd constructs a fresh, isolated root [*cobra.Command] tree.
func NewRootCmd(deps Dependencies) *cobra.Command {
	if deps.LoadSaved == nil {
		deps.LoadSaved = config.LoadSaved
	}
	if deps.SaveSaved == nil {
		deps.SaveSaved = config.SaveSaved
	}
	if deps.RunTUI == nil {
		deps.RunTUI = defaultRunTUI
	}

	st := &runtimeState{deps: deps}

	root := &cobra.Command{
		Use:   "iserv-cli",
		Short: "Interactive TUI and scriptable CLI for IServ school portals",
		Long: `iserv-cli provides both a rich interactive terminal UI (Bubble Tea) and
scriptable subcommands for IServ profile, email, WebDAV files, groups,
calendar, assignments, notifications, directory search, and health checks.

Running 'iserv-cli' with no subcommand launches the interactive TUI.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       buildinfo.Current().Version,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return st.initRuntime(cmd)
		},
		PersistentPostRunE: func(_ *cobra.Command, _ []string) error {
			if st.logCloser != nil {
				return st.logCloser.Close()
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.launchTUI(cmd.Context())
		},
	}

	if deps.Stdin != nil {
		root.SetIn(deps.Stdin)
	}
	if deps.Stdout != nil {
		root.SetOut(deps.Stdout)
	}
	if deps.Stderr != nil {
		root.SetErr(deps.Stderr)
	}

	pf := root.PersistentFlags()
	pf.StringVar(&st.cfgFile, "config", "", "Path to YAML/JSON configuration file")
	pf.String("domain", "", "IServ school domain or base URL (env: ISERV_DOMAIN)")
	pf.String("username", "", "IServ username (env: ISERV_USERNAME)")
	pf.String("password", "", "IServ password (prefer env: ISERV_PASSWORD)")
	pf.StringP("output", "o", "table", "Output format: table, json, or plain")
	pf.Duration("timeout", 20*time.Second, "Per-request HTTP timeout")
	pf.Bool("allow-insecure-http", false, "Allow http:// and localhost targets (development/testing only)")
	pf.String("debug-log", "", "Write sanitized SDK debug logs to a 0600 file")
	pf.String("theme", "Catppuccin", "TUI theme preset: Catppuccin or Dracula")
	pf.String("icons", "auto", "TUI icon set: auto, unicode, emoji, or nerd")
	pf.String("lang", "en", "TUI language: en, ru, or de")
	pf.String("downloads-dir", safeio.DefaultDownloadsDir, "Directory for downloaded WebDAV files")
	pf.String("exports-dir", safeio.DefaultExportsDir, "Directory for exported ICS/JSON/CSV files")
	pf.Bool("no-color", false, "Disable ANSI color styling (also honors NO_COLOR)")

	registerStaticCompletion(root, "output", []string{"table", "json", "plain"})
	registerStaticCompletion(root, "theme", []string{"Catppuccin", "Dracula"})
	registerStaticCompletion(root, "icons", []string{"auto", "unicode", "emoji", "nerd"})
	registerStaticCompletion(root, "lang", []string{"en", "ru", "de"})

	// Register command groups before adding subcommands.
	root.AddGroup(
		&cobra.Group{ID: "interactive", Title: "Interactive Workspace:"},
		&cobra.Group{ID: "portal", Title: "IServ Portal Commands:"},
		&cobra.Group{ID: "diagnostics", Title: "Diagnostics & Utilities:"},
	)

	root.AddCommand(
		newTUICmd(st),
		newProfileCmd(st),
		newMailCmd(st),
		newFilesCmd(st),
		newGroupsCmd(st),
		newCalendarCmd(st),
		newTasksCmd(st),
		newNotificationsCmd(st),
		newDirectoryCmd(st),
		newHealthCmd(st),
		newInstallFontsCmd(st),
		newVersionCmd(st),
	)

	return root
}

// Execute runs the CLI with ctx and returns any execution error without exiting the process.
func Execute(ctx context.Context, args []string, deps Dependencies) error {
	cmd := NewRootCmd(deps) //nolint:contextcheck // context is propagated via cmd.ExecuteContext(ctx)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(ctx)
	if err != nil {
		// Classify Cobra flag/argument errors as UsageError (exit code 2).
		if isCobraUsageError(err) {
			return &UsageError{Err: err}
		}
		return err
	}
	return nil
}

func isCobraUsageError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "unknown flag:") ||
		strings.Contains(msg, "unknown shorthand flag:") ||
		strings.Contains(msg, "accepts ") ||
		strings.Contains(msg, "requires at least") ||
		strings.Contains(msg, "invalid argument") ||
		strings.Contains(msg, "unknown command")
}

func (st *runtimeState) initRuntime(cmd *cobra.Command) error {
	st.saved = st.deps.LoadSaved()

	cfg, err := config.Load(viper.New(), cmd.Flags(), config.LoaderOptions{
		ConfigFile:    st.cfgFile,
		SavedState:    &st.saved,
		DefaultCfgDir: st.deps.DefaultCfgDir,
	})
	if err != nil {
		return usageErrorf("%w", err)
	}
	format, err := output.ParseFormat(cfg.Output)
	if err != nil {
		return usageErrorf("%w", err)
	}
	st.cfg = cfg
	st.format = format

	if err := st.setupLogger(cfg.DebugLog); err != nil {
		return err
	}
	return nil
}

func (st *runtimeState) setupLogger(debugPath string) error {
	if strings.TrimSpace(debugPath) == "" {
		st.logger = slog.New(slog.DiscardHandler)
		return nil
	}
	f, err := os.OpenFile(debugPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) // #nosec G304 -- user-provided --debug-log path
	if err != nil {
		return fmt.Errorf("opening debug log %q: %w", debugPath, err)
	}
	st.logCloser = f
	st.logger = iserv.NewLogger(f, slog.LevelDebug)
	return nil
}

func (st *runtimeState) connector() client.ConnectFunc {
	if st.deps.Connect != nil {
		return st.deps.Connect
	}
	return client.NewConnector(st.cfg.Timeout, st.cfg.AllowInsecureHTTP, st.logger)
}

func (st *runtimeState) connect(ctx context.Context) (client.IServClient, error) {
	if st.cfg.Domain == "" {
		return nil, usageErrorf("missing school domain: pass --domain or set ISERV_DOMAIN")
	}
	if st.cfg.Username == "" {
		return nil, usageErrorf("missing username: pass --username or set ISERV_USERNAME")
	}
	if st.cfg.Password == "" {
		return nil, usageErrorf("missing password: set ISERV_PASSWORD (or pass --password)")
	}
	return st.connector()(ctx, st.cfg.Domain, st.cfg.Username, st.cfg.Password)
}

func (st *runtimeState) withClient(ctx context.Context, fn func(client.IServClient) error) error {
	c, err := st.connect(ctx)
	if err != nil {
		return err
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		if closeErr := c.Close(closeCtx); closeErr != nil && st.logger != nil {
			st.logger.Debug("client close failed", "error", closeErr)
		}
		cancel()
	}()
	return fn(c)
}

func registerStaticCompletion(cmd *cobra.Command, flag string, values []string) {
	if err := cmd.RegisterFlagCompletionFunc(flag, func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return values, cobra.ShellCompDirectiveNoFileComp
	}); err != nil {
		return
	}
}
