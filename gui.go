//go:build windows || linux || darwin
// +build windows linux darwin

package main

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// GUI manages the application's graphical user interface
type GUI struct {
	app            fyne.App
	window         fyne.Window
	config         *Config
	watcherManager *WatcherManager
	logger         *Logger

	// UI components
	dirTable     *widget.Table
	formatSelect *widget.Select
	logDirEntry  *widget.Entry
	logPathLabel *widget.Label
	logViewer    *widget.Entry
	addBtn       *widget.Button
	editBtn      *widget.Button
	removeBtn    *widget.Button
	refreshBtn   *widget.Button

	// State
	selectedRow int
}

// NewGUI creates and initializes the GUI
func NewGUI(config *Config, watcherManager *WatcherManager, logger *Logger) (*GUI, error) {
	myApp := app.NewWithID("com.filewatcher.app")
	window := myApp.NewWindow("File Watcher")
	window.Resize(fyne.NewSize(1000, 700))
	
	// Center window on screen to ensure it's visible
	window.CenterOnScreen()
	
	// Center window on screen
	window.CenterOnScreen()

	gui := &GUI{
		app:            myApp,
		window:         window,
		config:         config,
		watcherManager: watcherManager,
		logger:         logger,
		selectedRow:    -1,
	}

	// Build UI - this may fail, so we catch errors
	if err := gui.buildUI(); err != nil {
		return nil, fmt.Errorf("failed to build UI: %w", err)
	}

	return gui, nil
}

// buildUI constructs the user interface
func (g *GUI) buildUI() error {
	// Directory management section
	dirLabel := widget.NewLabel("Monitored Directories:")
	g.dirTable = widget.NewTable(
		func() (int, int) {
			dirs := g.config.GetDirectories()
			return len(dirs), 4
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			dirs := g.config.GetDirectories()
			if id.Row >= len(dirs) {
				return
			}
			dir := dirs[id.Row]
			label := obj.(*widget.Label)

			switch id.Col {
			case 0:
				label.SetText(dir.Path)
			case 1:
				if dir.IsSMB {
					label.SetText("SMB")
				} else if dir.IsNFS {
					label.SetText("NFS")
				} else {
					label.SetText("Local")
				}
			case 2:
				if dir.Username != "" {
					label.SetText(dir.Username)
				} else {
					label.SetText("-")
				}
			case 3:
				if dir.IsSMB || dir.IsNFS {
					label.SetText("Yes")
				} else {
					label.SetText("No")
				}
			}
		},
	)
	g.dirTable.SetColumnWidth(0, 300)
	g.dirTable.SetColumnWidth(1, 80)
	g.dirTable.SetColumnWidth(2, 150)
	g.dirTable.SetColumnWidth(3, 80)

	// Track selected row
	g.dirTable.OnSelected = func(id widget.TableCellID) {
		g.selectedRow = id.Row
	}
	g.selectedRow = -1

	// Buttons for directory management
	g.addBtn = widget.NewButton("Add Directory", g.showAddDirectoryDialog)
	g.editBtn = widget.NewButton("Edit Directory", g.showEditDirectoryDialog)
	g.removeBtn = widget.NewButton("Remove Directory", g.removeDirectory)
	g.refreshBtn = widget.NewButton("Refresh", g.refreshDirectoryTable)

	dirButtons := container.NewHBox(g.addBtn, g.editBtn, g.removeBtn, g.refreshBtn)

	// Log format selection
	formatLabel := widget.NewLabel("Log Format:")
	g.formatSelect = widget.NewSelect([]string{"text", "json"}, func(selected string) {
		if err := g.config.SetLogFormat(selected); err != nil {
			dialog.ShowError(err, g.window)
			return
		}
		if err := g.logger.UpdateFormat(selected); err != nil {
			dialog.ShowError(err, g.window)
			return
		}
		g.refreshLogViewer()
	})
	g.formatSelect.SetSelected(g.config.GetLogFormat())

	// Log directory
	logDirLabel := widget.NewLabel("Log Directory:")
	g.logDirEntry = widget.NewEntry()
	g.logDirEntry.SetText(g.config.GetLogDir())
	logDirBtn := widget.NewButton("Browse...", g.showLogDirDialog)
	applyLogDirBtn := widget.NewButton("Apply", g.applyLogDir)

	logDirContainer := container.NewBorder(nil, nil, nil, container.NewHBox(logDirBtn, applyLogDirBtn), g.logDirEntry)

	// Current log path display
	logPathLabel := widget.NewLabel("Current Log File:")
	g.logPathLabel = widget.NewLabel(g.logger.GetLogPath())
	g.logPathLabel.Wrapping = fyne.TextWrapWord

	// Log viewer
	logViewerLabel := widget.NewLabel("Log Viewer (Last 100 lines):")
	g.logViewer = widget.NewMultiLineEntry()
	g.logViewer.Disable() // Make read-only
	g.logViewer.Wrapping = fyne.TextWrapWord

	refreshLogBtn := widget.NewButton("Refresh Logs", g.refreshLogViewer)
	clearLogBtn := widget.NewButton("Clear Viewer", func() {
		g.logViewer.SetText("")
	})

	logViewerButtons := container.NewHBox(refreshLogBtn, clearLogBtn)

	// Layout
	settingsContainer := container.NewVBox(
		formatLabel,
		g.formatSelect,
		widget.NewSeparator(),
		logDirLabel,
		logDirContainer,
		widget.NewSeparator(),
		logPathLabel,
		g.logPathLabel,
	)

	leftPanel := container.NewBorder(
		dirLabel,
		dirButtons,
		nil,
		nil,
		container.NewScroll(g.dirTable),
	)

	rightPanel := container.NewVBox(
		settingsContainer,
		widget.NewSeparator(),
		logViewerLabel,
		logViewerButtons,
		container.NewScroll(g.logViewer),
	)

	content := container.NewHSplit(leftPanel, rightPanel)
	content.SetOffset(0.5)

	g.window.SetContent(content)

	// Initial refresh
	g.refreshDirectoryTable()
	g.refreshLogViewer()

	// Auto-refresh log viewer every 5 seconds
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			g.refreshLogViewer()
		}
	}()
	
	return nil
}

// showAddDirectoryDialog shows dialog to add a new directory
func (g *GUI) showAddDirectoryDialog() {
	g.showDirectoryDialog("", DirectoryConfig{})
}

// showEditDirectoryDialog shows dialog to edit selected directory
func (g *GUI) showEditDirectoryDialog() {
	selected := g.selectedRow
	if selected < 0 {
		dialog.ShowInformation("No Selection", "Please select a directory to edit.", g.window)
		return
	}

	dirs := g.config.GetDirectories()
	if selected >= len(dirs) {
		return
	}

	dir := dirs[selected]
	// Load password from keyring if username is set
	if dir.Username != "" {
		// Password should already be loaded in config, but ensure it's available
		// The config.GetDirectories() returns directories with passwords loaded
	}
	g.showDirectoryDialog(dir.Path, dir)
}

// showDirectoryDialog shows a dialog for adding/editing directory
func (g *GUI) showDirectoryDialog(oldPath string, dir DirectoryConfig) {
	dialogWindow := g.app.NewWindow("Directory Configuration")
	dialogWindow.Resize(fyne.NewSize(500, 400))

	pathEntry := widget.NewEntry()
	pathEntry.SetText(dir.Path)

	usernameEntry := widget.NewEntry()
	usernameEntry.SetText(dir.Username)

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetText(dir.Password)

	smbCheck := widget.NewCheck("SMB (UNC Path)", nil)
	smbCheck.SetChecked(dir.IsSMB)

	nfsCheck := widget.NewCheck("NFS Mount", nil)
	nfsCheck.SetChecked(dir.IsNFS)

	// Update checkboxes mutually exclusively
	smbCheck.OnChanged = func(checked bool) {
		if checked {
			nfsCheck.SetChecked(false)
		}
	}
	nfsCheck.OnChanged = func(checked bool) {
		if checked {
			smbCheck.SetChecked(false)
		}
	}

	saveBtn := widget.NewButton("Save", func() {
		newDir := DirectoryConfig{
			Path:     strings.TrimSpace(pathEntry.Text),
			Username: strings.TrimSpace(usernameEntry.Text),
			Password: passwordEntry.Text,
			IsSMB:    smbCheck.Checked,
			IsNFS:    nfsCheck.Checked,
		}

		if newDir.Path == "" {
			dialog.ShowError(fmt.Errorf("path cannot be empty"), dialogWindow)
			return
		}

		var err error
		if oldPath == "" {
			// Add new directory
			err = g.config.AddDirectory(newDir)
			if err == nil {
				// Add watcher
				if err = g.watcherManager.AddWatcher(newDir); err != nil {
					dialog.ShowError(fmt.Errorf("failed to start watching: %w", err), dialogWindow)
					return
				}
			}
		} else {
			// Update existing directory
			// Remove old watcher
			if err = g.watcherManager.RemoveWatcher(oldPath); err != nil {
				fmt.Printf("Warning: failed to remove watcher: %v\n", err)
			}
			// Update config
			err = g.config.UpdateDirectory(oldPath, newDir)
			if err == nil {
				// Add new watcher
				if err = g.watcherManager.AddWatcher(newDir); err != nil {
					dialog.ShowError(fmt.Errorf("failed to start watching: %w", err), dialogWindow)
					return
				}
			}
		}

		if err != nil {
			dialog.ShowError(err, dialogWindow)
		} else {
			g.refreshDirectoryTable()
			dialogWindow.Close()
		}
	})

	cancelBtn := widget.NewButton("Cancel", func() {
		dialogWindow.Close()
	})

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Directory Path:", Widget: pathEntry},
			{Text: "Username (for SMB/NFS):", Widget: usernameEntry},
			{Text: "Password (for SMB/NFS):", Widget: passwordEntry},
			{Text: "Network Type:", Widget: container.NewHBox(smbCheck, nfsCheck)},
		},
		OnSubmit: func() {
			saveBtn.OnTapped()
		},
		OnCancel: func() {
			cancelBtn.OnTapped()
		},
	}

	content := container.NewVBox(
		form,
		container.NewHBox(saveBtn, cancelBtn),
	)

	dialogWindow.SetContent(content)
	dialogWindow.CenterOnScreen()
	dialogWindow.Show()
}

// removeDirectory removes the selected directory
func (g *GUI) removeDirectory() {
	selected := g.selectedRow
	if selected < 0 {
		dialog.ShowInformation("No Selection", "Please select a directory to remove.", g.window)
		return
	}

	dirs := g.config.GetDirectories()
	if selected >= len(dirs) {
		return
	}

	dir := dirs[selected]

	// Confirm deletion
	dialog.ShowConfirm("Confirm Removal",
		fmt.Sprintf("Remove directory '%s' from monitoring?", dir.Path),
		func(confirmed bool) {
			if !confirmed {
				return
			}

			// Remove watcher
			if err := g.watcherManager.RemoveWatcher(dir.Path); err != nil {
				fmt.Printf("Warning: failed to remove watcher: %v\n", err)
			}

			// Remove from config
			if err := g.config.RemoveDirectory(dir.Path); err != nil {
				dialog.ShowError(err, g.window)
			} else {
				g.refreshDirectoryTable()
			}
		}, g.window)
}

// showLogDirDialog shows a directory picker for log directory
func (g *GUI) showLogDirDialog() {
	dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			// Ignore cancellation errors
			return
		}
		if uri != nil {
			g.logDirEntry.SetText(uri.Path())
		}
	}, g.window)
}

// applyLogDir applies the new log directory
func (g *GUI) applyLogDir() {
	newDir := strings.TrimSpace(g.logDirEntry.Text)
	if newDir == "" {
		dialog.ShowError(fmt.Errorf("log directory cannot be empty"), g.window)
		return
	}

	// Update config
	if err := g.config.SetLogDir(newDir); err != nil {
		dialog.ShowError(err, g.window)
		return
	}

	// Update logger
	if err := g.logger.UpdateLogDir(newDir); err != nil {
		dialog.ShowError(err, g.window)
		return
	}

	// Update UI
	g.logPathLabel.SetText(g.logger.GetLogPath())
	g.refreshLogViewer()

	dialog.ShowInformation("Success", "Log directory updated successfully.", g.window)
}

// refreshDirectoryTable refreshes the directory table
func (g *GUI) refreshDirectoryTable() {
	g.dirTable.Refresh()
}

// refreshLogViewer refreshes the log viewer content
func (g *GUI) refreshLogViewer() {
	logs, err := g.logger.ReadLogs(100)
	if err != nil {
		g.logViewer.SetText(fmt.Sprintf("Error reading logs: %v", err))
		return
	}

	content := strings.Join(logs, "\n")
	g.logViewer.SetText(content)

	// Auto-scroll to bottom
	g.logViewer.CursorRow = len(logs)
	g.logPathLabel.SetText(g.logger.GetLogPath())
}

// Run starts the GUI application
func (g *GUI) Run() {
	g.window.ShowAndRun()
}

// Stop stops the GUI application
func (g *GUI) Stop() {
	g.window.Close()
}
