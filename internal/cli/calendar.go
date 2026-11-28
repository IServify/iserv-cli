package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/IServify/iserv-go"
	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
	"github.com/IServify/iserv-cli/internal/safeio"
)

func newCalendarCmd(st *runtimeState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "calendar",
		Short:   "List IServ calendar sources and scheduled events",
		GroupID: "portal",
	}

	sourcesCmd := &cobra.Command{
		Use:   "sources",
		Short: "List available calendar sources",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				sources, err := c.ListCalendars(cmd.Context())
				if err != nil {
					return err
				}
				rows := make([][]string, 0, len(sources))
				for _, s := range sources {
					rows = append(rows, []string{s.ID, s.Name, s.Type, strconv.FormatBool(s.ReadOnly)})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, sources, []string{"ID", "NAME", "TYPE", "READ ONLY"}, rows)
			})
		},
	}

	var (
		startStr  string
		endStr    string
		sourceID  string
		exportFmt string
	)
	eventsCmd := &cobra.Command{
		Use:   "events",
		Short: "List or export calendar events in a date window",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var start, end time.Time
			if startStr != "" {
				parsed, err := time.Parse("2006-01-02", startStr)
				if err != nil {
					return usageErrorf("invalid --start date %q (expected YYYY-MM-DD)", startStr)
				}
				start = parsed.UTC()
			}
			if endStr != "" {
				parsed, err := time.Parse("2006-01-02", endStr)
				if err != nil {
					return usageErrorf("invalid --end date %q (expected YYYY-MM-DD)", endStr)
				}
				end = parsed.UTC()
			}
			exp := strings.ToLower(strings.TrimSpace(exportFmt))
			if exp != "" && exp != "ics" && exp != "json" {
				return usageErrorf("unsupported --export format %q (expected ics or json)", exportFmt)
			}

			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				events, err := c.ListEvents(cmd.Context(), iserv.CalendarEventsOptions{
					Start:    start,
					End:      end,
					SourceID: sourceID,
				})
				if err != nil {
					return err
				}

				if exp != "" {
					var dest string
					if exp == "ics" {
						dest, err = safeio.ExportEventsICS(st.cfg.ExportsDir, events)
					} else {
						dest, err = safeio.ExportJSON(st.cfg.ExportsDir, "iserv-calendar", events)
					}
					if err != nil {
						return err
					}
					if st.format == output.FormatJSON {
						return output.WriteJSON(cmd.OutOrStdout(), map[string]any{"path": dest, "count": len(events)})
					}
					_, err = fmt.Fprintf(cmd.OutOrStdout(), "Exported %d events to %s\n", len(events), dest)
					return err
				}

				rows := make([][]string, 0, len(events))
				for _, ev := range events {
					when := ev.Start.Local().Format("2006-01-02 15:04")
					if ev.AllDay {
						when = ev.Start.Local().Format("2006-01-02") + " (all-day)"
					}
					rows = append(rows, []string{when, ev.Title, ev.Location, ev.CalendarID})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, events, []string{"START", "TITLE", "LOCATION", "CALENDAR"}, rows)
			})
		},
	}
	eventsCmd.Flags().StringVar(&startStr, "start", "", "Start date (YYYY-MM-DD)")
	eventsCmd.Flags().StringVar(&endStr, "end", "", "End date (YYYY-MM-DD)")
	eventsCmd.Flags().StringVar(&sourceID, "source", "", "Filter by calendar source ID")
	eventsCmd.Flags().StringVar(&exportFmt, "export", "", "Export events to --exports-dir (ics or json)")

	cmd.AddCommand(sourcesCmd, eventsCmd)
	return cmd
}
