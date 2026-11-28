// Package client defines the consumer-side IServ interface used by CLI commands
// and the interactive TUI, along with the production adapter over [iserv.Client].
package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/IServify/iserv-go"
)

// IServClient abstracts [*iserv.Client] at the consumer boundary for clean testing
// and decoupling between CLI/TUI presentation and HTTP transport.
type IServClient interface {
	Domain() string
	BaseURL() string
	Username() string
	Close(ctx context.Context) error

	GetProfile(ctx context.Context) (*iserv.Profile, error)
	GetAvatar(ctx context.Context) (*iserv.Avatar, error)
	ListFolders(ctx context.Context) ([]iserv.Folder, error)
	ListEmails(ctx context.Context, opts iserv.EmailListOptions) (*iserv.EmailPage, error)
	GetEmail(ctx context.Context, folder, uid string) (*iserv.EmailDetail, error)
	ListFiles(ctx context.Context, path string) ([]iserv.FileEntry, error)
	DownloadFile(ctx context.Context, path string) (*iserv.FileDownload, error)
	ListGroups(ctx context.Context) ([]iserv.Group, error)
	GetGroup(ctx context.Context, id string) (*iserv.GroupDetail, error)
	ListCalendars(ctx context.Context) ([]iserv.CalendarSource, error)
	ListEvents(ctx context.Context, opts iserv.CalendarEventsOptions) ([]iserv.CalendarEvent, error)
	ListTasks(ctx context.Context, status iserv.TaskStatus) ([]iserv.TaskSummary, error)
	GetTask(ctx context.Context, id string) (*iserv.TaskDetail, error)
	ListNotifications(ctx context.Context) ([]iserv.Notification, error)
	MarkNotificationRead(ctx context.Context, id string) error
	MarkAllNotificationsRead(ctx context.Context) error
	SearchUsers(ctx context.Context, query string) ([]iserv.DirectoryUser, error)
}

// ConnectFunc authenticates against an IServ server and returns an [IServClient].
type ConnectFunc func(ctx context.Context, domain, username, password string) (IServClient, error)

// SDKAdapter adapts [*iserv.Client] to [IServClient].
type SDKAdapter struct {
	Client *iserv.Client
}

var _ IServClient = (*SDKAdapter)(nil)

// Domain implements [IServClient].
func (a *SDKAdapter) Domain() string { return a.Client.Domain() }

// BaseURL implements [IServClient].
func (a *SDKAdapter) BaseURL() string { return a.Client.BaseURL() }

// Username implements [IServClient].
func (a *SDKAdapter) Username() string { return a.Client.Username() }

// Close implements [IServClient].
func (a *SDKAdapter) Close(ctx context.Context) error { return a.Client.Close(ctx) }

// GetProfile implements [IServClient].
func (a *SDKAdapter) GetProfile(ctx context.Context) (*iserv.Profile, error) {
	return a.Client.Profile.Get(ctx)
}

// GetAvatar implements [IServClient].
func (a *SDKAdapter) GetAvatar(ctx context.Context) (*iserv.Avatar, error) {
	return a.Client.Profile.Avatar(ctx)
}

// ListFolders implements [IServClient].
func (a *SDKAdapter) ListFolders(ctx context.Context) ([]iserv.Folder, error) {
	return a.Client.Email.Folders(ctx)
}

// ListEmails implements [IServClient].
func (a *SDKAdapter) ListEmails(ctx context.Context, opts iserv.EmailListOptions) (*iserv.EmailPage, error) {
	return a.Client.Email.List(ctx, opts)
}

// GetEmail implements [IServClient].
func (a *SDKAdapter) GetEmail(ctx context.Context, folder, uid string) (*iserv.EmailDetail, error) {
	return a.Client.Email.Get(ctx, folder, uid)
}

// ListFiles implements [IServClient].
func (a *SDKAdapter) ListFiles(ctx context.Context, path string) ([]iserv.FileEntry, error) {
	return a.Client.Files.List(ctx, path)
}

// DownloadFile implements [IServClient].
func (a *SDKAdapter) DownloadFile(ctx context.Context, path string) (*iserv.FileDownload, error) {
	return a.Client.Files.Download(ctx, path)
}

// ListGroups implements [IServClient].
func (a *SDKAdapter) ListGroups(ctx context.Context) ([]iserv.Group, error) {
	return a.Client.Groups.List(ctx)
}

// GetGroup implements [IServClient].
func (a *SDKAdapter) GetGroup(ctx context.Context, id string) (*iserv.GroupDetail, error) {
	return a.Client.Groups.Get(ctx, id)
}

// ListCalendars implements [IServClient].
func (a *SDKAdapter) ListCalendars(ctx context.Context) ([]iserv.CalendarSource, error) {
	return a.Client.Calendar.List(ctx)
}

// ListEvents implements [IServClient].
func (a *SDKAdapter) ListEvents(ctx context.Context, opts iserv.CalendarEventsOptions) ([]iserv.CalendarEvent, error) {
	return a.Client.Calendar.Events(ctx, opts)
}

// ListTasks implements [IServClient].
func (a *SDKAdapter) ListTasks(ctx context.Context, status iserv.TaskStatus) ([]iserv.TaskSummary, error) {
	return a.Client.Tasks.List(ctx, status)
}

// GetTask implements [IServClient].
func (a *SDKAdapter) GetTask(ctx context.Context, id string) (*iserv.TaskDetail, error) {
	return a.Client.Tasks.Get(ctx, id)
}

// ListNotifications implements [IServClient].
func (a *SDKAdapter) ListNotifications(ctx context.Context) ([]iserv.Notification, error) {
	return a.Client.Notifications.List(ctx)
}

// MarkNotificationRead implements [IServClient].
func (a *SDKAdapter) MarkNotificationRead(ctx context.Context, id string) error {
	return a.Client.Notifications.MarkRead(ctx, id)
}

// MarkAllNotificationsRead implements [IServClient].
func (a *SDKAdapter) MarkAllNotificationsRead(ctx context.Context) error {
	return a.Client.Notifications.MarkAllRead(ctx)
}

// SearchUsers implements [IServClient].
func (a *SDKAdapter) SearchUsers(ctx context.Context, query string) ([]iserv.DirectoryUser, error) {
	return a.Client.Directory.SearchUsers(ctx, query)
}

// NewConnector builds a [ConnectFunc] configured with timeout, TLS policy, and logger.
func NewConnector(timeout time.Duration, allowInsecureHTTP bool, logger *slog.Logger) ConnectFunc {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	return func(ctx context.Context, domain, username, password string) (IServClient, error) {
		opts := []iserv.Option{
			iserv.WithTimeout(timeout),
			iserv.WithAllowInsecureHTTP(allowInsecureHTTP),
		}
		if logger != nil {
			opts = append(opts, iserv.WithLogger(logger))
		}
		c, err := iserv.New(ctx, domain, username, password, opts...)
		if err != nil {
			return nil, FriendlyError(err)
		}
		return &SDKAdapter{Client: c}, nil
	}
}

// FriendlyError converts an [*iserv.Error] or sentinel into a concise user-facing message.
func FriendlyError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, iserv.ErrInvalidDomain):
		return fmt.Errorf("invalid school domain (%s): %w", iserv.ErrorCode(err), err)
	case errors.Is(err, iserv.ErrInvalidCredentials):
		return fmt.Errorf("invalid IServ username or password: %w", err)
	case errors.Is(err, iserv.ErrUnauthorized):
		return fmt.Errorf("iserv session expired or unauthorized: %w", err)
	case errors.Is(err, iserv.ErrForbidden):
		return fmt.Errorf("access denied by IServ: %w", err)
	case errors.Is(err, iserv.ErrNotFound):
		return fmt.Errorf("requested IServ resource not found: %w", err)
	case errors.Is(err, iserv.ErrUpstreamUnavailable):
		if sdkErr, ok := errors.AsType[*iserv.Error](err); ok && sdkErr != nil && sdkErr.StatusCode > 0 {
			return fmt.Errorf("iserv server unavailable (HTTP %d): %w", sdkErr.StatusCode, err)
		}
		return fmt.Errorf("could not reach IServ server: %w", err)
	default:
		return err
	}
}
