package tui

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/IServify/iserv-go"
	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderProfileTab() string {
	leftW, rightW, bodyH, stacked := m.splitDimensions()
	if m.profile == nil {
		return m.renderPane(true, max(20, m.width-2), bodyH, m.theme.MutedText.Render(m.tr("prof.loading")))
	}

	p := m.profile
	avatar := m.theme.AvatarTile.Render(initialsFromName(p.FullName, p.Username))
	metaCol := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(m.theme.Text).Bold(true).Render(nonEmptyOrDash(p.FullName)),
		m.theme.UserBadge.Render("@"+nonEmptyOrDash(p.Username))+"  "+lipgloss.NewStyle().Foreground(m.theme.Green).Bold(true).Render(m.tr("prof.connected")),
		m.theme.MutedText.Render(nonEmptyOrDash(p.Email)),
	)
	identityCard := lipgloss.JoinHorizontal(lipgloss.Center, avatar, "  ", metaCol)

	portalLbl := m.tr("prof.portal")
	nextLbl := m.tr("prof.next") + ":"
	lblW := max(lipgloss.Width(portalLbl), lipgloss.Width(nextLbl))
	rowAvailW := max(24, leftW-6)
	if stacked {
		rowAvailW = max(24, m.width-8)
	}

	portalPrefix := m.theme.SectionLabel.Render(padRightVisual(portalLbl, lblW)) + " "
	domBadge := m.theme.BadgeTag.Render(truncateVisual(nonEmptyOrDash(p.SchoolDomain), max(12, rowAvailW-lblW-4)))
	setChip := m.mark("profile:settings", m.theme.GroupChip.Render(m.themeName+" · "+IconSetShort(m.iconSet)+" ▾"))
	domainLine := portalPrefix + domBadge + " " + setChip
	if lipgloss.Width(domainLine) > rowAvailW {
		domainLine = portalPrefix + domBadge + "\n" + strings.Repeat(" ", lblW+1) + setChip
	}

	statW := max(12, (leftW-10)/2)
	if stacked {
		statW = max(12, (m.width-12)/2)
	}
	statCard := func(tab Tab, val string) string {
		return m.theme.StatCard.Width(statW).Render(
			m.theme.MutedText.Render(m.trTab(tab)) + "\n" + lipgloss.NewStyle().Foreground(m.theme.TabColor(tab)).Bold(true).Render(val),
		)
	}
	statsGrid := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top, statCard(tabEmail, m.formatStatCount(m.emailsLoaded, len(m.emails))), " ", statCard(tabGroups, m.formatStatCount(true, max(len(p.Groups), len(m.groups))))),
		lipgloss.JoinHorizontal(lipgloss.Top, statCard(tabCalendar, m.formatStatCount(m.calLoaded, len(m.events))), " ", statCard(tabTasks, m.formatStatCount(m.tasksLoaded, len(m.tasks)))),
	)

	nextEventLine := ""
	if ev, ok := m.nextUpcomingEvent(); ok {
		rel := time.Until(ev.Start.Local()).Round(time.Minute)
		relStr := ev.Start.Local().Format("02.01 15:04")
		if rel > 0 && rel < 48*time.Hour {
			relStr = fmt.Sprintf("%s (%s)", rel.String(), ev.Start.Local().Format("15:04"))
		} else if rel <= 0 {
			relStr = m.tr("prof.happening_now")
		}
		maxNextW := max(16, leftW-lblW-10)
		if stacked {
			maxNextW = max(16, m.width-lblW-12)
		}
		nextVal := fmt.Sprintf("%s · %s", truncateVisual(ev.Title, max(12, maxNextW-lipgloss.Width(relStr)-3)), relStr)
		nextEventLine = m.theme.SectionLabel.Render(padRightVisual(nextLbl, lblW)) + " " + m.theme.BadgeTag.Render(truncateVisual(nextVal, maxNextW))
	}

	groupList := m.profileGroupList()
	inGroups := m.profileFocusGroups || len(m.bookmarks) == 0

	buildGroupsBlock := func(maxW int) string {
		if len(groupList) == 0 {
			return m.theme.MutedText.Render(m.tr("prof.groups_empty"))
		}
		grpSel := clampIdx(m.profileGroupCursor, len(groupList))
		chips := make([]string, 0, len(groupList))
		for i, g := range groupList {
			lbl := truncateVisual(g, max(8, maxW-4))
			ch := m.theme.GroupChip.Render(lbl)
			if inGroups && i == grpSel {
				ch = m.theme.SelectedChipStyle(m.theme.TabColor(tabGroups)).Render("▸ " + lbl)
			}
			chips = append(chips, m.mark(fmt.Sprintf("profilegroup:%d", i), ch))
		}
		return m.wrapStyledChips(chips, maxW) + "\n" + m.theme.SubtleText.Render(truncateVisual(m.tr("prof.groups_hint"), maxW))
	}

	buildBookmarksBlock := func(maxW int) string {
		if len(m.bookmarks) == 0 {
			return ""
		}
		bmGlyph, _ := SemanticIcon("bookmark", m.theme, m.iconSet)
		selIdx := clampIdx(m.bookmarkCursor, len(m.bookmarks))
		chips := make([]string, 0, len(m.bookmarks))
		for i, b := range m.bookmarks {
			text := bmGlyph + " " + truncateVisual(b.Label, max(8, maxW-6))
			ch := m.theme.ActionChipPrimary.Render(text)
			if !inGroups && i == selIdx {
				ch = m.theme.SelectedChipStyle(m.theme.BrandBlue).Render("▸ " + text)
			}
			chips = append(chips, m.mark(fmt.Sprintf("bookmark:%d", i), ch))
		}
		hint := m.theme.SubtleText.Render(truncateVisual(fmt.Sprintf("→ %s  (%s)", m.bookmarks[selIdx].Path, m.tr("prof.bm_hint")), maxW))
		return "\n\n" + m.paneTitle(fmt.Sprintf("%s (%d)", m.tr("prof.bookmarks"), len(m.bookmarks))) + "\n\n" + m.wrapStyledChips(chips, maxW) + "\n" + hint
	}

	renderAttrs := func() string {
		if len(p.Attributes) == 0 {
			return ""
		}
		keys := make([]string, 0, len(p.Attributes))
		for k := range p.Attributes {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		var ab strings.Builder
		ab.WriteString("\n\n" + m.paneTitle(m.tr("prof.attrs")) + "\n\n")
		for _, k := range keys {
			fmt.Fprintf(&ab, "  %s  %s\n", m.theme.SectionLabel.Render(k+":"), p.Attributes[k])
		}
		return ab.String()
	}

	if stacked {
		maxW := max(20, m.width-8)
		blocks := []string{m.paneTitle(m.tr("prof.identity")), "", identityCard, "", domainLine}
		if nextEventLine != "" {
			blocks = append(blocks, nextEventLine)
		}
		blocks = append(blocks, "", m.paneTitle(fmt.Sprintf("%s (%d)", m.tr("prof.groups"), len(groupList))), buildGroupsBlock(maxW))
		content := lipgloss.JoinVertical(lipgloss.Left, blocks...) + buildBookmarksBlock(maxW) + renderAttrs()
		return m.renderPane(true, max(20, m.width-2), bodyH, content)
	}

	leftBlocks := []string{m.paneTitle(m.tr("prof.identity"))}
	if bodyH > 22 {
		leftBlocks = append(leftBlocks, "")
	}
	leftBlocks = append(leftBlocks, identityCard)
	if bodyH > 21 {
		leftBlocks = append(leftBlocks, "")
	}
	leftBlocks = append(leftBlocks, domainLine)
	if nextEventLine != "" {
		leftBlocks = append(leftBlocks, nextEventLine)
	}
	if bodyH > 22 {
		leftBlocks = append(leftBlocks, "")
	}
	leftBlocks = append(leftBlocks, m.paneTitle(m.tr("prof.overview")), statsGrid)
	if bodyH > 22 {
		leftBlocks = append(leftBlocks, "")
	}
	leftBlocks = append(leftBlocks, m.theme.SubtleText.Render(truncateVisual(m.tr("prof.hint"), max(20, leftW-6))))
	leftContent := lipgloss.JoinVertical(lipgloss.Left, leftBlocks...)
	rightMaxW := max(20, rightW-6)
	rightContent := m.paneTitle(fmt.Sprintf("%s (%d)", m.tr("prof.groups"), len(groupList))) + "\n\n" +
		buildGroupsBlock(rightMaxW) + buildBookmarksBlock(rightMaxW) + renderAttrs()

	return lipgloss.JoinHorizontal(lipgloss.Top, m.renderPane(true, leftW, bodyH, leftContent), m.renderPane(false, rightW, bodyH, rightContent))
}

func (m Model) formatStatCount(loaded bool, count int) string {
	if !loaded {
		return m.tr("prof.not_synced")
	}
	return fmt.Sprintf("%d %s", count, m.tr("prof.loaded"))
}

func initialsFromName(fullName, username string) string {
	var chars []rune
	for p := range strings.FieldsSeq(fullName) {
		for _, r := range p {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				chars = append(chars, unicode.ToUpper(r))
				break
			}
		}
	}
	if len(chars) >= 2 {
		return string([]rune{chars[0], chars[len(chars)-1]})
	}
	if len(chars) == 1 {
		return string(chars[0])
	}
	u := strings.TrimSpace(username)
	if runes := []rune(u); len(runes) >= 2 {
		return strings.ToUpper(string(runes[:2]))
	}
	if u != "" {
		return strings.ToUpper(u)
	}
	return "IS"
}

func (m Model) renderEmailTab() string {
	items := m.filteredEmails()
	leftW, rightW, bodyH, stacked := m.splitDimensions()

	listTitle := fmt.Sprintf("%s · %s (%d)", m.trTab(tabEmail), m.currentFolder(), len(items))
	if m.emailPage != nil && m.emailPage.Meta.Total > len(items) && m.searchQuery == "" {
		listTitle = fmt.Sprintf("%s · %s (%d/%d)", m.trTab(tabEmail), m.currentFolder(), len(items), m.emailPage.Meta.Total)
	}

	listLines := []string{m.renderPaneHeader(listTitle, m.emailCursor, len(items), leftW), ""}
	attGlyph, attCol := SemanticIcon("attach", m.theme, m.iconSet)
	if len(items) == 0 {
		listLines = append(listLines, m.theme.MutedText.Render(m.tr("mail.empty")))
	} else {
		start, end := visibleWindow(m.emailCursor, len(items), max(3, bodyH-4))
		maxLineW := max(16, leftW-4)
		for i := start; i < end; i++ {
			em := items[i]
			dateStr := "           "
			if !em.Date.IsZero() {
				dateStr = em.Date.Local().Format("02.01 15:04")
			}
			attach := " "
			if em.HasAttachments {
				attach = attGlyph
			}
			fromCol := padRightVisual(firstNonEmpty(em.From.Name, em.From.Email), 13)
			subjCol := padRightVisual(nonEmptyOrDash(em.Subject), max(6, maxLineW-13-len(dateStr)-7))
			dot, dotCol := " ", m.theme.Subtle
			if !em.Seen {
				dot, dotCol = "●", m.theme.BrandBlue
			}

			var row string
			if i == m.emailCursor {
				dotSt := m.theme.SelectedPrefixStyle(dotCol).Render(dot + " ")
				restW := max(10, maxLineW-3)
				row = m.selectedAccentBar() + dotSt + m.theme.RowSelected.Width(restW).Render(truncateVisual(fmt.Sprintf("%s %s %s %s", fromCol, subjCol, attach, dateStr), restW))
			} else {
				fromStyle, subjStyle := m.theme.MutedText, m.theme.MutedText
				if !em.Seen {
					fromStyle, subjStyle = m.theme.RowNormal.Bold(true), m.theme.RowNormal
				}
				attStyled := " "
				if em.HasAttachments {
					attStyled = lipgloss.NewStyle().Foreground(attCol).Render(attGlyph)
				}
				row = fmt.Sprintf(" %s %s %s %s %s", lipgloss.NewStyle().Foreground(dotCol).Render(dot), fromStyle.Render(fromCol), subjStyle.Render(subjCol), attStyled, m.theme.SubtleText.Render(dateStr))
			}
			listLines = append(listLines, m.mark(fmt.Sprintf("listrow:%d", i), row))
		}
	}

	leftPane := m.renderPane(!m.focusDetail, leftW, bodyH, strings.Join(listLines, "\n"))
	detailHeader := m.paneTitle(m.tr("mail.detail"))
	if m.emailDetail != nil {
		detailHeader = m.paneTitle(truncateVisual(nonEmptyOrDash(m.emailDetail.Subject), rightW-4))
	}
	rightPane := m.mark("detail:pane", m.renderPane(m.focusDetail, rightW, bodyH, detailHeader+"\n\n"+m.detailViewport.View()))

	if stacked {
		if m.focusDetail && m.emailDetail != nil {
			return rightPane
		}
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m Model) formatExplorerRow(glyph string, glyphCol lipgloss.Color, name, rightMeta string, maxRowW int, selected, boldName bool) string {
	innerW := max(12, maxRowW-1)
	wIcon := lipgloss.Width(glyph)
	const metaW = 9
	nameCol := padRightVisual(name, max(8, innerW-wIcon-metaW-2))
	metaCol := fmt.Sprintf("%*s", metaW, truncateVisual(rightMeta, metaW))
	if selected {
		iconSt := m.theme.SelectedPrefixStyle(glyphCol).Render(glyph + " ")
		restW := max(8, innerW-wIcon-1)
		return m.selectedAccentBar() + iconSt + m.theme.RowSelected.Width(restW).Render(truncateVisual(nameCol+" "+metaCol, restW))
	}
	nameStyle := m.theme.RowNormal
	if boldName {
		nameStyle = lipgloss.NewStyle().Foreground(m.theme.Text).Bold(true)
	}
	return " " + lipgloss.NewStyle().Foreground(glyphCol).Render(glyph) + " " + nameStyle.Render(nameCol) + " " + m.theme.SubtleText.Render(metaCol)
}

func (m Model) renderGroupsTab() string {
	items := m.filteredGroups()
	leftW, rightW, bodyH, stacked := m.splitDimensions()

	listLines := []string{m.renderPaneHeader(fmt.Sprintf("%s (%d)", m.trTab(tabGroups), len(items)), m.groupCursor, len(items), leftW), ""}
	grpGlyph, grpCol := SemanticIcon("group", m.theme, m.iconSet)
	if len(items) == 0 {
		listLines = append(listLines, m.theme.MutedText.Render(m.tr("grp.empty")))
	} else {
		start, end := visibleWindow(m.groupCursor, len(items), max(3, bodyH-4))
		maxRowW := max(14, leftW-4)
		for i := start; i < end; i++ {
			g := items[i]
			meta := "group"
			if g.MemberCount > 0 {
				meta = fmt.Sprintf("%d usr", g.MemberCount)
			}
			row := m.formatExplorerRow(grpGlyph, grpCol, g.Name, meta, maxRowW, i == m.groupCursor, true)
			listLines = append(listLines, m.mark(fmt.Sprintf("listrow:%d", i), row))
		}
	}
	leftPane := m.renderPane(true, leftW, bodyH, strings.Join(listLines, "\n"))

	var rightB strings.Builder
	availW := max(20, rightW-4)
	if len(items) > 0 && m.groupCursor < len(items) {
		sel := items[m.groupCursor]
		filesPath := sel.FilesPath
		if filesPath == "" {
			filesPath = "/Groups/" + sel.Name
		}
		webURL := BuildIServFileWebURL(m.client.BaseURL(), filesPath)
		pills := []string{m.theme.BadgeTag.Render(m.tr("grp.school"))}
		if sel.Owner != "" {
			pills = append(pills, m.theme.GroupChip.Render(truncateVisual(sel.Owner, 16)))
		}
		if m.isBookmarked("group", filesPath) {
			pills = append(pills, m.theme.ActionChipPrimary.Render(m.tr("btn.pinned")))
		}

		tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(grpCol).Render(grpGlyph)
		rightB.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, sel.Name, filesPath, pills, rightW) + "\n")
		rightB.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, rightW-6))) + "\n")
		rightB.WriteString(m.renderDetailActionBar(availW) + "\n\n")

		memberVal := m.tr("grp.press_mem")
		if m.groupDetail != nil && m.groupDetail.ID == sel.ID {
			memberVal = fmt.Sprintf("%d %s", len(m.groupDetail.Members), m.tr("prof.loaded"))
		} else if sel.MemberCount > 0 {
			memberVal = fmt.Sprintf("%d", sel.MemberCount)
		}
		rightB.WriteString(m.renderStatPair(m.tr("grp.account_id"), firstNonEmpty(sel.Account, sel.ID), m.tr("grp.members"), memberVal, m.theme.TabColor(tabGroups), m.theme.Cyan, availW) + "\n\n")

		if sel.Description != "" {
			rightB.WriteString(m.theme.SectionLabel.Render(m.tr("grp.desc")) + "\n" + wrapText(sel.Description, max(20, availW-2)) + "\n\n")
		}
		rightB.WriteString(m.theme.SectionLabel.Render(m.tr("grp.web_url")) + "  " + m.theme.MutedText.Render(truncateVisual(webURL, max(16, availW-12))) + "\n")

		if m.groupDetail != nil && m.groupDetail.ID == sel.ID && len(m.groupDetail.Members) > 0 {
			rightB.WriteString("\n" + m.paneTitle(fmt.Sprintf("%s (%d)", m.tr("grp.roster"), len(m.groupDetail.Members))) + "\n")
			chips := make([]string, 0, len(m.groupDetail.Members))
			for _, mem := range m.groupDetail.Members {
				chips = append(chips, m.theme.GroupChip.Render(firstNonEmpty(mem.FullName, mem.Username)))
			}
			rightB.WriteString(m.wrapStyledChips(chips, max(20, availW-2)))
		}
	} else {
		rightB.WriteString(m.paneTitle(m.tr("grp.info")) + "\n\n" + m.theme.MutedText.Render(m.tr("grp.select")))
	}
	rightPane := m.renderPane(false, rightW, bodyH, rightB.String())
	if stacked {
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m Model) renderFilesTab() string {
	items := m.filteredFiles()
	leftW, rightW, bodyH, stacked := m.splitDimensions()

	listTitle := m.trTab(tabFiles) + " · " + truncateVisual(m.filePath, max(10, leftW-12))
	listLines := []string{m.renderPaneHeader(listTitle, m.fileCursor, len(items), leftW), ""}
	if len(items) == 0 {
		if m.filesLoading {
			listLines = append(listLines, lipgloss.NewStyle().Foreground(m.theme.Cyan).Render(m.spinner.View()+" "+m.tr("files.loading")))
		} else {
			listLines = append(listLines, m.theme.MutedText.Render(m.tr("files.empty")))
		}
	} else {
		start, end := visibleWindow(m.fileCursor, len(items), max(3, bodyH-4))
		maxRowW := max(14, leftW-4)
		for i := start; i < end; i++ {
			f := items[i]
			glyph, col, _ := FileIcon(f, m.theme, m.iconSet)
			meta := formatBytes(f.Size)
			if f.IsDir {
				meta = strings.ToLower(m.tr("files.folder"))
			}
			row := m.formatExplorerRow(glyph, col, f.Name, meta, maxRowW, i == m.fileCursor, f.IsDir)
			listLines = append(listLines, m.mark(fmt.Sprintf("listrow:%d", i), row))
		}
	}
	leftPane := m.renderPane(true, leftW, bodyH, strings.Join(listLines, "\n"))

	var rightB strings.Builder
	availW := max(20, rightW-4)
	if len(items) > 0 && m.fileCursor < len(items) {
		sel := items[m.fileCursor]
		glyph, col, kindLabel := FileIcon(sel, m.theme, m.iconSet)
		sizePill := m.theme.ActionChip.Render(formatBytes(sel.Size))
		if sel.IsDir {
			sizePill = m.theme.ActionChip.Render(m.tr("files.folder"))
		}
		pills := []string{m.theme.BadgeTag.Render(kindLabel), sizePill}
		if m.isBookmarked("files", sel.Path) {
			pills = append(pills, m.theme.ActionChipPrimary.Render(m.tr("btn.pinned")))
		}
		parentDir := path.Dir(strings.TrimRight(sel.Path, "/"))
		if parentDir == "." || parentDir == "" {
			parentDir = "/"
		}
		webURL := BuildIServFileWebURL(m.client.BaseURL(), sel.Path)
		tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(col).Render(glyph)
		rightB.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, sel.Name, parentDir, pills, rightW) + "\n")
		rightB.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, rightW-6))) + "\n")
		rightB.WriteString(m.renderDetailActionBar(availW) + "\n\n")

		sizeKind := fmt.Sprintf("%s · %s", formatBytes(sel.Size), kindLabel)
		if sel.IsDir {
			sizeKind = m.tr("files.folder")
		}
		modStr := "—"
		if sel.ModifiedAt != nil {
			modStr = sel.ModifiedAt.Local().Format("02.01.06 15:04")
		}
		rightB.WriteString(m.renderStatPair(m.tr("files.kind_size"), sizeKind, m.tr("files.modified"), modStr, col, m.theme.Text, availW) + "\n\n")
		if sel.ContentType != "" {
			rightB.WriteString(m.theme.SectionLabel.Render(m.tr("files.mime")) + "      " + m.theme.GroupChip.Render(sel.ContentType) + "\n")
		}
		rightB.WriteString(m.theme.SectionLabel.Render(m.tr("files.path")) + "      " + truncateVisual(sel.Path, max(16, availW-12)) + "\n")
		rightB.WriteString(m.theme.SectionLabel.Render(m.tr("files.web_url")) + "   " + m.theme.MutedText.Render(truncateVisual(webURL, max(16, availW-12))) + "\n")
	} else {
		folderGlyph, folderCol := SemanticIcon("folder", m.theme, m.iconSet)
		tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(folderCol).Render(folderGlyph)
		webURL := BuildIServFileWebURL(m.client.BaseURL(), m.filePath)
		rightB.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, path.Base(m.filePath), m.filePath, []string{m.theme.BadgeTag.Render(m.tr("files.folder"))}, rightW) + "\n")
		rightB.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, rightW-6))) + "\n")
		rightB.WriteString(m.renderDetailActionBar(availW) + "\n\n")
		rightB.WriteString(m.theme.MutedText.Render(m.tr("files.web_url") + ": " + truncateVisual(webURL, max(16, availW-12))))
	}
	rightPane := m.renderPane(false, rightW, bodyH, rightB.String())
	if stacked {
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m Model) renderTasksTab() string {
	items := m.filteredTasks()
	leftW, rightW, bodyH, stacked := m.splitDimensions()

	listLines := []string{m.renderPaneHeader(fmt.Sprintf("%s · %s (%d)", m.trTab(tabTasks), m.taskStatus, len(items)), m.taskCursor, len(items), leftW), ""}
	if len(items) == 0 {
		listLines = append(listLines, m.theme.MutedText.Render(m.tr("task.empty")+" "+string(m.taskStatus)))
	} else {
		start, end := visibleWindow(m.taskCursor, len(items), max(3, bodyH-4))
		maxRowW := max(16, leftW-4)
		for i := start; i < end; i++ {
			t := items[i]
			icKind := "open"
			if t.Done {
				icKind = "done"
			} else if t.Overdue {
				icKind = "overdue"
			}
			stGlyph, stCol := SemanticIcon(icKind, m.theme, m.iconSet)
			dueCol := fmt.Sprintf("%11s", truncateVisual(nonEmptyOrDash(t.DueDate), 11))
			icW := lipgloss.Width(stGlyph)
			titleCol := padRightVisual(t.Title, max(6, maxRowW-len(dueCol)-icW-4))

			var row string
			if i == m.taskCursor {
				icSt := m.theme.SelectedPrefixStyle(stCol).Render(stGlyph + " ")
				restW := max(10, maxRowW-icW-2)
				row = m.selectedAccentBar() + icSt + m.theme.RowSelected.Width(restW).Render(truncateVisual(titleCol+" "+dueCol, restW))
			} else {
				row = fmt.Sprintf(" %s %s %s", lipgloss.NewStyle().Foreground(stCol).Render(stGlyph), m.theme.RowNormal.Render(titleCol), m.theme.SubtleText.Render(dueCol))
			}
			listLines = append(listLines, m.mark(fmt.Sprintf("listrow:%d", i), row))
		}
	}

	leftPane := m.renderPane(!m.focusDetail, leftW, bodyH, strings.Join(listLines, "\n"))
	rightInnerW := max(20, rightW-4)
	var rightHead string
	if m.taskDetail == nil {
		rightHead = m.paneTitle(m.tr("task.detail")) + "\n\n"
	} else {
		rightHead = m.renderDetailActionBar(rightInnerW) + "\n" +
			m.theme.Divider.Render(strings.Repeat("─", max(16, rightInnerW-2))) + "\n\n"
	}
	rightPane := m.mark("detail:pane", m.renderPane(m.focusDetail, rightW, bodyH, rightHead+m.detailViewport.View()))

	if stacked {
		if m.focusDetail && m.taskDetail != nil {
			return rightPane
		}
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m Model) formatEmailDetailForViewport(d *iserv.EmailDetail, width int) string {
	if d == nil {
		return ""
	}
	var b strings.Builder
	from := d.From.Email
	if d.From.Name != "" {
		from = fmt.Sprintf("%s <%s>", d.From.Name, d.From.Email)
	}
	dateStr := "—"
	if !d.Date.IsZero() {
		dateStr = d.Date.Local().Format("02.01.2006 15:04")
	}
	pills := []string{m.theme.BadgeTag.Render(dateStr)}
	if d.Folder != "" {
		pills = append(pills, m.theme.GroupChip.Render(d.Folder))
	}
	tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(m.theme.BrandBlue).Bold(true).Render(initialsFromName(d.From.Name, d.From.Email))
	b.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, nonEmptyOrDash(d.Subject), from, pills, width+4) + "\n")

	if len(d.To) > 0 {
		toList := make([]string, 0, len(d.To))
		for _, t := range d.To {
			if t.Name != "" {
				toList = append(toList, fmt.Sprintf("%s <%s>", t.Name, t.Email))
			} else {
				toList = append(toList, t.Email)
			}
		}
		b.WriteString(m.theme.SectionLabel.Render(m.tr("detail.to")) + wrapText(strings.Join(toList, ", "), max(16, width-4)) + "\n")
	}
	if len(d.Attachments) > 0 {
		attIc, attCol := SemanticIcon("attach", m.theme, m.iconSet)
		var attChips []string
		for _, a := range d.Attachments {
			if a.Filename != "" {
				icPart := lipgloss.NewStyle().Background(m.theme.Highlight).Foreground(attCol).Render(" " + attIc + " ")
				lblPart := lipgloss.NewStyle().Background(m.theme.Highlight).Foreground(m.theme.Text).Render(fmt.Sprintf("%s · %s ", a.Filename, formatBytes(a.Size)))
				attChips = append(attChips, icPart+lblPart)
			}
		}
		if len(attChips) > 0 {
			b.WriteString(m.wrapStyledChips(attChips, max(20, width)) + "\n")
		}
	}
	b.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, width))) + "\n\n")

	body := strings.TrimSpace(d.TextBody)
	if body == "" && strings.TrimSpace(d.HTMLBody) != "" {
		body = htmlToReadableText(d.HTMLBody)
	}
	if body == "" {
		body = m.tr("detail.empty_body")
	}
	b.WriteString(wrapText(body, max(20, width)))
	return b.String()
}

func (m Model) formatTaskDetailForViewport(d *iserv.TaskDetail, width int) string {
	if d == nil {
		return ""
	}
	var b strings.Builder
	icKind, statusPill := "open", m.theme.BadgeWarn.Render(m.tr("task.pending"))
	if d.Done {
		icKind, statusPill = "done", m.theme.BadgeDone.Render(m.tr("task.done"))
	} else if d.Overdue {
		icKind, statusPill = "overdue", m.theme.BadgeOverdue.Render(m.tr("task.overdue"))
	}
	stGlyph, stCol := SemanticIcon(icKind, m.theme, m.iconSet)
	pills := []string{statusPill}
	if d.Reviewed {
		pills = append(pills, m.theme.ActionChipPrimary.Render(m.tr("detail.reviewed")))
	}
	sub := m.tr("detail.assignment")
	if d.Author != "" {
		sub = m.tr("task.teacher") + " " + d.Author
	}
	tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(stCol).Render(stGlyph)
	b.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, d.Title, sub, pills, width+4) + "\n\n")
	b.WriteString(m.renderStatPair(m.tr("task.start"), nonEmptyOrDash(d.StartDate), m.tr("task.due"), nonEmptyOrDash(d.DueDate), m.theme.Text, m.theme.TabColor(tabTasks), max(20, width)) + "\n")

	if len(d.Tags) > 0 {
		tagChips := make([]string, 0, len(d.Tags))
		for _, tag := range d.Tags {
			tagChips = append(tagChips, m.theme.GroupChip.Render(tag))
		}
		b.WriteString("\n" + m.wrapStyledChips(tagChips, max(20, width)) + "\n")
	}
	b.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, width))) + "\n\n")

	sections := [][2]string{
		{m.tr("detail.description"), d.Description},
		{m.tr("detail.submission"), d.Submission},
		{m.tr("detail.feedback"), d.Feedback},
	}
	for _, sec := range sections {
		if sec[1] != "" {
			b.WriteString(m.theme.SectionLabel.Render(sec[0]) + "\n" + wrapText(sec[1], max(20, width)) + "\n\n")
		}
	}
	if len(d.Attachments) > 0 {
		b.WriteString(m.theme.SectionLabel.Render(m.tr("detail.attachments")) + "\n")
		attChips := make([]string, 0, len(d.Attachments))
		for _, a := range d.Attachments {
			attChips = append(attChips, m.theme.ActionChip.Render(a.Name))
		}
		b.WriteString(m.wrapStyledChips(attChips, max(20, width)) + "\n")
	}
	return b.String()
}

func htmlToReadableText(raw string) string {
	md, err := htmltomarkdown.ConvertString(raw)
	if err != nil {
		return strings.TrimSpace(raw)
	}
	return strings.TrimSpace(md)
}

func formatBytes(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	const unit = 1024
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func wrapText(s string, width int) string {
	if width <= 0 {
		return s
	}
	var out []string
	for para := range strings.SplitSeq(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := words[0]
		for _, w := range words[1:] {
			if lipgloss.Width(line)+1+lipgloss.Width(w) > width {
				out = append(out, line)
				line = w
			} else {
				line += " " + w
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}
