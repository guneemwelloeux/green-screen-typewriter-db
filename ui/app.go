package ui

import (
	"fmt"
	"twgo/models"

	"github.com/gdamore/tcell/v2"
	"github.com/google/uuid"
	"github.com/rivo/tview"
)

// AppDatabase combines all database operations needed by the app
type AppDatabase interface {
	Create(tw *models.Typewriter) error
	Update(tw *models.Typewriter) error
	Delete(id string) error
	List() ([]*models.Typewriter, error)
}

// App manages the entire TUI application
type App struct {
	app *tview.Application
	db  AppDatabase

	tableView    *TableView
	formView     *FormView
	deleteDialog *DeleteDialog
}

// NewApp creates a new application instance
func NewApp(db AppDatabase) *App {
	a := &App{
		app: tview.NewApplication(),
		db:  db,
	}

	a.applyTheme()
	a.initializeComponents()
	a.wireCallbacks()

	return a
}

func (a *App) applyTheme() {
	tview.Styles.PrimitiveBackgroundColor = ColorBackground
	tview.Styles.ContrastBackgroundColor = ColorBackground
	tview.Styles.MoreContrastBackgroundColor = ColorBackground
	tview.Styles.BorderColor = ColorBorder
	tview.Styles.TitleColor = ColorTitle
	tview.Styles.GraphicsColor = ColorSecondary
	tview.Styles.PrimaryTextColor = ColorPrimary
	tview.Styles.SecondaryTextColor = ColorSecondary
	tview.Styles.TertiaryTextColor = ColorTertiary
	tview.Styles.InverseTextColor = ColorBackground
	tview.Styles.ContrastSecondaryTextColor = ColorSecondary
}

func (a *App) initializeComponents() {
	a.tableView = NewTableView(a.db, a.app)
	a.formView = NewFormView()
	a.deleteDialog = NewDeleteDialog()

	// Load initial data
	if err := a.tableView.Refresh(); err != nil {
		panic(fmt.Sprintf("Failed to load initial data: %v", err))
	}
}

func (a *App) wireCallbacks() {
	// Form callbacks
	a.formView.OnSave = a.handleFormSave
	a.formView.OnCancel = a.handleFormCancel

	// Delete dialog callbacks
	a.deleteDialog.OnConfirm = a.handleDeleteConfirm
	a.deleteDialog.OnCancel = a.handleDeleteCancel

	// Set up keyboard handlers
	a.setupKeyboardHandlers()
}

func (a *App) handleFormSave(tw *models.Typewriter, isEdit bool) error {
	var err error

	if isEdit {
		// Update existing record
		if err = a.db.Update(tw); err != nil {
			a.tableView.SetStatus(fmt.Sprintf("[red]ERROR: Failed to update: %v", err))
			return err
		}
		a.tableView.SetStatus(fmt.Sprintf("[lime]SUCCESS: Updated %s - %s %s",
			tw.ID, tw.Manufacturer, tw.Model))
	} else {
		// Create new record with generated ID
		tw.ID = uuid.NewString()
		if err = a.db.Create(tw); err != nil {
			a.tableView.SetStatus(fmt.Sprintf("[red]ERROR: Failed to save: %v", err))
			return err
		}
		a.tableView.SetStatus(fmt.Sprintf("[lime]SUCCESS: Created %s - %s %s",
			tw.ID, tw.Manufacturer, tw.Model))
	}

	// Refresh table and return to main view
	a.tableView.Refresh()
	a.showTableView()
	return nil
}

func (a *App) handleFormCancel() {
	a.tableView.SetStatus("[lime]►[green] Form cancelled")
	a.showTableView()
}

func (a *App) handleDeleteConfirm(tw *models.Typewriter) error {
	// Check if serial matched (nil means mismatch)
	if tw == nil {
		a.tableView.SetStatus("[red]ERROR: Serial number does not match. Deletion cancelled.")
		a.showTableView()
		return fmt.Errorf("serial mismatch")
	}

	// Delete from database
	if err := a.db.Delete(tw.ID); err != nil {
		a.tableView.SetStatus(fmt.Sprintf("[red]ERROR: Failed to delete: %v", err))
		a.showTableView()
		return err
	}

	a.tableView.SetStatus(fmt.Sprintf("[lime]SUCCESS: Deleted %s", tw.ID))
	a.tableView.Refresh()
	a.showTableView()
	return nil
}

func (a *App) handleDeleteCancel() {
	a.tableView.SetStatus("[lime]►[green] Deletion cancelled")
	a.showTableView()
}

func (a *App) setupKeyboardHandlers() {
	a.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// Always allow Ctrl+C to quit
		if event.Key() == tcell.KeyCtrlC {
			a.app.Stop()
			return nil
		}

		// Only process shortcuts when table view is focused
		if a.app.GetFocus() != a.tableView.GetTable() {
			return event
		}

		switch event.Key() {
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q', 'Q':
				a.app.Stop()
				return nil
			case 'n', 'N':
				a.handleNewCommand()
				return nil
			case 'm', 'M':
				a.handleModifyCommand()
				return nil
			case 'd', 'D':
				a.handleDeleteCommand()
				return nil
			}
		}
		return event
	})
}

func (a *App) handleNewCommand() {
	a.formView.ShowForNew()
	a.app.SetRoot(a.formView.Flex, true)
	a.app.SetFocus(a.formView.GetForm())
}

func (a *App) handleModifyCommand() {
	selected := a.tableView.GetSelected()
	if selected == nil {
		a.tableView.SetStatus("[red]ERROR: Please select a record to modify")
		return
	}

	a.formView.ShowForEdit(selected)
	a.app.SetRoot(a.formView.Flex, true)
	a.app.SetFocus(a.formView.GetForm())
}

func (a *App) handleDeleteCommand() {
	selected := a.tableView.GetSelected()
	if selected == nil {
		a.tableView.SetStatus("[red]ERROR: Please select a record to delete")
		return
	}

	a.deleteDialog.ShowForRecord(selected)
	a.app.SetRoot(a.deleteDialog.Flex, true)
	a.app.SetFocus(a.deleteDialog.GetForm())
}

func (a *App) showTableView() {
	a.app.SetRoot(a.tableView.Flex, true)
	a.app.SetFocus(a.tableView.GetTable())
	a.tableView.UpdateStatus()
}

// Run starts the application
func (a *App) Run() error {
	return a.app.SetRoot(a.tableView.Flex, true).EnableMouse(true).Run()
}
