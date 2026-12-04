package ui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// dialogWidth : largeur du formulaire dans une fenêtre de dialogue
const dialogWidth = 48

var (
	dialogStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(Orange).Padding(1, 2)
	cancelKey   = key.NewBinding(key.WithKeys("esc"), key.WithHelp("échap", "annuler"))
)

// Dialog est une petite fenêtre affichée par-dessus un onglet, avec un formulaire huh
// (changer le statut d'une commande, modifier un utilisateur...). Comme FormScreen, quand le formulaire
// est validé, send est appelé et son message est envoyé à l'application.
type Dialog struct {
	title   string
	form    *huh.Form
	send    func() tea.Msg
	sending bool
	spinner spinner.Model
}

// dialogSentMsg est la réponse de send, renvoyée à la fenêtre qui l'a envoyée.
type dialogSentMsg struct {
	result tea.Msg
}

// NewDialog crée une fenêtre de dialogue. Il faut ensuite lancer la commande retournée par Init.
func NewDialog(title string, form *huh.Form, send func() tea.Msg) *Dialog {
	return &Dialog{
		title:   title,
		form:    prepareForm(form, dialogWidth),
		send:    send,
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(LogoStyle)),
	}
}

func (d *Dialog) Init() tea.Cmd {
	return initForm(d.form)
}

// Update transmet le message au formulaire. done vaut true quand la fenêtre doit être fermée :
// l'utilisateur a annulé avec échap, ou le serveur a répondu (sa réponse est alors dans cmd).
func (d *Dialog) Update(msg tea.Msg) (cmd tea.Cmd, done bool) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if key.Matches(msg, cancelKey) && !d.sending {
			return nil, true
		}

	case dialogSentMsg:
		return func() tea.Msg { return msg.result }, true

	case spinner.TickMsg:
		if d.sending {
			d.spinner, cmd = d.spinner.Update(msg)
			return cmd, false
		}
	}

	if d.sending {
		return nil, false
	}

	model, cmd := d.form.Update(msg)
	d.form = model.(*huh.Form)

	if d.form.State == huh.StateCompleted {
		d.sending = true
		send := d.send
		return tea.Batch(d.spinner.Tick, func() tea.Msg {
			return dialogSentMsg{result: send()}
		}), false
	}

	return cmd, false
}

// View dessine la fenêtre : un titre, le formulaire (ou le spinner pendant l'envoi) dans un cadre orange.
func (d *Dialog) View() string {
	content := d.form.View()
	if d.sending {
		content = d.spinner.View() + MutedStyle.Render(" Envoi en cours...")
	}

	return dialogStyle.Render(LogoStyle.Render(d.title) + "\n\n" + content)
}

// Help retourne les raccourcis de la fenêtre.
func (d *Dialog) Help() []key.Binding {
	if d.sending {
		return nil
	}

	return []key.Binding{submitKey, cancelKey}
}

// Overlay dessine box au centre d'un rectangle de width × height, par-dessus base.
func Overlay(base, box string, width, height int) string {
	base = lipgloss.NewStyle().Width(width).Height(height).Render(base)
	x := max(0, (width-lipgloss.Width(box))/2)
	y := max(0, (height-lipgloss.Height(box))/2)

	// Hors cours : comme pour les notifications, deux calques superposés ; la fenêtre (Z = 1) est au-dessus.
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(base),
		lipgloss.NewLayer(box).X(x).Y(y).Z(1),
	).Render()
}
