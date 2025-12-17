package ui

import (
	"fmt"
	"twgo/models"

	"github.com/rivo/tview"
)

// DeleteDialog manages the delete confirmation dialog
type DeleteDialog struct {
	Flex           *tview.Flex
	form           *tview.Form
	expectedSerial string
	recordToDelete *models.Typewriter

	// Callbacks
	OnConfirm func(*models.Typewriter) error
	OnCancel  func()
}

// NewDeleteDialog creates a new delete confirmation dialog
func NewDeleteDialog() *DeleteDialog {
	dd := &DeleteDialog{}
	dd.createForm()
	dd.createLayout()
	return dd
}

func (dd *DeleteDialog) createForm() {
	dd.form = tview.NewForm().
		AddTextView("You're about to delete the following typewriter:", "", 30, 1, false, true).
		AddInputField("Enter Serial to Confirm", "", 30, nil, nil).
		AddButton("Confirm Delete", dd.handleConfirm).
		AddButton("Cancel", dd.handleCancel)

	dd.form.SetBorder(true).
		SetTitle(" ═══ CONFIRM DELETION ═══ ").
		SetTitleColor(ColorError).
		SetBorderColor(ColorError).
		SetBackgroundColor(ColorBackground)
}

func (dd *DeleteDialog) createLayout() {
	dd.Flex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(dd.form, 80, 0, true).
			AddItem(nil, 0, 1, false), 10, 0, true).
		AddItem(nil, 0, 1, false)
	dd.Flex.SetBackgroundColor(ColorBackground)
}

func (dd *DeleteDialog) handleConfirm() {
	if dd.OnConfirm == nil {
		return
	}

	enteredSerial := dd.form.GetFormItemByLabel("Enter Serial to Confirm").(*tview.InputField).GetText()

	if enteredSerial != dd.expectedSerial {
		// Serial mismatch will be handled by the callback
		dd.OnConfirm(nil)
		return
	}

	dd.OnConfirm(dd.recordToDelete)
}

func (dd *DeleteDialog) handleCancel() {
	if dd.OnCancel != nil {
		dd.OnCancel()
	}
}

// ShowForRecord prepares the dialog for deleting a specific record
func (dd *DeleteDialog) ShowForRecord(tw *models.Typewriter) {
	dd.recordToDelete = tw
	dd.expectedSerial = tw.Serial
	dd.form.SetTitle(fmt.Sprintf(" ═══ CONFIRM DELETION - %s %s ═══ ",
		tw.Manufacturer, tw.Model))
	dd.form.GetFormItemByLabel("You're about to delete the following typewriter:").(*tview.TextView).
		SetText(fmt.Sprintf("%s %s (%s)", tw.Manufacturer, tw.Model, tw.Serial))
}

// GetForm returns the underlying form widget
func (dd *DeleteDialog) GetForm() *tview.Form {
	return dd.form
}

// GetExpectedSerial returns the serial number that should be entered for confirmation
func (dd *DeleteDialog) GetExpectedSerial() string {
	return dd.expectedSerial
}
