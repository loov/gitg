package main

import (
	"image"
	"image/color"
	"strings"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

var (
	commitColor     = color.NRGBA{R: 0xBB, G: 0x88, B: 0x00, A: 0xFF} // yellow/gold
	commitMetaColor = color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xFF} // gray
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
	editor   StyledEditor
	list     widget.List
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

// SetDiff parses the diff text into styled lines with tab expansion.
func (dv *DiffView) SetDiff(diff string) {
	if diff == "" {
		dv.editor.SetLines(nil)
		dv.files = nil
	} else {
		raw := strings.Split(diff, "\n")
		lines := make([]StyledLine, len(raw))
		inDiff := false
		for i, orig := range raw {
			display := expandTabs(orig, 4)
			if strings.HasPrefix(display, "diff --git") {
				inDiff = true
			}
			fg, bg, bold := diffLineStyle(display, inDiff)
			lines[i] = StyledLine{
				Text:         display,
				OriginalText: orig,
				Foreground:   fg,
				Background:   bg,
				Bold:         bold,
			}
		}
		dv.editor.SetLines(lines)
		dv.files = parseDiffFiles(lines)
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

func parseDiffFiles(lines []StyledLine) []DiffFile {
	var files []DiffFile
	for i, line := range lines {
		if strings.HasPrefix(line.Text, "diff --git ") {
			name := line.Text
			if idx := strings.Index(line.Text, " b/"); idx >= 0 {
				name = line.Text[idx+3:]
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
	return FocusBorder(th, gtx.Focused(&dv.editor)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		gtx.Constraints = layout.Exact(size)
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()

		event.Op(gtx.Ops, &dv.editor)

		lineHeight := gtx.Metric.Sp(th.TextSize * 12 / 10)
		charWidth := MeasureCharWidth(th, gtx)
		leftInset := gtx.Metric.Dp(4)
		numLines := len(dv.editor.Lines)

		for {
			ev, ok := gtx.Event(
				key.FocusFilter{Target: &dv.editor},
				// Selection keys.
				key.Filter{Focus: &dv.editor, Name: "A", Required: key.ModShortcut},
				key.Filter{Focus: &dv.editor, Name: "C", Required: key.ModShortcut},
				// Scroll keys.
				key.Filter{Focus: &dv.editor, Name: key.NameSpace},
				key.Filter{Focus: &dv.editor, Name: key.NamePageDown},
				key.Filter{Focus: &dv.editor, Name: key.NamePageUp},
				key.Filter{Focus: &dv.editor, Name: key.NameHome},
				key.Filter{Focus: &dv.editor, Name: key.NameEnd},
				key.Filter{Focus: &dv.editor, Name: key.NameUpArrow},
				key.Filter{Focus: &dv.editor, Name: key.NameDownArrow},
				// Pointer.
				pointer.Filter{Target: &dv.editor, Kinds: pointer.Press | pointer.Drag | pointer.Release},
			)
			if !ok {
				break
			}

			switch ev := ev.(type) {
			case pointer.Event:
				dv.editor.HandlePointer(gtx, ev, lineHeight, charWidth, leftInset, dv.list.Position)
			case key.Event:
				if ev.State == key.Press {
					switch ev.Name {
					case "A":
						dv.editor.SelectAll()
						gtx.Execute(op.InvalidateCmd{})
					case "C":
						dv.editor.CopyToClipboard(gtx)
					default:
						pos := &dv.list.Position
						switch ev.Name {
						case key.NameSpace, key.NamePageDown:
							pos.First += pos.Count
						case key.NamePageUp:
							pos.First -= pos.Count
						case key.NameHome:
							*pos = layout.Position{}
						case key.NameEnd:
							pos.First = numLines - pos.Count
						case key.NameDownArrow:
							pos.First += 3
						case key.NameUpArrow:
							pos.First -= 3
						}
						if pos.First < 0 {
							pos.First = 0
						}
						if numLines > 0 && pos.First >= numLines {
							pos.First = numLines - 1
						}
						if pos.First < 0 {
							pos.First = 0
						}
						gtx.Execute(op.InvalidateCmd{})
					}
				}
			}
		}

		style := material.List(th, &dv.list)
		style.AnchorStrategy = material.Overlay
		return style.Layout(gtx, numLines,
			func(gtx layout.Context, index int) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Point{
					X: gtx.Constraints.Max.X,
					Y: lineHeight,
				})
				return dv.editor.LayoutLine(th, gtx, index, charWidth, selectionColor)
			})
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

func diffLineStyle(line string, inDiff bool) (fg, bg color.NRGBA, bold bool) {
	switch {
	case strings.HasPrefix(line, "commit "):
		return commitColor, color.NRGBA{}, true
	case !inDiff && (strings.HasPrefix(line, "Author:") ||
		strings.HasPrefix(line, "AuthorDate:") ||
		strings.HasPrefix(line, "Commit:") ||
		strings.HasPrefix(line, "CommitDate:") ||
		strings.HasPrefix(line, "Merge:")):
		return commitMetaColor, color.NRGBA{}, false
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
	case inDiff && strings.HasPrefix(line, "+"):
		return diffAddColor, diffAddBg, false
	case inDiff && strings.HasPrefix(line, "-"):
		return diffRemoveColor, diffRemoveBg, false
	default:
		return diffNormalColor, color.NRGBA{}, false
	}
}
