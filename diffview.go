package main

import (
	"image"
	"image/color"
	"strings"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

var (
	diffAddColor    = color.NRGBA{R: 0x22, G: 0x8B, B: 0x22, A: 0xFF} // green
	diffRemoveColor = color.NRGBA{R: 0xCC, G: 0x33, B: 0x33, A: 0xFF} // red
	diffHunkColor   = color.NRGBA{R: 0x00, G: 0xAA, B: 0xBB, A: 0xFF} // cyan
	diffHeaderColor = color.NRGBA{R: 0x33, G: 0x33, B: 0x99, A: 0xFF} // blue
	diffNormalColor = color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xFF} // dark gray

	diffAddBg    = color.NRGBA{R: 0xE6, G: 0xFF, B: 0xE6, A: 0xFF}
	diffRemoveBg = color.NRGBA{R: 0xFF, G: 0xE6, B: 0xE6, A: 0xFF}

	selectionColor = color.NRGBA{R: 0xAD, G: 0xD6, B: 0xFF, A: 0xFF}
)

// DiffFile represents a changed file in the diff.
type DiffFile struct {
	Name string
	Line int // line index where this file's diff starts
}

// DiffView displays a diff with colored, selectable lines and a file list.
type DiffView struct {
	lines       []string
	selectables []widget.Selectable
	list        widget.List

	files    []DiffFile
	fileList SelectList
}

// NewDiffView creates a new DiffView.
func NewDiffView(th *material.Theme) DiffView {
	return DiffView{
		list: widget.List{
			List: layout.List{
				Axis: layout.Vertical,
			},
		},
		fileList: NewVerticalSelectList(unit.Dp(th.TextSize) + 4),
	}
}

// SetDiff parses the diff text into lines with tab expansion.
func (dv *DiffView) SetDiff(diff string) {
	if diff == "" {
		dv.lines = nil
		dv.selectables = nil
		dv.files = nil
	} else {
		raw := strings.Split(diff, "\n")
		dv.lines = make([]string, len(raw))
		for i, line := range raw {
			dv.lines[i] = expandTabs(line, 4)
		}
		dv.selectables = make([]widget.Selectable, len(dv.lines))
		dv.files = parseDiffFiles(dv.lines)
	}
	dv.list.Position = layout.Position{}
	dv.fileList.Selected = -1
}

func expandTabs(s string, tabWidth int) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	var buf strings.Builder
	col := 0
	for _, r := range s {
		if r == '\t' {
			spaces := tabWidth - (col % tabWidth)
			for range spaces {
				buf.WriteByte(' ')
			}
			col += spaces
		} else {
			buf.WriteRune(r)
			col++
		}
	}
	return buf.String()
}

func parseDiffFiles(lines []string) []DiffFile {
	var files []DiffFile
	for i, line := range lines {
		if strings.HasPrefix(line, "diff --git ") {
			// "diff --git a/foo.go b/foo.go" -> "foo.go"
			name := line
			if idx := strings.Index(line, " b/"); idx >= 0 {
				name = line[idx+3:]
			}
			files = append(files, DiffFile{Name: name, Line: i})
		}
	}
	return files
}

// Layout draws the diff view with file list on the right.
func (dv *DiffView) Layout(th *material.Theme, gtx layout.Context) layout.Dimensions {
	prevFileSelected := dv.fileList.Selected

	dims := layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return dv.layoutDiff(th, gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if len(dv.files) == 0 {
				return layout.Dimensions{}
			}
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Rigid(VerticalLine{Width: 1, Color: splitterColor}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return dv.layoutFileList(th, gtx)
				}),
			)
		}),
	)

	if dv.fileList.Selected != prevFileSelected &&
		dv.fileList.Selected >= 0 && dv.fileList.Selected < len(dv.files) {
		dv.list.Position = layout.Position{
			First: dv.files[dv.fileList.Selected].Line,
		}
	}

	return dims
}

func (dv *DiffView) layoutDiff(th *material.Theme, gtx layout.Context) layout.Dimensions {
	return FocusBorder(th, gtx.Focused(dv)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		gtx.Constraints = layout.Exact(size)
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()

		event.Op(gtx.Ops, dv)

		lineHeight := gtx.Metric.Sp(th.TextSize * 12 / 10)

		for {
			ev, ok := gtx.Event(
				key.FocusFilter{Target: dv},
				key.Filter{Focus: dv, Name: key.NameSpace},
				key.Filter{Focus: dv, Name: key.NamePageDown},
				key.Filter{Focus: dv, Name: key.NamePageUp},
				key.Filter{Focus: dv, Name: key.NameHome},
				key.Filter{Focus: dv, Name: key.NameEnd},
				key.Filter{Focus: dv, Name: key.NameUpArrow},
				key.Filter{Focus: dv, Name: key.NameDownArrow},
			)
			if !ok {
				break
			}
			switch ev := ev.(type) {
			case key.Event:
				if ev.State == key.Press {
					pos := &dv.list.Position
					switch ev.Name {
					case key.NameSpace, key.NamePageDown:
						pos.First += pos.Count
					case key.NamePageUp:
						pos.First -= pos.Count
					case key.NameHome:
						*pos = layout.Position{}
					case key.NameEnd:
						pos.First = len(dv.lines) - pos.Count
					case key.NameDownArrow:
						pos.First += 3
					case key.NameUpArrow:
						pos.First -= 3
					}
					if pos.First < 0 {
						pos.First = 0
					}
					if pos.First >= len(dv.lines) {
						pos.First = len(dv.lines) - 1
					}
					if pos.First < 0 {
						pos.First = 0
					}
					gtx.Execute(op.InvalidateCmd{})
				}
			}
		}

		style := material.List(th, &dv.list)
		style.AnchorStrategy = material.Overlay
		return style.Layout(gtx, len(dv.lines),
			func(gtx layout.Context, index int) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Point{
					X: gtx.Constraints.Max.X,
					Y: lineHeight,
				})
				return dv.layoutLine(th, gtx, index)
			})
	})
}

func (dv *DiffView) layoutLine(th *material.Theme, gtx layout.Context, index int) layout.Dimensions {
	line := dv.lines[index]
	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()

	fg, bg, bold := diffLineStyle(line)

	if bg != (color.NRGBA{}) {
		paint.Fill(gtx.Ops, bg)
	}

	inset := layout.Inset{Left: 4, Right: 4}
	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		label := material.Body1(th, line)
		label.State = &dv.selectables[index]
		label.SelectionColor = selectionColor
		label.Color = fg
		label.MaxLines = 1
		label.Font = font.Font{Typeface: "Go Mono,monospace"}
		if bold {
			label.Font.Weight = font.Bold
		}
		gtx.Constraints.Max.X = maxLineWidth
		return label.Layout(gtx)
	})
}

func (dv *DiffView) layoutFileList(th *material.Theme, gtx layout.Context) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Metric.Sp(th.TextSize * 16)
	gtx.Constraints.Max.X = gtx.Metric.Sp(th.TextSize * 16)

	return dv.fileList.Layout(th, gtx, len(dv.files),
		func(gtx layout.Context, index int) layout.Dimensions {
			file := &dv.files[index]
			defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()

			style := dv.fileList.ItemStyle(th, gtx, index)
			if style.Background != (color.NRGBA{}) {
				paint.Fill(gtx.Ops, style.Background)
			}

			inset := layout.Inset{Top: 1, Bottom: 1, Left: 4, Right: 4}
			return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				label := material.Body1(th, file.Name)
				label.Color = style.Foreground
				label.MaxLines = 1
				label.TextSize = th.TextSize * 8 / 10
				return label.Layout(gtx)
			})
		})
}

func diffLineStyle(line string) (fg, bg color.NRGBA, bold bool) {
	switch {
	case strings.HasPrefix(line, "diff --git"):
		return diffHeaderColor, color.NRGBA{}, true
	case strings.HasPrefix(line, "index "),
		strings.HasPrefix(line, "--- "),
		strings.HasPrefix(line, "+++ "),
		strings.HasPrefix(line, "new file"),
		strings.HasPrefix(line, "deleted file"),
		strings.HasPrefix(line, "similarity"),
		strings.HasPrefix(line, "rename "):
		return diffHeaderColor, color.NRGBA{}, false
	case strings.HasPrefix(line, "@@"):
		return diffHunkColor, color.NRGBA{}, false
	case strings.HasPrefix(line, "+"):
		return diffAddColor, diffAddBg, false
	case strings.HasPrefix(line, "-"):
		return diffRemoveColor, diffRemoveBg, false
	default:
		return diffNormalColor, color.NRGBA{}, false
	}
}
