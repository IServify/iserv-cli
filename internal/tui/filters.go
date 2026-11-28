package tui

import (
	"strings"
	"time"

	"github.com/IServify/iserv-go"
)

func (m *Model) applyCalendarFilter(f calTimeFilter) {
	m.calFilter = f
	switch f {
	case calFilterAll:
		m.eventCursor = m.firstUpcomingEventIdx()
	case calFilterPast:
		pastItems := m.filteredEvents()
		m.eventCursor = max(0, len(pastItems)-1)
	default:
		m.eventCursor = 0
	}
}

func (m Model) firstUpcomingEventIdx() int {
	items := m.filteredEvents()
	if len(items) == 0 {
		return 0
	}
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for i, ev := range items {
		end := ev.End.Local()
		start := ev.Start.Local()
		if !end.Before(todayStart) || !start.Before(todayStart) {
			return i
		}
	}
	return 0
}

func (m Model) eventsOnDate(day time.Time) []iserv.CalendarEvent {
	dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	dayEnd := dayStart.AddDate(0, 0, 1)

	var sourceFilter *iserv.CalendarSource
	if m.calSourceIdx > 0 && m.calSourceIdx <= len(m.calendars) {
		src := m.calendars[m.calSourceIdx-1]
		sourceFilter = &src
	}

	q := strings.ToLower(strings.TrimSpace(m.searchQuery))
	var out []iserv.CalendarEvent
	for _, ev := range m.events {
		if sourceFilter != nil && ev.CalendarID != sourceFilter.ID && !strings.EqualFold(ev.CalendarID, sourceFilter.Name) {
			continue
		}
		evStart := ev.Start.Local()
		evEnd := ev.End.Local()
		if evEnd.IsZero() {
			evEnd = evStart
		}
		if q != "" && !m.eventMatchesQuery(ev, evStart, q) {
			continue
		}
		if evStart.Before(dayEnd) && !evEnd.Before(dayStart) {
			out = append(out, ev)
		}
	}
	return out
}

func (m Model) nextUpcomingEvent() (iserv.CalendarEvent, bool) {
	now := time.Now()
	for _, ev := range m.events {
		end := ev.End.Local()
		if end.IsZero() {
			end = ev.Start.Local()
		}
		if !end.Before(now) {
			return ev, true
		}
	}
	return iserv.CalendarEvent{}, false
}

func (m Model) filteredEmails() []iserv.EmailSummary {
	if m.searchQuery == "" {
		return m.emails
	}
	q := strings.ToLower(m.searchQuery)
	var out []iserv.EmailSummary
	for _, em := range m.emails {
		if strings.Contains(strings.ToLower(em.Subject), q) ||
			strings.Contains(strings.ToLower(em.From.Name), q) ||
			strings.Contains(strings.ToLower(em.From.Email), q) {
			out = append(out, em)
		}
	}
	return out
}

func (m Model) filteredFiles() []iserv.FileEntry {
	if m.searchQuery == "" {
		return m.files
	}
	q := strings.ToLower(m.searchQuery)
	var out []iserv.FileEntry
	for _, f := range m.files {
		if strings.Contains(strings.ToLower(f.Name), q) {
			out = append(out, f)
		}
	}
	return out
}

func (m Model) filteredGroups() []iserv.Group {
	if m.searchQuery == "" {
		return m.groups
	}
	q := strings.ToLower(m.searchQuery)
	var out []iserv.Group
	for _, g := range m.groups {
		if strings.Contains(strings.ToLower(g.Name), q) ||
			strings.Contains(strings.ToLower(g.Description), q) {
			out = append(out, g)
		}
	}
	return out
}

func (m Model) filteredEvents() []iserv.CalendarEvent {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekEnd := todayStart.AddDate(0, 0, 8)
	monthEnd := todayStart.AddDate(0, 0, 31)

	var sourceFilter *iserv.CalendarSource
	if m.calSourceIdx > 0 && m.calSourceIdx <= len(m.calendars) {
		src := m.calendars[m.calSourceIdx-1]
		sourceFilter = &src
	}

	q := strings.ToLower(strings.TrimSpace(m.searchQuery))
	var out []iserv.CalendarEvent
	for _, ev := range m.events {
		evStart := ev.Start.Local()
		evEnd := ev.End.Local()
		if evEnd.IsZero() {
			evEnd = evStart
		}

		switch m.calFilter {
		case calFilterUpcoming:
			if evEnd.Before(todayStart) {
				continue
			}
		case calFilterWeek:
			if evEnd.Before(todayStart) || !evStart.Before(weekEnd) {
				continue
			}
		case calFilterMonth:
			if evEnd.Before(todayStart) || !evStart.Before(monthEnd) {
				continue
			}
		case calFilterPast:
			if !evEnd.Before(todayStart) {
				continue
			}
		default:
		}

		if sourceFilter != nil && ev.CalendarID != sourceFilter.ID && !strings.EqualFold(ev.CalendarID, sourceFilter.Name) {
			continue
		}
		if q != "" && !m.eventMatchesQuery(ev, evStart, q) {
			continue
		}
		out = append(out, ev)
	}
	return out
}

func (m Model) eventMatchesQuery(ev iserv.CalendarEvent, evStart time.Time, q string) bool {
	srcName := m.calendarSourceName(ev.CalendarID)
	dateStr := evStart.Format("02.01.2006 2006-01-02")
	return strings.Contains(strings.ToLower(ev.Title), q) ||
		strings.Contains(strings.ToLower(ev.Location), q) ||
		strings.Contains(strings.ToLower(ev.Description), q) ||
		strings.Contains(strings.ToLower(srcName), q) ||
		strings.Contains(strings.ToLower(strings.Join(ev.Categories, " ")), q) ||
		strings.Contains(dateStr, q)
}

func (m Model) filteredTasks() []iserv.TaskSummary {
	if m.searchQuery == "" {
		return m.tasks
	}
	q := strings.ToLower(m.searchQuery)
	var out []iserv.TaskSummary
	for _, t := range m.tasks {
		if strings.Contains(strings.ToLower(t.Title), q) ||
			strings.Contains(strings.ToLower(strings.Join(t.Tags, " ")), q) {
			out = append(out, t)
		}
	}
	return out
}

func (m Model) filteredNotifications() []iserv.Notification {
	q := strings.ToLower(strings.TrimSpace(m.searchQuery))
	var out []iserv.Notification
	for _, n := range m.notifications {
		if m.notifUnreadOnly && n.Read {
			continue
		}
		if q != "" {
			if !strings.Contains(strings.ToLower(n.Title), q) &&
				!strings.Contains(strings.ToLower(n.Message), q) &&
				!strings.Contains(strings.ToLower(n.Module), q) {
				continue
			}
		}
		out = append(out, n)
	}
	return out
}

func (m Model) mergeLocalDirectoryUsers(query string, remote []iserv.DirectoryUser) []iserv.DirectoryUser {
	q := strings.ToLower(strings.TrimSpace(query))
	seen := make(map[string]struct{})
	var out []iserv.DirectoryUser

	add := func(u iserv.DirectoryUser) {
		key := strings.ToLower(firstNonEmpty(u.Account, u.Email, u.FullName))
		if key == "" {
			return
		}
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		out = append(out, u)
	}
	for _, u := range remote {
		add(u)
	}
	if m.groupDetail != nil {
		for _, mem := range m.groupDetail.Members {
			if q == "" || strings.Contains(strings.ToLower(mem.FullName+" "+mem.Username+" "+mem.Email), q) {
				add(iserv.DirectoryUser{
					Account:  mem.Username,
					FullName: mem.FullName,
					Email:    mem.Email,
					Role:     mem.Role,
					Groups:   []string{m.groupDetail.Name},
				})
			}
		}
	}
	for _, em := range m.emails {
		if q == "" || strings.Contains(strings.ToLower(em.From.Name+" "+em.From.Email), q) {
			acct := em.From.Email
			if before, _, ok := strings.Cut(acct, "@"); ok && before != "" {
				acct = before
			}
			add(iserv.DirectoryUser{
				Account:  acct,
				FullName: em.From.Name,
				Email:    em.From.Email,
				Role:     "Mail Contact",
			})
		}
	}
	return out
}
