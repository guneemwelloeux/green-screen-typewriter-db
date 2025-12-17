package ui

import (
	"fmt"
	"strconv"
	"twgo/models"

	"github.com/rivo/tview"
)

// FormView manages the create/edit form
type FormView struct {
	Flex     *tview.Flex
	form     *tview.Form
	editMode bool
	editData *models.Typewriter

	// Callbacks
	OnSave   func(tw *models.Typewriter, isEdit bool) error
	OnCancel func()
}

// NewFormView creates a new form view component
func NewFormView() *FormView {
	fv := &FormView{}
	fv.createForm()
	fv.createLayout()
	return fv
}

func (fv *FormView) createForm() {
	fv.form = tview.NewForm().
		AddInputField("Manufacturer", "", 30, nil, nil).
		AddInputField("Model", "", 40, nil, nil).
		AddInputField("Year", "", 10, nil, nil).
		AddInputField("Serial", "", 20, nil, nil).
		AddDropDown("Condition", []string{"Excellent", "Good", "Fair", "Poor"}, 0, nil)

	// Add buttons - they'll be wired up when we set the mode
	fv.form.AddButton("Save", fv.handleSave)
	fv.form.AddButton("Cancel", fv.handleCancel)

	fv.form.SetBorder(true).
		SetTitleColor(ColorTitle).
		SetBorderColor(ColorBorder).
		SetBackgroundColor(ColorBackground)
}

func (fv *FormView) createLayout() {
	fv.Flex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(fv.form, 80, 0, true).
			AddItem(nil, 0, 1, false), 18, 0, true).
		AddItem(nil, 0, 1, false)
	fv.Flex.SetBackgroundColor(ColorBackground)
}

func (fv *FormView) handleSave() {
	if fv.OnSave == nil {
		return
	}

	// Extract form data
	tw := &models.Typewriter{
		Manufacturer: fv.form.GetFormItemByLabel("Manufacturer").(*tview.InputField).GetText(),
		Model:        fv.form.GetFormItemByLabel("Model").(*tview.InputField).GetText(),
		Serial:       fv.form.GetFormItemByLabel("Serial").(*tview.InputField).GetText(),
	}

	// Parse year
	yearStr := fv.form.GetFormItemByLabel("Year").(*tview.InputField).GetText()
	if yearStr != "" {
		fmt.Sscanf(yearStr, "%d", &tw.Year)
	}

	// Get condition
	_, tw.Condition = fv.form.GetFormItemByLabel("Condition").(*tview.DropDown).GetCurrentOption()

	// Set ID if editing
	if fv.editMode && fv.editData != nil {
		tw.ID = fv.editData.ID
	}

	fv.OnSave(tw, fv.editMode)
}

func (fv *FormView) handleCancel() {
	if fv.OnCancel != nil {
		fv.OnCancel()
	}
}

// ShowForNew prepares the form for creating a new entry
func (fv *FormView) ShowForNew() {
	fv.editMode = false
	fv.editData = nil
	fv.form.SetTitle(" ═══ NEW TYPEWRITER ENTRY ═══ ")
	fv.Clear()
}

// ShowForEdit prepares the form for editing an existing entry
func (fv *FormView) ShowForEdit(tw *models.Typewriter) {
	fv.editMode = true
	fv.editData = tw

	fv.form.SetTitle(" ═══ MODIFY TYPEWRITER ENTRY ═══ ")

	// Populate fields
	fv.form.GetFormItemByLabel("Manufacturer").(*tview.InputField).SetText(tw.Manufacturer)
	fv.form.GetFormItemByLabel("Model").(*tview.InputField).SetText(tw.Model)
	fv.form.GetFormItemByLabel("Year").(*tview.InputField).SetText(strconv.Itoa(tw.Year))
	fv.form.GetFormItemByLabel("Serial").(*tview.InputField).SetText(tw.Serial)

	// Set condition dropdown
	conditions := []string{"Excellent", "Good", "Fair", "Poor"}
	for i, cond := range conditions {
		if cond == tw.Condition {
			fv.form.GetFormItemByLabel("Condition").(*tview.DropDown).SetCurrentOption(i)
			break
		}
	}
}

// Clear clears all form fields
func (fv *FormView) Clear() {
	fv.form.GetFormItemByLabel("Manufacturer").(*tview.InputField).SetText("")
	fv.form.GetFormItemByLabel("Model").(*tview.InputField).SetText("")
	fv.form.GetFormItemByLabel("Year").(*tview.InputField).SetText("")
	fv.form.GetFormItemByLabel("Serial").(*tview.InputField).SetText("")
	fv.form.GetFormItemByLabel("Condition").(*tview.DropDown).SetCurrentOption(0)
}

// GetForm returns the underlying form widget
func (fv *FormView) GetForm() *tview.Form {
	return fv.form
}
