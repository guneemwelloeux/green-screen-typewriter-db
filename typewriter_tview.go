package main

import (
	"fmt"
	"strconv"
	"time"
	"twgo/storage"

	"github.com/gdamore/tcell/v2"
	"github.com/google/uuid"
	"github.com/rivo/tview"
)

func ensureDatabase(db *Database) {
	// Check if database already has records
	records, err := db.List()
	if err != nil {
		panic(err)
	}

	// Only initialize if database is empty
	if len(records) > 0 {
		return
	}

	// Define initial data rows
	data := [][]string{
		{"TW-001", "Royal", "Quiet De Luxe", "1953", "Excellent", "KMM5487562"},
		{"TW-002", "Underwood", "Champion", "1939", "Good", "5783421-5"},
		{"TW-003", "Smith Corona", "Silent Super", "1941", "Fair", "5S284759"},
		{"TW-004", "Olivetti", "Lettera 32", "1963", "Excellent", "3829457"},
		{"TW-005", "Remington", "Noiseless", "1935", "Good", "NS477823"},
		{"TW-006", "Hermes", "3000", "1958", "Excellent", "3284756"},
		{"TW-007", "IBM", "Selectric", "1971", "Fair", "IBM-5823"},
		{"TW-008", "Olympia", "SM3", "1954", "Excellent", "1893467"},
		{"TW-009", "Adler", "Tippa", "1965", "Good", "6483920"},
		{"TW-010", "Corona", "Standard", "1927", "Poor", "COR-9283"},
		{"TW-011", "Torpedo", "18", "1961", "Good", "TP-847562"},
		{"TW-012", "Facit", "TP1", "1965", "Excellent", "FC-192847"},
		{"TW-013", "Brother", "Deluxe 1522", "1975", "Fair", "BR-552341"},
		{"TW-014", "Royal", "Aristocrat", "1947", "Good", "KMG-88934"},
		{"TW-015", "Underwood", "Universal", "1935", "Poor", "UC-776234"},
		{"TW-016", "Remington", "Portable 5", "1937", "Excellent", "RP5-44221"},
		{"TW-017", "Olivetti", "Valentine", "1969", "Excellent", "VAL-29384"},
		{"TW-018", "Hermes", "Baby", "1956", "Good", "HB-847562"},
		{"TW-019", "Olympia", "Splendid 66", "1959", "Excellent", "SP66-9283"},
		{"TW-020", "Smith Corona", "Sterling", "1946", "Fair", "SCS-77234"},
	}

	for _, record := range data {
		tw := &Typewriter{
			ID:           record[0],
			Manufacturer: record[1],
			Model:        record[2],
			Year:         0,
			Condition:    record[4],
			Serial:       record[5],
		}
		if _, err := fmt.Sscanf(record[3], "%d", &tw.Year); err != nil {
			panic(err)
		}
		if err := db.Create(tw); err != nil {
			panic(err)
		}
	}
}

func main() {
	db := NewDatabase(storage.NewLocalStorage("data"))
	ensureDatabase(db)
	app := tview.NewApplication()

	// Define retro green color scheme
	tview.Styles.PrimitiveBackgroundColor = tcell.ColorBlack
	tview.Styles.ContrastBackgroundColor = tcell.ColorBlack
	tview.Styles.MoreContrastBackgroundColor = tcell.ColorBlack
	tview.Styles.BorderColor = tcell.ColorGreen
	tview.Styles.TitleColor = tcell.ColorLime
	tview.Styles.GraphicsColor = tcell.ColorGreen
	tview.Styles.PrimaryTextColor = tcell.ColorLime
	tview.Styles.SecondaryTextColor = tcell.ColorGreen
	tview.Styles.TertiaryTextColor = tcell.ColorDarkGreen
	tview.Styles.InverseTextColor = tcell.ColorBlack
	tview.Styles.ContrastSecondaryTextColor = tcell.ColorGreen

	// Create header text view
	header := tview.NewTextView().
		SetTextAlign(tview.AlignLeft).
		SetDynamicColors(true).
		SetTextColor(tcell.ColorGreen)
	header.SetBackgroundColor(tcell.ColorBlack)
	header.SetBorder(false)

	// Function to update header with current time
	updateHeader := func() {
		currentTime := time.Now().Format("15:04:05 MST")
		header.SetText("◢◣◤◥ TYPEWRITER DATABASE MANAGEMENT SYSTEM v3.42 ◢◣◤◥\n" +
			fmt.Sprintf("SYSTEM TIME: %s | USER: ADMIN | SESSION: 7A3F2B", currentTime))
	}

	// Set initial header
	updateHeader()

	// Update header every second
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			updateHeader()
			app.QueueUpdateDraw(func() {})
		}
	}()

	// Create the table
	table := tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false).
		SetFixed(1, 0). // Fix header row
		SetSeparator('│')

	// Set table colors
	table.SetBackgroundColor(tcell.ColorBlack)
	table.SetBorderColor(tcell.ColorGreen)
	table.SetTitleColor(tcell.ColorLime)
	table.SetTitle(" ═══ INVENTORY RECORDS ═══ ")
	table.SetBorder(true)

	// Function to load/reload table data from database
	updateTable := func() {
		records, err := db.List()
		if err != nil {
			panic(err)
		}

		// Clear existing data rows (keep header row 0)
		table.Clear()

		// Re-add headers
		headers := []string{"ID", "MANUFACTURER", "MODEL", "YEAR", "CONDITION", "SERIAL"}
		for col, header := range headers {
			table.SetCell(0, col,
				tview.NewTableCell(header).
					SetTextColor(tcell.ColorLime).
					SetAlign(tview.AlignLeft).
					SetSelectable(false).
					SetAttributes(tcell.AttrBold))
		}

		// Add records from database
		for row, record := range records {
			cells := []string{record.ID, record.Manufacturer, record.Model, strconv.Itoa(record.Year), record.Condition, record.Serial}
			for col, cell := range cells {
				table.SetCell(row+1, col,
					tview.NewTableCell(cell).
						SetTextColor(tcell.ColorGreen).
						SetAlign(tview.AlignLeft))
			}
		}
	}
	updateTable()

	// Create status bar
	statusBar := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)
	statusBar.SetBackgroundColor(tcell.ColorBlack)
	statusBar.SetBorder(true)
	statusBar.SetBorderColor(tcell.ColorGreen)

	// Update status bar when selection changes
	updateStatus := func() {
		row, _ := table.GetSelection()
		records, err := db.List()
		if err != nil {
			statusBar.SetText(fmt.Sprintf("[red]ERROR: Failed to load records: %v", err))
			return
		}

		if row > 0 && row <= len(records) {
			record := records[row-1]
			statusBar.SetText(fmt.Sprintf(
				"[lime]►[green] ROW %d/%d | %s | %s %s (%d) | %s",
				row, len(records),
				record.ID, record.Manufacturer, record.Model, record.Year, record.Condition))
		} else {
			statusBar.SetText(fmt.Sprintf("[lime]►[green] NO SELECTION | %d RECORDS | USE ↑↓ TO SCROLL", len(records)))
		}
	}

	// Initial status
	updateStatus()

	// Handle selection changes
	table.SetSelectionChangedFunc(func(row, col int) {
		updateStatus()
	})

	// Create instructions bar
	instructions := tview.NewTextView().
		SetText("↑/↓/PgUp/PgDn: Scroll  │  N: New  │  M: Modify  │  D: Delete  │  Q: Quit").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(tcell.ColorDarkGreen)
	instructions.SetBackgroundColor(tcell.ColorBlack)
	instructions.SetBorder(false)

	// Create main layout using Flex
	mainFlex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 3, 0, false).       // Header - fixed 3 rows
		AddItem(table, 0, 1, true).         // Table - flexible, gets focus
		AddItem(instructions, 1, 0, false). // Instructions - fixed 1 row
		AddItem(statusBar, 3, 0, false)     // Status - fixed 3 rows

	mainFlex.SetBackgroundColor(tcell.ColorBlack)

	// Create form with save and cancel functions
	var form *tview.Form
	var isEditMode bool
	var editingID string

	saveFunc := func() {
		// Get form field values
		manufacturer := form.GetFormItemByLabel("Manufacturer").(*tview.InputField).GetText()
		model := form.GetFormItemByLabel("Model").(*tview.InputField).GetText()
		year := form.GetFormItemByLabel("Year").(*tview.InputField).GetText()
		conditionIndex, condition := form.GetFormItemByLabel("Condition").(*tview.DropDown).GetCurrentOption()
		_ = conditionIndex // unused
		serial := form.GetFormItemByLabel("Serial").(*tview.InputField).GetText()

		var tw *Typewriter
		var err error

		if isEditMode {
			// Update existing record
			tw = &Typewriter{
				ID:           editingID,
				Manufacturer: manufacturer,
				Model:        model,
				Year:         0,
				Condition:    condition,
				Serial:       serial,
			}

			// Parse year if provided
			if year != "" {
				fmt.Sscanf(year, "%d", &tw.Year)
			}

			if err = db.Update(tw); err != nil {
				statusBar.SetText(fmt.Sprintf("[red]ERROR: Failed to update: %v", err))
			} else {
				statusBar.SetText(fmt.Sprintf("[lime]SUCCESS: Updated %s - %s %s", editingID, manufacturer, model))
				updateTable()
			}
		} else {
			// Create new record
			newID := uuid.NewString()
			tw = &Typewriter{
				ID:           newID,
				Manufacturer: manufacturer,
				Model:        model,
				Year:         0,
				Condition:    condition,
				Serial:       serial,
			}

			// Parse year if provided
			if year != "" {
				fmt.Sscanf(year, "%d", &tw.Year)
			}

			if err = db.Create(tw); err != nil {
				statusBar.SetText(fmt.Sprintf("[red]ERROR: Failed to save: %v", err))
			} else {
				statusBar.SetText(fmt.Sprintf("[lime]SUCCESS: Created %s - %s %s", newID, manufacturer, model))
				updateTable()
			}
		}

		// Close form and return to table
		app.SetRoot(mainFlex, true)
		app.SetFocus(table)
		updateStatus()
	}

	cancelFunc := func() {
		// Close form and return to table
		app.SetRoot(mainFlex, true)
		app.SetFocus(table)
		statusBar.SetText("[lime]►[green] Form cancelled")
	}

	form = tview.NewForm().
		AddInputField("Manufacturer", "", 30, nil, nil).
		AddInputField("Model", "", 40, nil, nil).
		AddInputField("Year", "", 10, nil, nil).
		AddInputField("Serial", "", 20, nil, nil).
		AddDropDown("Condition", []string{"Excellent", "Good", "Fair", "Poor"}, 0, nil).
		AddButton("Save", saveFunc).
		AddButton("Cancel", cancelFunc)

	form.SetBorder(true).
		SetTitle(" ═══ NEW TYPEWRITER ENTRY ═══ ").
		SetTitleColor(tcell.ColorLime).
		SetBorderColor(tcell.ColorGreen).
		SetBackgroundColor(tcell.ColorBlack)

	// Form layout
	formFlex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(form, 80, 0, true).
			AddItem(nil, 0, 1, false), 18, 0, true).
		AddItem(nil, 0, 1, false)
	formFlex.SetBackgroundColor(tcell.ColorBlack)

	// Create delete confirmation dialog
	var confirmDialog *tview.Form
	var deleteID string
	var deleteSerial string

	confirmDeleteFunc := func() {
		enteredSerial := confirmDialog.GetFormItemByLabel("Enter Serial to Confirm").(*tview.InputField).GetText()

		if enteredSerial != deleteSerial {
			statusBar.SetText("[red]ERROR: Serial number does not match. Deletion cancelled.")
			app.SetRoot(mainFlex, true)
			app.SetFocus(table)
			return
		}

		// Delete from database
		if err := db.Delete(deleteID); err != nil {
			statusBar.SetText(fmt.Sprintf("[red]ERROR: Failed to delete: %v", err))
		} else {
			statusBar.SetText(fmt.Sprintf("[lime]SUCCESS: Deleted %s", deleteID))
			updateTable()
		}

		app.SetRoot(mainFlex, true)
		app.SetFocus(table)
		updateStatus()
	}

	cancelDeleteFunc := func() {
		statusBar.SetText("[lime]►[green] Deletion cancelled")
		app.SetRoot(mainFlex, true)
		app.SetFocus(table)
	}

	confirmDialog = tview.NewForm().
		AddInputField("Enter Serial to Confirm", "", 30, nil, nil).
		AddButton("Confirm Delete", confirmDeleteFunc).
		AddButton("Cancel", cancelDeleteFunc)

	confirmDialog.SetBorder(true).
		SetTitle(" ═══ CONFIRM DELETION ═══ ").
		SetTitleColor(tcell.ColorRed).
		SetBorderColor(tcell.ColorRed).
		SetBackgroundColor(tcell.ColorBlack)

	confirmFlex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(confirmDialog, 60, 0, true).
			AddItem(nil, 0, 1, false), 10, 0, true).
		AddItem(nil, 0, 1, false)
	confirmFlex.SetBackgroundColor(tcell.ColorBlack)

	// Set up key handlers - only process shortcuts when table view is active
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// Always allow Ctrl+C to quit
		if event.Key() == tcell.KeyCtrlC {
			app.Stop()
			return nil
		}

		// Only process other shortcuts when main table view is active
		currentRoot := app.GetFocus()
		if currentRoot != table {
			return event
		}

		switch event.Key() {
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q', 'Q':
				app.Stop()
				return nil
			case 'n', 'N':
				// Clear form fields and show the form for new entry
				isEditMode = false
				editingID = ""
				form.SetTitle(" ═══ NEW TYPEWRITER ENTRY ═══ ")
				form.GetFormItemByLabel("Manufacturer").(*tview.InputField).SetText("")
				form.GetFormItemByLabel("Model").(*tview.InputField).SetText("")
				form.GetFormItemByLabel("Year").(*tview.InputField).SetText("")
				form.GetFormItemByLabel("Serial").(*tview.InputField).SetText("")
				form.GetFormItemByLabel("Condition").(*tview.DropDown).SetCurrentOption(0)

				app.SetRoot(formFlex, true)
				app.SetFocus(form)
				return nil
			case 'm', 'M':
				// Get selected row
				row, _ := table.GetSelection()
				if row <= 0 {
					statusBar.SetText("[red]ERROR: Please select a record to modify")
					return nil
				}

				// Get the record from database
				records, err := db.List()
				if err != nil || row > len(records) {
					statusBar.SetText("[red]ERROR: Failed to load record")
					return nil
				}

				record := records[row-1]

				// Populate form with existing values
				isEditMode = true
				editingID = record.ID
				form.SetTitle(" ═══ MODIFY TYPEWRITER ENTRY ═══ ")
				form.GetFormItemByLabel("Manufacturer").(*tview.InputField).SetText(record.Manufacturer)
				form.GetFormItemByLabel("Model").(*tview.InputField).SetText(record.Model)
				form.GetFormItemByLabel("Year").(*tview.InputField).SetText(strconv.Itoa(record.Year))
				form.GetFormItemByLabel("Serial").(*tview.InputField).SetText(record.Serial)

				// Set condition dropdown
				conditions := []string{"Excellent", "Good", "Fair", "Poor"}
				for i, cond := range conditions {
					if cond == record.Condition {
						form.GetFormItemByLabel("Condition").(*tview.DropDown).SetCurrentOption(i)
						break
					}
				}

				app.SetRoot(formFlex, true)
				app.SetFocus(form)
				return nil
			case 'd', 'D':
				// Get selected row
				row, _ := table.GetSelection()
				if row <= 0 {
					statusBar.SetText("[red]ERROR: Please select a record to delete")
					return nil
				}

				// Get the record from database
				records, err := db.List()
				if err != nil || row > len(records) {
					statusBar.SetText("[red]ERROR: Failed to load record")
					return nil
				}

				record := records[row-1]
				deleteID = record.ID
				deleteSerial = record.Serial

				// Show confirmation dialog
				confirmDialog.GetFormItemByLabel("Enter Serial to Confirm").(*tview.InputField).SetText("")
				confirmDialog.SetTitle(fmt.Sprintf(" ═══ CONFIRM DELETION - %s %s ═══ ", record.Manufacturer, record.Model))

				app.SetRoot(confirmFlex, true)
				app.SetFocus(confirmDialog)
				return nil
			}
		}
		return event
	})

	// Run the application
	if err := app.SetRoot(mainFlex, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}
}
