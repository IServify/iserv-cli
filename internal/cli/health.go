package cli

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/IServify/iserv-go"
	"github.com/spf13/cobra"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/output"
)

// HealthProbe reports connectivity, item count, and latency for a single IServ module.
type HealthProbe struct {
	Module    string `json:"module"`
	Status    string `json:"status"`
	LatencyMS int64  `json:"latency_ms"`
	Detail    string `json:"detail"`
}

func newHealthCmd(st *runtimeState) *cobra.Command {
	return &cobra.Command{
		Use:     "health",
		Short:   "Run concurrent connectivity and latency probes across all 8 IServ modules",
		GroupID: "diagnostics",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return st.withClient(cmd.Context(), func(c client.IServClient) error {
				probes := runHealthProbes(cmd.Context(), c)
				rows := make([][]string, 0, len(probes))
				for _, p := range probes {
					rows = append(rows, []string{p.Module, p.Status, fmt.Sprintf("%dms", p.LatencyMS), p.Detail})
				}
				return output.WriteRows(cmd.OutOrStdout(), st.format, probes, []string{"MODULE", "STATUS", "LATENCY", "DETAIL"}, rows)
			})
		},
	}
}

func runHealthProbes(parent context.Context, c client.IServClient) []HealthProbe {
	type spec struct {
		name string
		fn   func(context.Context) (int, error)
	}
	specs := []spec{
		{"Profile", func(ctx context.Context) (int, error) {
			p, err := c.GetProfile(ctx)
			if err != nil || p == nil {
				return 0, err
			}
			return 1, nil
		}},
		{"Mail Folders", func(ctx context.Context) (int, error) {
			f, err := c.ListFolders(ctx)
			return len(f), err
		}},
		{"Groups", func(ctx context.Context) (int, error) {
			g, err := c.ListGroups(ctx)
			return len(g), err
		}},
		{"Files (/)", func(ctx context.Context) (int, error) {
			e, err := c.ListFiles(ctx, "/")
			return len(e), err
		}},
		{"Calendars", func(ctx context.Context) (int, error) {
			cal, err := c.ListCalendars(ctx)
			return len(cal), err
		}},
		{"Tasks", func(ctx context.Context) (int, error) {
			t, err := c.ListTasks(ctx, iserv.TaskStatusCurrent)
			return len(t), err
		}},
		{"Notifications", func(ctx context.Context) (int, error) {
			n, err := c.ListNotifications(ctx)
			return len(n), err
		}},
		{"Directory", func(ctx context.Context) (int, error) {
			u, err := c.SearchUsers(ctx, "a")
			return len(u), err
		}},
	}

	results := make([]HealthProbe, len(specs))
	const probeTimeout = 8 * time.Second
	var wg sync.WaitGroup
	for i, sp := range specs {
		wg.Go(func() {
			start := time.Now()
			ctx, cancel := context.WithTimeout(parent, probeTimeout)
			count, err := sp.fn(ctx)
			cancel()
			ms := time.Since(start).Milliseconds()
			switch {
			case err != nil:
				results[i] = HealthProbe{Module: sp.name, Status: "ERROR", LatencyMS: ms, Detail: err.Error()}
			case count == 0:
				results[i] = HealthProbe{Module: sp.name, Status: "EMPTY", LatencyMS: ms, Detail: "0 entries"}
			default:
				results[i] = HealthProbe{Module: sp.name, Status: "OK", LatencyMS: ms, Detail: fmt.Sprintf("%d items", count)}
			}
		})
	}
	wg.Wait()
	return results
}
