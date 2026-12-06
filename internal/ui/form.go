package ui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// formWidth : largeur maximale d'un formulaire, pour qu'il reste lisible sur un grand écran
const formWidth = 64

var (
	submitKey   = key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "valider"))
	previousKey = key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "champ précédent"))
)

// FormScreen est un onglet qui affiche un formulaire huh. Quand il est validé, send est appelé
// (en général une requête au serveur) et le message qu'il retourne est envoyé à l'application
// (NoticeMsg, SetTabsMsg ou OpenScreenMsg). Ensuite le formulaire est affiché à nouveau.
type FormScreen struct {
	title string
	// build crée le formulaire. Les champs sont liés à des variables (avec Value(&variable)) que send lit ensuite.
	// Le formulaire recréé reprend les valeurs de ces variables : après une erreur, l'utilisateur n'a rien à retaper.
	build func() *huh.Form
	send  func() tea.Msg

	form    *huh.Form
	sending bool
	spinner spinner.Model

	width int
}

// sentMsg est la réponse de send, renvoyée au formulaire qui l'a envoyée.
type sentMsg struct {
	result tea.Msg
}

// NewFormScreen crée un onglet avec le formulaire retourné par build.
func NewFormScreen(title string, build func() *huh.Form, send func() tea.Msg) *FormScreen {
	return &FormScreen{
		title:   title,
		build:   build,
		send:    send,
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(LogoStyle)),
		width:   formWidth,
	}
}

func (s *FormScreen) Title() string {
	return s.title
}

// Init crée le formulaire la première fois que l'onglet est affiché.
// Si l'utilisateur revient sur l'onglet, il retrouve ce qu'il avait commencé à taper.
func (s *FormScreen) Init() tea.Cmd {
	if s.form != nil {
		return nil
	}

	return s.reset()
}

func (s *FormScreen) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width = min(formWidth, msg.Width)
		if s.form != nil {
			s.form.WithWidth(s.width)
		}

	case sentMsg:
		// La réponse est arrivée : on réaffiche le formulaire et on transmet la réponse à l'application
		s.sending = false
		return tea.Batch(s.reset(), func() tea.Msg { return msg.result })

	case spinner.TickMsg:
		if s.sending {
			var cmd tea.Cmd
			s.spinner, cmd = s.spinner.Update(msg)
			return cmd
		}
	}

	if s.form == nil || s.sending {
		return nil
	}

	model, cmd := s.form.Update(msg)
	// Hors cours : model.(*huh.Form) est une assertion de type : Update retourne une interface, on récupère le formulaire.
	s.form = model.(*huh.Form)

	if s.form.State == huh.StateCompleted {
		s.sending = true
		send := s.send
		// send est lancé dans une tea.Cmd : bubbletea l'exécute à part, l'écran reste fluide (le spinner tourne)
		return tea.Batch(s.spinner.Tick, func() tea.Msg {
			return sentMsg{result: send()}
		})
	}

	return cmd
}

func (s *FormScreen) View() string {
	if s.sending {
		return s.spinner.View() + MutedStyle.Render(" Envoi en cours...")
	}
	if s.form == nil {
		return ""
	}

	return s.form.View()
}

func (s *FormScreen) Help() []key.Binding {
	if s.sending {
		return nil
	}

	return []key.Binding{submitKey, previousKey}
}

// KeepsTab bloque le changement d'onglet pendant l'envoi, pour que la réponse arrive bien à ce formulaire.
func (s *FormScreen) KeepsTab() bool {
	return s.sending
}

// reset recrée le formulaire (vide, ou avec les valeurs gardées après une erreur).
func (s *FormScreen) reset() tea.Cmd {
	s.form = prepareForm(s.build(), s.width)

	return initForm(s.form)
}

// prepareForm applique à un formulaire le thème, les touches et la largeur de l'application.
func prepareForm(form *huh.Form, width int) *huh.Form {
	return form.WithTheme(Theme()).WithKeyMap(formKeyMap()).WithShowHelp(false).WithWidth(width)
}

// initForm démarre un nouveau formulaire et demande la couleur de fond du terminal.
// Les formulaires huh choisissent leurs couleurs selon un fond clair ou sombre : la réponse
// (tea.BackgroundColorMsg) passe par App puis par l'écran, jusqu'au formulaire.
// Chaque formulaire pose la question à son propre terminal : avec SSH, plusieurs utilisateurs
// partagent le même processus (un programme bubbletea chacun), une variable commune mélangerait leurs couleurs.
func initForm(form *huh.Form) tea.Cmd {
	return tea.Batch(form.Init(), tea.RequestBackgroundColor)
}

// formKeyMap retourne les touches des formulaires : la touche tab est retirée (elle change d'onglet),
// entrée passe au champ suivant et shift+tab revient au champ précédent.
func formKeyMap() *huh.KeyMap {
	keys := huh.NewDefaultKeyMap()
	next := key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "suivant"))

	keys.Input.Next = next
	keys.Text.Next = next
	keys.Select.Next = next
	keys.MultiSelect.Next = next
	keys.Confirm.Next = next
	keys.Note.Next = next

	return keys
}
