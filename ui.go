package main

import (
	"context"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"loov.dev/gitg/async"
)

// UI is the top-level application state.
type UI struct {
	Theme *Theme
	Dir   string

	Commits  CommitList
	DiffView DiffView
	Splitter Splitter

	focusDiff bool

	// Background loading.
	commits *async.Value[[]Commit]
	diff    *async.Request[string]
	search  *async.Request[[]Commit]
	colors  *async.Value[Colors]

	lastQuery string
}

// NewUI creates a new UI.
func NewUI(th *Theme, dir string, w *app.Window) *UI {
	ui := &UI{
		Theme:    th,
		Dir:      dir,
		Commits:  NewCommitList(th),
		DiffView: NewDiffView(th),
		Splitter: Splitter{Ratio: 0.4, Axis: layout.Vertical},
		commits:  async.NewValue[[]Commit](w),
		diff:     async.NewRequest[string](w),
		search:   async.NewRequest[[]Commit](w),
		colors:   async.NewValue[Colors](w),
	}
	return ui
}

// Run is the main event loop.
func (ui *UI) Run(w *app.Window) error {
	var ops op.Ops

	ui.commits.Go(func() []Commit {
		commits, err := LoadCommits(ui.Dir)
		if err != nil {
			return nil
		}
		return commits
	})

	for {
		ev := w.Event()

		for commits := range ui.commits.Changes(ui) {
			ui.Commits.SetCommits(commits)
			ui.loadSelectedDiff()
		}
		for diff, err := range ui.diff.Changes(ui) {
			if err != nil {
				diff = "Error loading diff: " + err.Error()
			}
			ui.DiffView.SetDiff(diff, ui.Theme)
		}
		for colors := range ui.colors.Changes(ui) {
			ui.Theme.SetColors(colors)
			ui.DiffView.Restyle(ui.Theme)
		}
		for results, err := range ui.search.Changes(ui) {
			if err != nil {
				continue
			}
			ui.Commits.UpdateFilter(results)
			ui.loadSelectedDiff()
		}

		switch e := ev.(type) {
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			ui.Layout(gtx)
			e.Frame(gtx.Ops)
		case app.DestroyEvent:
			return e.Err
		}
	}
}

func (ui *UI) loadSelectedDiff() {
	sel := ui.Commits.Selected()
	if sel == nil {
		return
	}
	hash := sel.Hash
	dir := ui.Dir
	ui.diff.Go(func(ctx context.Context) (string, error) {
		return LoadDiff(ctx, dir, hash)
	})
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
			ui.search.Go(func(ctx context.Context) ([]Commit, error) {
				return SearchCommits(ctx, dir, query)
			})
		}
	}

	paint.Fill(gtx.Ops, ui.Theme.Bg)

	selChanged := false

	ui.Splitter.Layout(gtx, ui.Theme.Colors.SplitterColor,
		func(gtx layout.Context) layout.Dimensions {
			selChanged = ui.Commits.Layout(ui.Theme, gtx)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		},
		func(gtx layout.Context) layout.Dimensions {
			return ui.DiffView.Layout(ui.Theme, gtx)
		},
	)

	if selChanged {
		ui.loadSelectedDiff()
	}
}
