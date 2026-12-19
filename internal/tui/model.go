package tui

import (
	tea "charm.land/bubbletea/v2"
	"geetard/internal/client"
	"geetard/internal/config"
	"geetard/internal/library"
	"geetard/internal/theme"
)

type State string

const (
	StateSearch   State = "search"
	StateReader   State = "read"
	StateSettings State = "settings"
	StateHelp     State = "help"
	StateLibrary  State = "library"
)

type Model struct {
	Width, Height int
	State         State
	Prev          State
	Client        *client.Client
	Sel           config.Selections
	ConfigDir     string
	Query         string
	Querying      bool
	Results       client.SearchPage
	Cursor        int
	Status        string
	Tab           client.TabDetail
	Lines         []client.DisplayLine
	Scroll        int
	AutoOn        bool
	AutoMs        int
	SettingIdx    int
	ValueIdx      int
	InValues      bool
	LibraryDir    string
	PrintDir      string
	Saved         []library.Record
	LibCursor     int
}

func New(c *client.Client, sel config.Selections, dir string) Model {
	return Model{
		State:      StateSearch,
		Client:     c,
		Sel:        sel,
		ConfigDir:  dir,
		LibraryDir: config.DataDir(),
		PrintDir:   config.PrintDir(),
		AutoOn:     sel.Autoscroll == "on",
		AutoMs:     config.IntervalMs(sel.ScrollSpeed),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch message := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = message.Width
		m.Height = message.Height
		return m, nil
	case searchMsg:
		m.Results = message.Page
		m.Cursor = 0
		m.Status = ""
		if message.Err != nil {
			m.Status = message.Err.Error()
		}
		return m, nil
	case tabMsg:
		if message.Err != nil {
			m.Status = message.Err.Error()
			return m, nil
		}
		m.Tab = message.Tab
		m.Lines = client.Render(message.Tab.Raw)
		m.Scroll = 0
		m.AutoOn = m.Sel.Autoscroll == "on"
		m.State = StateReader
		m.Status = ""
		if m.LibraryDir != "" && m.Tab.Path != "" {
			_ = library.Save(m.LibraryDir, library.FromTab(m.Tab))
		}
		if m.AutoOn {
			return m, autoCmd(m.AutoMs)
		}
		return m, nil
	case autoTick:
		return m.updateAutoTick()
	case errMsg:
		if message.Err != nil {
			m.Status = message.Err.Error()
		}
		return m, nil
	case tea.KeyMsg:
		if m.State == StateSearch && m.Querying {
			return m.updateSearchQuery(message)
		}
		switch message.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.State == StateReader || m.State == StateLibrary {
				m.State = StateSearch
				return m, nil
			}
			return m, tea.Quit
		case "s":
			if m.State == StateSettings {
				return m, nil
			}
			m.Prev = m.State
			m.State = StateSettings
			m.InValues = false
			m.ValueIdx = valueIndex(settingsCatalog()[clampIdx(m.SettingIdx, len(settingsCatalog()))], m.Sel)
			return m, nil
		case "?":
			if m.State == StateHelp {
				return m, nil
			}
			m.Prev = m.State
			m.State = StateHelp
			return m, nil
		case "esc", "backspace":
			if m.State == StateSettings || m.State == StateHelp {
				m.State = m.Prev
				if m.State == StateReader && m.AutoOn {
					return m, autoCmd(m.AutoMs)
				}
			}
			return m, nil
		case "t":
			if m.State == StateSearch || m.State == StateReader {
				m.Sel.Theme = theme.Cycle(m.Sel.Theme)
				_ = config.Save(m.ConfigDir, m.Sel)
			}
			return m, nil
		case "/":
			if m.State == StateSearch {
				m.Querying = true
			}
			return m, nil
		case "l":
			if m.State == StateSearch {
				return m.openLibrary()
			}
			return m, nil
		}
		if m.State == StateSearch {
			return m.updateSearchKeys(message)
		}
		if m.State == StateReader {
			return m.updateReaderKeys(message)
		}
		if m.State == StateSettings {
			return m.updateSettingsKeys(message)
		}
		if m.State == StateLibrary {
			return m.updateLibraryKeys(message)
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	content := m.viewContent()
	v := tea.NewView("")
	v.AltScreen = true
	v.SetContent(content)
	return v
}

func (m Model) viewContent() string {
	switch m.State {
	case StateSearch:
		return searchView(m)
	case StateReader:
		return readerView(m)
	case StateSettings:
		return settingsView(m)
	case StateHelp:
		return helpView(m)
	case StateLibrary:
		return libraryView(m)
	default:
		st := m.styles()
		return m.chrome(string(m.State), "", "", m.bodyBox(st).Render(st.Body.Render("nothing here")), "q quit")
	}
}
