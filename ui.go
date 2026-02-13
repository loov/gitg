package main

import (
	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// UI is the top-level application state.
type UI struct {
	Theme *Theme
	Dir   string

	Commits    CommitList
	DiffView   DiffView
	focusDiff  bool
	lastCommit string

	// Background loading channels.
	commitsCh chan []Commit
	diffCh    chan diffResult
	searchCh  chan []Commit
	colorsCh  chan Colors

	lastQuery string
}

type diffResult struct {
	hash string
	diff string
}

// NewUI creates a new UI.
func NewUI(th *Theme, dir string) *UI {
	ui := &UI{
		Theme:     th,
		Dir:       dir,
		Commits:   NewCommitList(th),
		DiffView:  NewDiffView(th),
		commitsCh: make(chan []Commit, 1),
		diffCh:    make(chan diffResult, 1),
		searchCh:  make(chan []Commit, 1),
		colorsCh:  make(chan Colors, 1),
	}
	return ui
}

// Run is the main event loop.
func (ui *UI) Run(w *app.Window) error {
	var ops op.Ops

	// Load initial commits in background.
	go func() {
		commits, err := LoadCommits(ui.Dir)
		if err != nil {
			return
		}
		ui.commitsCh <- commits
		w.Invalidate()
	}()

	events := make(chan event.Event)
	acks := make(chan struct{})

	go func() {
		for {
			ev := w.Event()
			events <- ev
			<-acks
			if _, ok := ev.(app.DestroyEvent); ok {
				return
			}
		}
	}()

	for {
		select {
		case commits := <-ui.commitsCh:
			ui.Commits.SetCommits(commits)
			ui.loadSelectedDiff()

		case result := <-ui.diffCh:
			if result.hash == ui.lastCommit {
				ui.DiffView.SetDiff(result.diff, ui.Theme)
			}
			w.Invalidate()

		case colors := <-ui.colorsCh:
			ui.Theme.SetColors(colors)
			ui.DiffView.Restyle(ui.Theme)
			w.Invalidate()

		case results := <-ui.searchCh:
			ui.Commits.UpdateFilter(results)
			ui.loadSelectedDiff()
			w.Invalidate()

		case e := <-events:
			switch e := e.(type) {
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				ui.Layout(gtx)
				e.Frame(gtx.Ops)
			case app.DestroyEvent:
				acks <- struct{}{}
				return e.Err
			}
			acks <- struct{}{}
		}
	}
}

func (ui *UI) loadSelectedDiff() {
	sel := ui.Commits.Selected()
	if sel == nil {
		return
	}
	hash := sel.Hash
	if hash == ui.lastCommit {
		return
	}
	ui.lastCommit = hash
	dir := ui.Dir
	go func() {
		diff, err := LoadDiff(dir, hash)
		if err != nil {
			diff = "Error loading diff: " + err.Error()
		}
		ui.diffCh <- diffResult{hash: hash, diff: diff}
	}()
}

// Layout draws the entire UI.
func (ui *UI) Layout(gtx layout.Context) {
	// Handle global key events.
	size := gtx.Constraints.Max
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, ui)

	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameTab},
			key.Filter{Name: "F", Required: key.ModCtrl},
			key.Filter{Name: key.NameEscape},
		)
		if !ok {
			break
		}
		switch ev := ev.(type) {
		case key.Event:
			if ev.State == key.Press {
				switch {
				case ev.Name == key.NameTab:
					ui.focusDiff = !ui.focusDiff
					if ui.focusDiff {
						gtx.Execute(key.FocusCmd{Tag: &ui.DiffView.editor})
					} else {
						gtx.Execute(key.FocusCmd{Tag: &ui.Commits.List})
					}
				case ev.Name == "F" && ev.Modifiers.Contain(key.ModCtrl):
					gtx.Execute(key.FocusCmd{Tag: &ui.Commits.Search})
				case ev.Name == key.NameEscape:
					if ui.Commits.Search.Text() != "" {
						ui.Commits.Search.SetText("")
						ui.Commits.Filtered = ui.Commits.All
						if len(ui.Commits.Filtered) > 0 {
							ui.Commits.List.Selected = 0
						}
					}
					gtx.Execute(key.FocusCmd{Tag: &ui.Commits.List})
				}
			}
		}
	}

	// Check for search changes and trigger background search.
	query := ui.Commits.Query()
	if query != ui.lastQuery {
		ui.lastQuery = query
		if query == "" {
			ui.Commits.Filtered = ui.Commits.All
			if len(ui.Commits.Filtered) > 0 && ui.Commits.List.Selected < 0 {
				ui.Commits.List.Selected = 0
			}
		} else {
			dir := ui.Dir
			go func() {
				results, err := SearchCommits(dir, query)
				if err != nil {
					return
				}
				ui.searchCh <- results
			}()
		}
	}

	paint.Fill(gtx.Ops, ui.Theme.Bg)

	selChanged := false

	layout.Flex{
		Axis: layout.Vertical,
	}.Layout(gtx,
		layout.Flexed(0.4, func(gtx layout.Context) layout.Dimensions {
			selChanged = ui.Commits.Layout(ui.Theme, gtx)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
		layout.Rigid(HorizontalLine{Height: 2, Color: ui.Theme.Colors.SplitterColor}.Layout),
		layout.Flexed(0.6, func(gtx layout.Context) layout.Dimensions {
			return ui.DiffView.Layout(ui.Theme, gtx)
		}),
	)

	if selChanged {
		ui.loadSelectedDiff()
	}
}
