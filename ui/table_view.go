package ui

import (
	"fmt"
	"strconv"
	"time"
	"twgo/models"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Database interface for table operations
type Database interface {
	List() ([]*models.Typewriter, error)
}

// TableView manages the main table display with header, status bar, and instructions
type TableView struct {
	Flex         *tview.Flex
	table        *tview.Table
	header       *tview.TextView
	statusBar    *tview.TextView
	instructions *tview.TextView
	db           Database
	app          *tview.Application // Needed for redrawing from goroutines

	// Callbacks
	OnNew    func()
	OnModify func(*models.Typewriter)
	OnDelete func(*models.Typewriter)
}

// NewTableView creates a new table view component
func NewTableView(db Database, app *tview.Application) *TableView {
	tv := &TableView{
		db:  db,
		app: app,
	}

	tv.createHeader()
	tv.createTable()
	tv.createStatusBar()
	tv.createInstructions()
	tv.createLayout()

	// Start header clock
	tv.startHeaderClock()

	return tv
}

func (tv *TableView) createHeader() {
	tv.header = tview.NewTextView().
		SetTextAlign(tview.AlignLeft).
		SetDynamicColors(true).
		SetTextColor(ColorSecondary)
	tv.header.SetBackgroundColor(ColorBackground)
	tv.header.SetBorder(false)
}

func (tv *TableView) createTable() {
	tv.table = tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false).
		SetFixed(1, 0).
		SetSeparator('│')

	tv.table.SetBackgroundColor(ColorBackground)
	tv.table.SetBorderColor(ColorBorder)
	tv.table.SetTitleColor(ColorTitle)
	tv.table.SetTitle(" ═══ INVENTORY RECORDS ═══ ")
	tv.table.SetBorder(true)

	// Handle selection changes
	tv.table.SetSelectionChangedFunc(func(row, col int) {
		tv.UpdateStatus()
	})
}

func (tv *TableView) createStatusBar() {
	tv.statusBar = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)
	tv.statusBar.SetBackgroundColor(ColorBackground)
	tv.statusBar.SetBorder(true)
	tv.statusBar.SetBorderColor(ColorBorder)
}

func (tv *TableView) createInstructions() {
	tv.instructions = tview.NewTextView().
		SetText("↑/↓/PgUp/PgDn: Scroll  │  N: New  │  M: Modify  │  D: Delete  │  Q: Quit").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(ColorTertiary)
	tv.instructions.SetBackgroundColor(ColorBackground)
	tv.instructions.SetBorder(false)
}

func (tv *TableView) createLayout() {
	tv.Flex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(tv.header, 3, 0, false).
		AddItem(tv.table, 0, 1, true).
		AddItem(tv.instructions, 1, 0, false).
		AddItem(tv.statusBar, 3, 0, false)

	tv.Flex.SetBackgroundColor(ColorBackground)
}

func (tv *TableView) startHeaderClock() {
	tv.updateHeader()

	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			tv.updateHeader()
			// Tell tview to redraw the screen
			if tv.app != nil {
				tv.app.QueueUpdateDraw(func() {})
			}
		}
	}()
}

func (tv *TableView) updateHeader() {
	currentTime := time.Now().Format("15:04:05 MST")
	tv.header.SetText("◢◣◤◥ TYPEWRITER DATABASE MANAGEMENT SYSTEM v3.42 ◢◣◤◥\n" +
		fmt.Sprintf("SYSTEM TIME: %s | USER: ADMIN | SESSION: 7A3F2B", currentTime))
}

// Refresh reloads table data from the database
func (tv *TableView) Refresh() error {
	records, err := tv.db.List()
	if err != nil {
		return err
	}

	// Clear existing data rows
	tv.table.Clear()

	// Add headers
	headers := []string{"ID", "MANUFACTURER", "MODEL", "YEAR", "CONDITION", "SERIAL"}
	for col, header := range headers {
		tv.table.SetCell(0, col,
			tview.NewTableCell(header).
				SetTextColor(ColorPrimary).
				SetAlign(tview.AlignLeft).
				SetSelectable(false).
				SetAttributes(tcell.AttrBold))
	}

	// Add records
	for row, record := range records {
		cells := []string{
			record.ID,
			record.Manufacturer,
			record.Model,
			strconv.Itoa(record.Year),
			record.Condition,
			record.Serial,
		}
		for col, cell := range cells {
			tv.table.SetCell(row+1, col,
				tview.NewTableCell(cell).
					SetTextColor(ColorSecondary).
					SetAlign(tview.AlignLeft))
		}
	}

	tv.UpdateStatus()
	return nil
}

// UpdateStatus updates the status bar based on current selection
func (tv *TableView) UpdateStatus() {
	row, _ := tv.table.GetSelection()
	records, err := tv.db.List()
	if err != nil {
		tv.SetStatus(fmt.Sprintf("[red]ERROR: Failed to load records: %v", err))
		return
	}

	if row > 0 && row <= len(records) {
		record := records[row-1]
		tv.statusBar.SetText(fmt.Sprintf(
			"[lime]►[green] ROW %d/%d | %s | %s %s (%d) | %s",
			row, len(records),
			record.ID, record.Manufacturer, record.Model,
			record.Year, record.Condition))
	} else {
		tv.statusBar.SetText(fmt.Sprintf(
			"[lime]►[green] NO SELECTION | %d RECORDS | USE ↑↓ TO SCROLL",
			len(records)))
	}
}

// SetStatus sets a message in the status bar
func (tv *TableView) SetStatus(message string) {
	tv.statusBar.SetText(message)
}

// GetSelected returns the currently selected typewriter, or nil if none selected
func (tv *TableView) GetSelected() *models.Typewriter {
	row, _ := tv.table.GetSelection()
	if row <= 0 {
		return nil
	}

	records, err := tv.db.List()
	if err != nil || row > len(records) {
		return nil
	}

	return records[row-1]
}

// GetTable returns the underlying table widget for event handling
func (tv *TableView) GetTable() *tview.Table {
	return tv.table
}
