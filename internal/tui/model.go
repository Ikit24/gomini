package tui

import (
	"context"
	"fmt"
	"github.com/Ikit24/gomini/internal/database"
	"github.com/Ikit24/gomini/internal/llm"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/google/uuid"
)

type Model struct {
	currentUser      uuid.UUID
	sessions         []database.Session
	messages         []database.Message
	pastSessions     []database.Session
	filteredSessions []database.Session
	providers     []llm.ChatProvider
	selectedSession  uuid.UUID
	messageInput     textarea.Model
	browseInput      textinput.Model
	db               *database.DB
	cancel           context.CancelFunc
	currentStream    string
	channel          chan tea.Msg
	providerIndex    int
	terminalWidth    int
	terminalHeight   int
	viewport         viewport.Model
	statusMessage    string
	activePersona    string
	errorMessage     string
	currentState     appState
	browseCursor     int
	spinner          spinner.Model
	renderer         *glamour.TermRenderer
	fileContext      string
	isLoading        bool
	isThinking       bool
	showHelp         bool
}

type appState int

const (
	StateWelcome appState = iota
	StateChat
	StateBrowse
)

func (m Model) activeProvider() llm.ChatProvider {
	return m.providers[m.providerIndex]
}

func InitialModel(db *database.DB, providers []llm.ChatProvider, userID uuid.UUID, sessions []database.Session) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	ch := make(chan tea.Msg)
	ta := textarea.New()
	ta.Placeholder = "Ask gomini or press [ctrl+g] for help"
	ta.Focus()
	ta.Prompt = ""
	ta.SetHeight(3)

	return Model{
		messageInput:    ta,
		db:              db,
		providers:       providers,
		channel:         ch,
		currentUser:     userID,
		selectedSession: uuid.Nil,
		currentState:    StateWelcome,
		pastSessions:    sessions,
		spinner:         s,
		renderer:        createMarkdownRenderer(80),
	}
}

func createMarkdownRenderer(width int) *glamour.TermRenderer {
	customStyle := styles.DarkStyleConfig
	customStyle.Document.Margin = uintPtr(0)
	customStyle.Paragraph.Margin = uintPtr(0)

	renderer, err := glamour.NewTermRenderer(
		glamour.WithWordWrap(width),
		glamour.WithStyles(customStyle),
	)
	if err != nil {
		fmt.Println("failed to start renderer:", err)
	}

	return renderer
}

func uintPtr(i uint) *uint {
	return &i
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, tea.EnterAltScreen)
}
