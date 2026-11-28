package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderCalendarSubBar() string {
	var listBtn, gridBtn string
	if !m.calGridMode {
		listBtn = m.theme.PillActive.Render("● " + m.tr("cal.list"))
		gridBtn = m.theme.PillInactive.Render(m.tr("cal.grid"))
	} else {
		listBtn = m.theme.PillInactive.Render(m.tr("cal.list"))
		gridBtn = m.theme.PillActive.Render("● " + m.tr("cal.grid"))
	}
	leftParts := []string{m.mark("calview:list", listBtn), m.mark("calview:grid", gridBtn)}
	maxLeftW := max(20, m.width-4)
	usedW := lipgloss.Width(leftParts[0]) + 1 + lipgloss.Width(leftParts[1])
	addLeft := func(part string) {
		pw := lipgloss.Width(part) + 1
		if usedW+pw > maxLeftW {
			return
		}
		leftParts = append(leftParts, part)
		usedW += pw
	}

	if !m.calGridMode {
		filters := []calTimeFilter{calFilterAll, calFilterUpcoming, calFilterWeek, calFilterMonth, calFilterPast}
		for _, f := range filters {
			p := m.theme.PillInactive.Render(f.label(m.lang))
			if f == m.calFilter {
				p = m.theme.PillActive.Render(f.label(m.lang))
			}
			addLeft(m.mark(fmt.Sprintf("calfilter:%d", int(f)), p))
		}
	}

	srcName := m.tr("cal.all_sources")
	if m.calSourceIdx > 0 && m.calSourceIdx <= len(m.calendars) {
		srcName = truncateVisual(m.calendars[m.calSourceIdx-1].Name, 14)
	}
	addLeft(m.mark("cal:picker", m.theme.BadgeTag.Render(srcName)))

	if m.width >= 106 {
		fc := m.theme.ActionChip.Render("/ " + m.tr("ft.filter"))
		if m.searchQuery != "" {
			fc = m.theme.ActionChipPrimary.Render("/ " + truncateVisual(m.searchQuery, 10) + " ×")
		}
		addLeft(m.mark("cal:filter", fc))
	}
	if m.width >= 120 {
		ec := m.theme.ActionChip.Render(m.tr("cal.exam_btn"))
		if idx := m.findExamCalendarIdx(); idx > 0 && m.calSourceIdx == idx {
			ec = m.theme.ActionChipPrimary.Render(m.tr("cal.exam_btn"))
		}
		addLeft(m.mark("cal:exam", ec))
	}
	if m.width >= 100 {
		addLeft(m.mark("cal:today", m.theme.ActionChip.Render(m.tr("cal.today"))))
	}

	spanText := fmt.Sprintf("%s → %s", m.calStart.Format("02.01.06"), m.calEnd.Format("02.01.06"))
	return m.joinSubBar(strings.Join(leftParts, " "), m.theme.SubtleText.Render(spanText))
}

type monthGridCell struct {
	date     time.Time
	inMonth  bool
	row, col int
}

func monthGridCells(refDate time.Time) []monthGridCell {
	firstOfMonth := time.Date(refDate.Year(), refDate.Month(), 1, 0, 0, 0, 0, refDate.Location())
	gridStart := firstOfMonth.AddDate(0, 0, -(int(firstOfMonth.Weekday())+6)%7)
	cells := make([]monthGridCell, 42)
	for i := range 42 {
		d := gridStart.AddDate(0, 0, i)
		cells[i] = monthGridCell{date: d, inMonth: d.Month() == refDate.Month() && d.Year() == refDate.Year(), row: i / 7, col: i % 7}
	}
	return cells
}

func (m Model) renderCalendarTab() string {
	if m.calGridMode {
		return m.renderCalendarMonthGrid()
	}
	items := m.filteredEvents()
	leftW, rightW, bodyH, stacked := m.splitDimensions()

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayEnd := todayStart.AddDate(0, 0, 1)

	listTitle := fmt.Sprintf("%s (%d/%d) · %s", m.tr("cal.events_hdr"), len(items), len(m.events), m.calFilter.label(m.lang))
	listLines := []string{m.renderPaneHeader(listTitle, m.eventCursor, len(items), leftW), ""}

	if len(items) == 0 {
		listLines = append(listLines, m.theme.MutedText.Render(m.tr("cal.empty")))
	} else {
		start, end := visibleWindow(m.eventCursor, len(items), max(3, bodyH-4))
		maxRowW := max(16, leftW-4)
		for i := start; i < end; i++ {
			ev := items[i]
			evStart, evEnd := ev.Start.Local(), ev.End.Local()
			if evEnd.IsZero() {
				evEnd = evStart
			}
			datePart, timePart := evStart.Format("02.01.06"), evStart.Format("15:04")
			if ev.AllDay {
				timePart = "ALLDAY"
			}
			const srcW = 9
			titleCol := padRightVisual(ev.Title, max(6, maxRowW-len(datePart)-len(timePart)-srcW-9))
			srcCol := fmt.Sprintf("%*s", srcW, truncateVisual(m.calendarSourceName(ev.CalendarID), srcW))

			isToday := !evStart.After(todayEnd) && !evEnd.Before(todayStart)
			isPast := evEnd.Before(todayStart)
			isCatppuccin := m.theme.Name == "Catppuccin"
			usePastStyle := isPast
			if isCatppuccin && !isToday {
				usePastStyle = !isPast
			}

			dot, dotCol := "●", m.theme.TabColor(tabCalendar)
			if isPast {
				dot = "○"
			}
			switch {
			case isToday:
				dotCol = m.theme.Cyan
			case usePastStyle:
				dotCol = m.theme.Subtle
			case isCatppuccin:
				dotCol = m.theme.Text
			}

			var row string
			switch {
			case i == m.eventCursor:
				icSt := m.theme.SelectedPrefixStyle(dotCol).Render(dot + " ")
				restW := max(10, maxRowW-3)
				row = m.selectedAccentBar() + icSt + m.theme.RowSelected.Width(restW).Render(truncateVisual(fmt.Sprintf("%s %-6s %s %s", datePart, timePart, titleCol, srcCol), restW))
			case usePastStyle:
				row = " " + lipgloss.NewStyle().Foreground(dotCol).Render(dot) + " " + m.theme.RowPast.Render(fmt.Sprintf("%s %-6s %s %s", datePart, timePart, titleCol, srcCol))
			default:
				srcStyle := m.theme.SubtleText
				if isCatppuccin && isPast {
					srcStyle = m.theme.MutedText
				}
				row = fmt.Sprintf(" %s %s %s %s %s",
					lipgloss.NewStyle().Foreground(dotCol).Render(dot),
					lipgloss.NewStyle().Foreground(dotCol).Bold(isToday).Render(datePart),
					m.theme.MutedText.Render(fmt.Sprintf("%-6s", timePart)),
					m.theme.RowNormal.Render(titleCol),
					srcStyle.Render(srcCol),
				)
			}
			listLines = append(listLines, m.mark(fmt.Sprintf("listrow:%d", i), row))
		}
	}
	leftPane := m.renderPane(true, leftW, bodyH, strings.Join(listLines, "\n"))

	var rightB strings.Builder
	availW := max(20, rightW-4)
	if len(items) > 0 && m.eventCursor < len(items) {
		ev := items[m.eventCursor]
		evStart, evEnd := ev.Start.Local(), ev.End.Local()
		if evEnd.IsZero() {
			evEnd = evStart
		}
		statusPill := m.theme.BadgeWarn.Render(m.tr("cal.upcoming"))
		if !evStart.After(todayEnd) && !evEnd.Before(todayStart) {
			statusPill = m.theme.BadgeDone.Render(m.tr("cal.today"))
		} else if evEnd.Before(todayStart) {
			statusPill = m.theme.ActionChip.Render(m.tr("cal.past"))
		}
		spanStr := fmt.Sprintf("%s · %s – %s", evStart.Format("Mon 02.01.2006"), evStart.Format("15:04"), evEnd.Format("15:04"))
		if ev.AllDay {
			spanStr = m.tr("cal.all_day") + " · " + evStart.Format("Mon 02.01.2006")
		}
		calName := nonEmptyOrDash(m.calendarSourceName(ev.CalendarID))
		pills := []string{statusPill, m.theme.GroupChip.Render(truncateVisual(calName, 18))}
		if ev.AllDay {
			pills = append(pills, m.theme.BadgeTag.Render(strings.ToUpper(m.tr("cal.all_day"))))
		}
		tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(m.theme.TabColor(tabCalendar)).Bold(true).Render(evStart.Format("02 Jan"))
		rightB.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, ev.Title, spanStr, pills, rightW) + "\n")
		rightB.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, rightW-6))) + "\n\n")
		rightB.WriteString(m.renderStatPair(m.tr("cal.location"), nonEmptyOrDash(ev.Location), m.tr("cal.calendar"), calName, m.theme.Text, m.theme.TabColor(tabCalendar), availW) + "\n\n")
		if len(ev.Categories) > 0 {
			catChips := make([]string, 0, len(ev.Categories))
			for _, cat := range ev.Categories {
				catChips = append(catChips, m.theme.BadgeTag.Render(cat))
			}
			rightB.WriteString(m.wrapStyledChips(catChips, max(20, availW-2)) + "\n\n")
		}
		if ev.Description != "" {
			rightB.WriteString(m.theme.SectionLabel.Render(m.tr("cal.notes")) + "\n" + wrapText(ev.Description, max(20, availW-2)) + "\n")
		}
	} else {
		rightB.WriteString(m.paneTitle(m.tr("cal.details")) + "\n\n" + m.theme.MutedText.Render(m.tr("cal.select")))
	}

	if len(m.calendars) > 0 {
		sourceCounts := make(map[string]int, len(m.calendars))
		for _, ev := range m.events {
			if ev.CalendarID != "" {
				sourceCounts[ev.CalendarID]++
			}
		}
		rightB.WriteString("\n" + m.theme.SectionLabel.Render(m.tr("cal.sources")) + "\n")
		srcChips := make([]string, 0, len(m.calendars))
		for i, c := range m.calendars {
			lbl := fmt.Sprintf("%s (%d)", c.Name, sourceCounts[c.ID])
			ch := m.theme.GroupChip.Render(lbl)
			if m.calSourceIdx-1 == i {
				ch = m.theme.PillActive.Render("● " + lbl)
			}
			srcChips = append(srcChips, m.mark(fmt.Sprintf("calsrc:%d", i+1), ch))
		}
		rightB.WriteString(m.wrapStyledChips(srcChips, max(20, availW-2)) + "\n")
	}

	rightPane := m.renderPane(false, rightW, bodyH, rightB.String())
	if stacked {
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m Model) renderCalendarMonthGrid() string {
	leftW, rightW, bodyH, stacked := m.splitDimensions()
	ref := m.calGridDate
	if ref.IsZero() {
		ref = time.Now()
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	cellW := max(4, min(6, (leftW-4)/7))
	gridHeader := fmt.Sprintf("%s  %s  %s",
		m.mark("calgrid:prev", m.theme.ActionChip.Render("◀")),
		lipgloss.NewStyle().Foreground(m.theme.TabColor(tabCalendar)).Bold(true).Render(ref.Format("January 2006")),
		m.mark("calgrid:next", m.theme.ActionChip.Render("▶")),
	)

	var wdRow strings.Builder
	for _, wd := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
		wdRow.WriteString(padRightVisual(" "+wd, cellW))
	}
	gridLines := make([]string, 0, 12)
	gridLines = append(gridLines,
		gridHeader, "",
		m.theme.SectionLabel.Render(wdRow.String()),
		m.theme.Divider.Render(strings.Repeat("─", max(20, cellW*7))),
	)

	cells := monthGridCells(ref)
	for row := range 6 {
		var rowB strings.Builder
		for col := range 7 {
			c := cells[row*7+col]
			dayEvs := m.eventsOnDate(c.date)
			dot := " "
			if len(dayEvs) > 0 {
				dot = "•"
			}
			cellText := padRightVisual(fmt.Sprintf(" %2d%s", c.date.Day(), dot), cellW)
			isSelected := c.date.Year() == ref.Year() && c.date.Month() == ref.Month() && c.date.Day() == ref.Day()
			isToday := c.date.Year() == today.Year() && c.date.Month() == today.Month() && c.date.Day() == today.Day()

			var rendered string
			switch {
			case isSelected:
				st := m.theme.TabActive.Padding(0, 0)
				if m.theme.Name == "Catppuccin" {
					st = st.Underline(true)
				}
				rendered = st.Render(cellText)
			case isToday:
				rendered = lipgloss.NewStyle().Foreground(m.theme.Cyan).Bold(true).Render(cellText)
			case !c.inMonth:
				rendered = m.theme.SubtleText.Render(cellText)
			case len(dayEvs) > 0:
				rendered = lipgloss.NewStyle().Foreground(m.theme.TabColor(tabCalendar)).Bold(true).Render(cellText)
			default:
				rendered = m.theme.RowNormal.Render(cellText)
			}
			rowB.WriteString(m.mark(fmt.Sprintf("calday:%04d-%02d-%02d", c.date.Year(), int(c.date.Month()), c.date.Day()), rendered))
		}
		gridLines = append(gridLines, rowB.String())
	}
	gridLines = append(gridLines, "", m.theme.SubtleText.Render(m.tr("cal.grid_hint")))
	leftPane := m.renderPane(true, leftW, bodyH, strings.Join(gridLines, "\n"))

	dayEvs := m.eventsOnDate(ref)
	var rightB strings.Builder
	availW := max(20, rightW-4)
	tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(m.theme.TabColor(tabCalendar)).Bold(true).Render(ref.Format("02 Jan"))
	rightB.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, ref.Format("Monday, 02 Jan 2006"), m.tr("cal.day_agenda"), []string{m.theme.BadgeTag.Render(fmt.Sprintf(m.tr("cal.events_count"), len(dayEvs)))}, rightW) + "\n")
	rightB.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, rightW-6))) + "\n\n")

	if len(dayEvs) == 0 {
		rightB.WriteString(m.theme.MutedText.Render(m.tr("cal.no_day_ev")))
	} else {
		calIc, calCol := SemanticIcon("calendar", m.theme, m.iconSet)
		for i, ev := range dayEvs {
			when := ev.Start.Local().Format("15:04")
			if ev.AllDay {
				when = m.tr("cal.all_day")
			}
			line := fmt.Sprintf("%-7s  %s", when, truncateVisual(ev.Title, max(12, availW-14)))
			if i == m.calDayEvCursor {
				icSt := m.theme.SelectedPrefixStyle(calCol).Render(calIc + " ")
				rightB.WriteString(m.selectedAccentBar() + icSt + m.theme.RowSelected.Width(max(10, availW-4)).Render(line) + "\n")
			} else {
				rightB.WriteString(" " + lipgloss.NewStyle().Foreground(calCol).Render(calIc) + " " + m.theme.RowNormal.Render(line) + "\n")
			}
			if src := m.calendarSourceName(ev.CalendarID); ev.Location != "" || src != "" {
				rightB.WriteString(m.theme.SubtleText.Render(truncateVisual(strings.TrimSpace(fmt.Sprintf("    %s   %s", nonEmptyOrDash(ev.Location), src)), availW)) + "\n")
			}
		}
	}

	rightPane := m.renderPane(false, rightW, bodyH, rightB.String())
	if stacked {
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}
