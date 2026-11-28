package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type (
	loginSubmitMsg      struct{ domain, username, password string }
	loginLangChangedMsg struct{ lang string }
	loginOpenURLMsg     struct{ url, label string }
)

// LoginModel manages the interactive authentication splash screen.
type LoginModel struct {
	zones   *zone.Manager
	inputs  []textinput.Model
	focus   int
	loading bool
	errMsg  string
	spinner spinner.Model
	theme   Theme
	lang    string
	width   int
	height  int
}

// NewLoginModel constructs a LoginModel pre-filled with initial domain/user defaults.
func NewLoginModel(initialDomain, initialUser, initialPass string, theme Theme, zones *zone.Manager) LoginModel {
	makeInput := func(prompt, placeholder, val string, limit int, secret bool) textinput.Model {
		in := textinput.New()
		in.Placeholder = placeholder
		in.CharLimit = limit
		in.Width = 44
		in.SetValue(val)
		in.Prompt = prompt
		in.PromptStyle = theme.SectionLabel
		in.TextStyle = theme.RowNormal
		in.PlaceholderStyle = theme.SubtleText
		if secret {
			in.EchoMode = textinput.EchoPassword
			in.EchoCharacter = '•'
		}
		return in
	}

	inputs := []textinput.Model{
		makeInput("Domain   ", "school.iserv.de or https://school.de/iserv", initialDomain, 256, false),
		makeInput("Username ", "firstname.lastname", initialUser, 128, false),
		makeInput("Password ", "••••••••••••", initialPass, 256, true),
	}
	focus := 0
	if initialDomain != "" {
		focus = 1
	}
	if initialDomain != "" && initialUser != "" {
		focus = 2
	}
	inputs[focus].Focus()

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(theme.Cyan)

	return LoginModel{
		zones:   zones,
		inputs:  inputs,
		focus:   focus,
		spinner: sp,
		theme:   theme,
		width:   110,
		height:  32,
	}
}

func (m LoginModel) mark(id, content string) string {
	if m.zones == nil || id == "" || content == "" {
		return content
	}
	return m.zones.Mark(id, content)
}

func (m *LoginModel) setLoading(loading bool) tea.Cmd {
	m.loading = loading
	if loading {
		m.errMsg = ""
		return m.spinner.Tick
	}
	return nil
}

func (m *LoginModel) setError(err error) {
	m.loading = false
	if err != nil {
		m.errMsg = err.Error()
	}
}

// Update handles Bubble Tea messages for the login splash screen.
func (m LoginModel) Update(msg tea.Msg) (LoginModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case tea.MouseMsg:
		if m.loading || msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
			return m, nil
		}
		return m.handleClick(msg)

	case tea.KeyMsg:
		if m.loading {
			if msg.String() == "ctrl+c" || msg.String() == "esc" {
				return m, tea.Quit
			}
			return m, nil
		}
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "ctrl+l", "f2", "alt+right":
			m.lang = NextLang(m.lang)
			chosen := m.lang
			return m, func() tea.Msg { return loginLangChangedMsg{lang: chosen} }
		case "alt+left":
			m.lang = PrevLang(m.lang)
			chosen := m.lang
			return m, func() tea.Msg { return loginLangChangedMsg{lang: chosen} }
		case "tab", "down":
			m.moveFocus(1)
			return m, nil
		case "shift+tab", "up":
			m.moveFocus(-1)
			return m, nil
		case "enter":
			if m.focus < len(m.inputs)-1 && strings.TrimSpace(m.inputs[m.focus].Value()) != "" && m.inputs[2].Value() == "" {
				m.moveFocus(1)
				return m, nil
			}
			return m.submit()
		}
	}

	cmds := make([]tea.Cmd, len(m.inputs))
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return m, tea.Batch(cmds...)
}

func (m *LoginModel) moveFocus(delta int) {
	m.inputs[m.focus].Blur()
	m.focus = (m.focus + delta + len(m.inputs)) % len(m.inputs)
	m.inputs[m.focus].Focus()
}

func (m *LoginModel) setFocus(idx int) {
	if idx < 0 || idx >= len(m.inputs) {
		return
	}
	m.inputs[m.focus].Blur()
	m.focus = idx
	m.inputs[m.focus].Focus()
}

func (m LoginModel) submit() (LoginModel, tea.Cmd) {
	d := strings.TrimSpace(m.inputs[0].Value())
	u := strings.TrimSpace(m.inputs[1].Value())
	p := m.inputs[2].Value()
	if d == "" || u == "" || p == "" {
		m.errMsg = tr(m.lang, "login.fill_fields")
		return m, nil
	}
	m.errMsg = ""
	return m, func() tea.Msg { return loginSubmitMsg{domain: d, username: u, password: p} }
}

func (m LoginModel) handleClick(msg tea.MouseMsg) (LoginModel, tea.Cmd) {
	if m.zones == nil {
		return m, nil
	}
	if m.zones.Get("open:github").InBounds(msg) {
		return m, func() tea.Msg { return loginOpenURLMsg{url: githubRepoURL, label: "GitHub"} }
	}
	for i := range m.inputs {
		if m.zones.Get(fmt.Sprintf("login:field:%d", i)).InBounds(msg) {
			m.setFocus(i)
			return m, nil
		}
	}
	if m.zones.Get("login:submit").InBounds(msg) {
		return m.submit()
	}
	for _, code := range []string{LangEN, LangRU, LangDE} {
		if m.zones.Get("login:lang:" + code).InBounds(msg) {
			m.lang = code
			chosen := code
			return m, func() tea.Msg { return loginLangChangedMsg{lang: chosen} }
		}
	}
	return m, nil
}

func renderIServLogo(theme Theme) string {
	r0, c1, c2, c3, r4 := lipgloss.Color("#89DCEB"), lipgloss.Color("#89B4FA"), lipgloss.Color("#74C7EC"), lipgloss.Color("#B4BEFE"), lipgloss.Color("#6C7086")
	if theme.Name == "Dracula" {
		r0, c1, c2, c3, r4 = "#8BE9FD", "#BD93F9", "#A87BF5", "#9564EA", "#6272A4"
	}
	w := theme.Text
	return strings.Join([]string{
		lipgloss.NewStyle().Foreground(r0).Render("▄████████▄"),
		lipgloss.NewStyle().Foreground(c1).Render("████") + lipgloss.NewStyle().Foreground(w).Background(c1).Render("▄▄") + lipgloss.NewStyle().Foreground(c1).Render("████"),
		lipgloss.NewStyle().Foreground(c2).Render("████") + lipgloss.NewStyle().Foreground(w).Background(c2).Render("▄▄") + lipgloss.NewStyle().Foreground(c2).Render("████"),
		lipgloss.NewStyle().Foreground(c3).Render("████") + lipgloss.NewStyle().Foreground(w).Render("██") + lipgloss.NewStyle().Foreground(c3).Render("████"),
		lipgloss.NewStyle().Foreground(r4).Render("▀████████▀"),
	}, "\n")
}

func renderLangFlag(lang string) string {
	switch NormalizeLang(lang) {
	case LangRU:
		return "\x1b[38;2;255;255;255;48;2;0;57;166m▀▀▀\x1b[0m\n\x1b[38;2;0;57;166;48;2;213;43;30m▀▀▀\x1b[0m"
	case LangDE:
		return "\x1b[38;2;24;24;37;48;2;221;0;0m▀▀▀\x1b[0m\n\x1b[38;2;221;0;0;48;2;255;206;0m▀▀▀\x1b[0m"
	default:
		return "\x1b[38;2;1;33;105;48;2;255;255;255m▀\x1b[38;2;200;16;46;48;2;200;16;46m█\x1b[38;2;1;33;105;48;2;255;255;255m▀\x1b[0m\n\x1b[38;2;255;255;255;48;2;1;33;105m▀\x1b[38;2;200;16;46;48;2;200;16;46m█\x1b[38;2;255;255;255;48;2;1;33;105m▀\x1b[0m"
	}
}

func (m LoginModel) langCard(code string) string {
	active := NormalizeLang(m.lang) == code
	borderCol, titleSt, codeSt, badge := m.theme.Border, m.theme.MutedText, m.theme.SubtleText, LangShort(code)
	if active {
		borderCol = m.theme.BrandBlue
		titleSt = lipgloss.NewStyle().Foreground(m.theme.BrandBlue).Bold(true)
		codeSt = lipgloss.NewStyle().Foreground(m.theme.Cyan).Bold(true)
		badge = "● " + badge
	}
	info := lipgloss.JoinVertical(lipgloss.Left, titleSt.Render(LangLabel(code)), codeSt.Render(badge))
	card := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(borderCol).Padding(0, 1).
		Render(lipgloss.JoinHorizontal(lipgloss.Center, renderLangFlag(code), "  ", info))
	return m.mark("login:lang:"+code, card)
}

// View renders the centered login splash screen.
func (m LoginModel) View(width, height int) string {
	boxWidth := 68
	if width > 0 && width-4 < boxWidth {
		boxWidth = max(44, width-4)
	}
	inputW := max(18, boxWidth-20)
	innerW := max(24, boxWidth-8)

	statusBadge := lipgloss.NewStyle().Foreground(m.theme.Green).Render("● " + tr(m.lang, "login.ready"))
	if m.loading {
		statusBadge = lipgloss.NewStyle().Foreground(m.theme.Cyan).Render(m.spinner.View() + " " + tr(m.lang, "login.connecting"))
	}
	heroInfo := lipgloss.JoinVertical(lipgloss.Left,
		m.theme.BrandBadge.Render("IServ CLI")+" "+m.theme.VersionPill.Render(displayVersion()),
		lipgloss.NewStyle().Foreground(m.theme.BrandBlue).Bold(true).Render("● IServ")+"  "+m.theme.MutedText.Render(tr(m.lang, "login.tagline")),
		statusBadge,
	)
	hero := lipgloss.NewStyle().Padding(0, 1).Render(lipgloss.JoinHorizontal(lipgloss.Center, renderIServLogo(m.theme), "   ", heroInfo))

	cardDivider := m.theme.Divider.Render(strings.Repeat("─", innerW))
	prompts := []string{tr(m.lang, "login.domain"), tr(m.lang, "login.username"), tr(m.lang, "login.password")}
	fields := make([]string, 0, len(m.inputs))
	for i := range m.inputs {
		in := m.inputs[i]
		in.Width = inputW
		in.Prompt = prompts[i]
		var line string
		if i == m.focus && !m.loading {
			in.PromptStyle = lipgloss.NewStyle().Foreground(m.theme.BrandBlue).Bold(true)
			line = lipgloss.NewStyle().Foreground(m.theme.BrandBlue).Bold(true).Render("▎ ") + in.View()
		} else {
			in.PromptStyle = m.theme.MutedText
			line = "  " + in.View()
		}
		fields = append(fields, m.mark(fmt.Sprintf("login:field:%d", i), line))
	}

	var actionBlock string
	switch {
	case m.loading:
		actionBlock = lipgloss.NewStyle().Foreground(m.theme.Cyan).Render(fmt.Sprintf("%s %s", m.spinner.View(), tr(m.lang, "login.auth")))
	case m.errMsg != "":
		actionBlock = m.theme.ToastError.Render("✕ "+truncate(m.errMsg, innerW-4)) + "\n" + m.theme.MutedText.Render(tr(m.lang, "login.err_hint"))
	default:
		btn := m.mark("login:submit", m.theme.ActionChipPrimary.Render(tr(m.lang, "login.signin")))
		actionBlock = lipgloss.JoinHorizontal(lipgloss.Center, btn, m.theme.MutedText.Render(tr(m.lang, "login.hint")))
	}

	compact := height > 0 && height <= 27
	loginBox := m.theme.LoginBox.Width(boxWidth)
	if compact {
		loginBox = loginBox.Padding(0, 3)
	}
	card := loginBox.Render(lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(m.theme.Text).Bold(true).Render(tr(m.lang, "login.title")),
		m.theme.MutedText.Render(tr(m.lang, "login.subtitle")),
		cardDivider,
		strings.Join(fields, "\n"),
		cardDivider,
		actionBlock,
	))

	langRow := lipgloss.JoinHorizontal(lipgloss.Top, m.langCard(LangEN), "  ", m.langCard(LangRU), "  ", m.langCard(LangDE))
	padLeft := max(0, (lipgloss.Width(card)-lipgloss.Width(langRow))/2)
	langPicker := lipgloss.NewStyle().PaddingLeft(padLeft).Render(langRow)
	footerLine := lipgloss.NewStyle().Width(lipgloss.Width(card)).Align(lipgloss.Center).Render(m.theme.SubtleText.Render(tr(m.lang, "login.footer")))

	var splash string
	if compact {
		splash = lipgloss.JoinVertical(lipgloss.Left, hero, card, langPicker, footerLine)
	} else {
		splash = lipgloss.JoinVertical(lipgloss.Left, hero, "", card, langPicker, footerLine)
	}
	if width <= 0 || height <= 0 {
		return splash
	}
	if height <= 1 {
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, splash)
	}
	mainArea := lipgloss.Place(width, height-1, lipgloss.Center, lipgloss.Center, splash)
	gh := m.mark("open:github", renderGitHubLink(m.theme, width))
	gap := max(0, max(20, width-2)-lipgloss.Width(gh))
	bottomBar := m.theme.FooterBar.Width(max(20, width)).Inline(true).Render(strings.Repeat(" ", gap) + gh)
	return lipgloss.JoinVertical(lipgloss.Left, mainArea, bottomBar)
}
