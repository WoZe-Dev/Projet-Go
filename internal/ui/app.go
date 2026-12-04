// Package ui contient l'affichage commun aux applications en ligne de commande (client et administration) :
// l'application plein écran et ses onglets (app.go), les formulaires (form.go, dialog.go),
// l'affichage des commandes (orders.go), les couleurs et les styles (theme.go).
package ui

import (
	"strings"
	"time"

	// Hors cours : bubbles (Charmbracelet) fournit des composants prêts à l'emploi (aide, spinner, liste...).
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	// Hors cours : bubbletea (Charmbracelet) fait tourner une application plein écran dans le terminal.
	// Le principe : un modèle (les données), Update (réagit aux touches et aux réponses du serveur)
	// et View (dessine l'écran à partir du modèle).
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Screen est un écran affiché dans un onglet de l'application (liste des annonces, formulaire de connexion...).
// Les écrans sont des pointeurs : Update modifie l'écran directement et retourne seulement la commande à lancer.
type Screen interface {
	// Title est le nom affiché dans l'onglet.
	Title() string
	// Init est appelé à chaque fois que l'onglet est affiché (pour charger les données, par exemple).
	Init() tea.Cmd
	// Update reçoit les touches et les messages (réponses du serveur...) quand l'onglet est affiché.
	Update(msg tea.Msg) tea.Cmd
	// View retourne le contenu de l'onglet.
	View() string
	// Help retourne les raccourcis affichés en bas de l'écran.
	Help() []key.Binding
	// KeepsTab est vrai quand l'écran utilise lui-même la touche tab
	// (saisie d'un filtre, envoi au serveur en cours) : on ne change alors pas d'onglet.
	KeepsTab() bool
}

// Messages qu'un écran peut envoyer à l'application, en les retournant depuis une tea.Cmd.
type (
	// NoticeMsg affiche une notification en haut à droite pendant quelques secondes.
	NoticeMsg struct {
		Text   string
		Failed bool // true : notification d'erreur (en rouge)
	}

	// SetTabsMsg remplace tous les onglets, par exemple après la connexion ou la déconnexion.
	SetTabsMsg struct {
		User   string // email affiché en haut à droite ("" : personne n'est connecté)
		Tabs   []Screen
		Notice string
	}

	// OpenScreenMsg remplace l'onglet qui a le même titre que Screen (ou l'onglet affiché s'il n'y en a pas)
	// puis l'affiche. Exemple : après l'inscription, l'onglet "Confirmer" est rouvert avec l'email déjà rempli.
	OpenScreenMsg struct {
		Screen Screen
		Notice string
	}

	// hideNoticeMsg efface la notification numéro id, si c'est toujours elle qui est affichée.
	hideNoticeMsg struct{ id int }
)

// Notice retourne un message de succès ou d'erreur pour l'application.
func Notice(text string, err error) NoticeMsg {
	if err != nil {
		return NoticeMsg{Text: err.Error(), Failed: true}
	}

	return NoticeMsg{Text: text}
}

const (
	// noticeDuration : durée d'affichage d'une notification
	noticeDuration = 3 * time.Second
	// chromeHeight : lignes occupées par l'en-tête (1), les onglets (3), la marge (1) et l'aide (2)
	chromeHeight = 7
	// sidePadding : colonnes laissées vides à gauche et à droite de l'écran
	sidePadding = 1
)

var (
	// Raccourcis valables dans tous les onglets
	nextTabKey = key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "onglet"))
	quitKey    = key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quitter"))

	// Hors cours : lipgloss.Border décrit chaque caractère d'un cadre. L'onglet actif est ouvert en bas
	// pour se raccorder au contenu, les autres onglets n'ont que le trait du bas.
	activeTabBorder = lipgloss.Border{
		Top: "─", Bottom: " ", Left: "│", Right: "│",
		TopLeft: "╭", TopRight: "╮", BottomLeft: "┘", BottomRight: "└",
	}
	tabBorder = lipgloss.Border{
		Top: " ", Bottom: "─", Left: " ", Right: " ",
		TopLeft: " ", TopRight: " ", BottomLeft: "─", BottomRight: "─",
	}

	activeTabStyle = lipgloss.NewStyle().Border(activeTabBorder).BorderForeground(Orange).
			Foreground(Orange).Bold(true).Padding(0, 1)
	tabStyle     = lipgloss.NewStyle().Border(tabBorder).BorderForeground(Orange).Foreground(Gray).Padding(0, 1)
	tabLineStyle = lipgloss.NewStyle().Foreground(Orange)
	footerStyle  = lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()).BorderTop(true).BorderForeground(Gray)
	noticeStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(Green).Foreground(Green).Padding(0, 1)
	failureStyle = noticeStyle.BorderForeground(Red).Foreground(Red)
)

// App est l'application plein écran : un en-tête, des onglets, l'écran de l'onglet choisi,
// l'aide en bas et une notification par-dessus. Le client et l'administration utilisent la même App
// avec des onglets différents.
type App struct {
	subtitle string
	user     string
	tabs     []Screen
	active   int // numéro de l'onglet affiché

	width, height int
	// background garde la couleur de fond du terminal, pour la redonner aux nouveaux écrans
	// (les formulaires huh choisissent leurs couleurs selon un fond clair ou sombre).
	background tea.Msg

	notice   NoticeMsg
	noticeID int // augmente à chaque notification, pour savoir laquelle effacer
	help     help.Model
}

// NewApp crée l'application avec ses premiers onglets.
func NewApp(subtitle string, tabs []Screen) App {
	h := help.New()
	h.Styles.ShortKey = lipgloss.NewStyle().Foreground(Amber)
	h.Styles.ShortDesc = MutedStyle
	h.Styles.ShortSeparator = MutedStyle

	return App{subtitle: subtitle, tabs: tabs, help: h}
}

// Run affiche l'application jusqu'à ce que l'utilisateur quitte avec ctrl+c.
func Run(app App) error {
	_, err := tea.NewProgram(app).Run()

	return err
}

// Init demande la couleur de fond du terminal et prépare le premier onglet.
func (m App) Init() tea.Cmd {
	// Hors cours : tea.Batch lance plusieurs commandes en même temps.
	return tea.Batch(tea.RequestBackgroundColor, m.openTab())
}

// Update réagit aux messages : touches, taille du terminal, notifications et changements d'onglets.
// Tout le reste est transmis à l'écran de l'onglet affiché.
func (m App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(m.contentWidth())
		return m, m.current().Update(m.bodySize())

	case tea.BackgroundColorMsg:
		m.background = msg
		terminalBackground = msg
		return m, m.current().Update(msg)

	case tea.KeyPressMsg:
		if key.Matches(msg, quitKey) {
			return m, tea.Quit
		}
		if key.Matches(msg, nextTabKey) && !m.current().KeepsTab() {
			m.active = (m.active + 1) % len(m.tabs)
			return m, m.openTab()
		}

	case NoticeMsg:
		return m.showNotice(msg)

	case hideNoticeMsg:
		if msg.id == m.noticeID {
			m.notice = NoticeMsg{}
		}
		return m, nil

	case SetTabsMsg:
		m.user = msg.User
		m.tabs = msg.Tabs
		m.active = 0
		return m.openTabWithNotice(msg.Notice)

	case OpenScreenMsg:
		index := m.active
		for i, tab := range m.tabs {
			if tab.Title() == msg.Screen.Title() {
				index = i
			}
		}
		m.tabs[index] = msg.Screen
		m.active = index
		return m.openTabWithNotice(msg.Notice)
	}

	return m, m.current().Update(msg)
}

// View dessine l'écran complet.
func (m App) View() tea.View {
	content := lipgloss.NewStyle().Height(m.bodyHeight()).MaxHeight(m.bodyHeight()).Render(m.current().View())

	bindings := append(m.current().Help(), nextTabKey, quitKey)
	footer := footerStyle.Width(m.contentWidth()).Render(m.help.ShortHelpView(bindings))

	page := lipgloss.NewStyle().Padding(0, sidePadding).Render(
		// Hors cours : JoinVertical empile des blocs de texte, alignés à gauche.
		lipgloss.JoinVertical(lipgloss.Left, m.header(), m.tabBar(), "", content, footer),
	)

	if m.notice.Text != "" {
		page = m.withNotice(page)
	}

	// Hors cours : tea.View est ce que bubbletea affiche. AltScreen utilise tout l'écran du terminal
	// (comme vim ou less) et rend le terminal tel qu'il était en quittant.
	v := tea.NewView(page)
	v.AltScreen = true

	return v
}

// current retourne l'écran de l'onglet affiché.
func (m App) current() Screen {
	return m.tabs[m.active]
}

// openTab prépare l'onglet affiché : chargement, taille et couleur de fond.
func (m App) openTab() tea.Cmd {
	screen := m.current()
	cmds := []tea.Cmd{screen.Init()}

	if m.width > 0 {
		cmds = append(cmds, screen.Update(m.bodySize()))
	}
	if m.background != nil {
		cmds = append(cmds, screen.Update(m.background))
	}

	return tea.Batch(cmds...)
}

// openTabWithNotice prépare l'onglet affiché et montre la notification si elle n'est pas vide.
func (m App) openTabWithNotice(notice string) (tea.Model, tea.Cmd) {
	cmd := m.openTab()
	if notice == "" {
		return m, cmd
	}

	model, noticeCmd := m.showNotice(NoticeMsg{Text: notice})

	return model, tea.Batch(cmd, noticeCmd)
}

// showNotice affiche une notification et programme son effacement.
func (m App) showNotice(notice NoticeMsg) (tea.Model, tea.Cmd) {
	m.notice = notice
	m.noticeID++
	id := m.noticeID

	// Hors cours : tea.Tick envoie un message après une durée, sans bloquer l'application.
	return m, tea.Tick(noticeDuration, func(time.Time) tea.Msg {
		return hideNoticeMsg{id: id}
	})
}

// header affiche le nom de l'application à gauche et l'utilisateur connecté à droite.
func (m App) header() string {
	left := BadgeStyle.Render("leboncoin") + " " + MutedStyle.Render(m.subtitle)

	right := MutedStyle.Render("non connecté")
	if m.user != "" {
		right = SuccessStyle.Render("● ") + m.user
	}

	// Les espaces entre les deux parties remplissent la largeur de l'écran
	gap := max(1, m.contentWidth()-lipgloss.Width(left)-lipgloss.Width(right))

	return left + strings.Repeat(" ", gap) + right
}

// tabBar affiche les onglets, puis un trait orange jusqu'au bord droit.
func (m App) tabBar() string {
	tabs := make([]string, 0, len(m.tabs)+1)
	for i, tab := range m.tabs {
		if i == m.active {
			tabs = append(tabs, activeTabStyle.Render(tab.Title()))
		} else {
			tabs = append(tabs, tabStyle.Render(tab.Title()))
		}
	}

	// Hors cours : JoinHorizontal met des blocs côte à côte ; lipgloss.Bottom les aligne par le bas.
	row := lipgloss.JoinHorizontal(lipgloss.Bottom, tabs...)
	line := tabLineStyle.Render(strings.Repeat("─", max(0, m.contentWidth()-lipgloss.Width(row))))

	return lipgloss.JoinHorizontal(lipgloss.Bottom, row, line)
}

// withNotice dessine la notification par-dessus la page, en haut à droite.
func (m App) withNotice(page string) string {
	style := noticeStyle
	icon := "✔ "
	if m.notice.Failed {
		style = failureStyle
		icon = "✘ "
	}

	box := style.MaxWidth(m.contentWidth()).Render(icon + m.notice.Text)
	x := max(0, m.width-lipgloss.Width(box)-sidePadding)

	// Hors cours : un calque (Layer) est un bloc de texte placé à une position (X, Y). Le compositeur
	// les superpose : le calque de Z le plus grand est dessiné au-dessus des autres.
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(page),
		lipgloss.NewLayer(box).X(x).Y(0).Z(1),
	).Render()
}

// contentWidth est la largeur disponible entre les marges.
func (m App) contentWidth() int {
	return max(20, m.width-2*sidePadding)
}

// bodyHeight est la hauteur disponible pour le contenu de l'onglet.
func (m App) bodyHeight() int {
	return max(5, m.height-chromeHeight)
}

// bodySize est la taille donnée aux écrans : la place qui reste une fois l'en-tête et l'aide dessinés.
func (m App) bodySize() tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: m.contentWidth(), Height: m.bodyHeight()}
}
