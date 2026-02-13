package main

import (
	"flag"
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"loov.dev/gitg/font/cascadiacode"
)

func main() {
	dir := flag.String("C", "", "repository path (default: current directory)")
	textSize := flag.Int("text-size", 12, "default font size")
	flag.Parse()

	if *dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			log.Fatal(err)
		}
		*dir = wd
	}

	fonts := gofont.Collection()
	fonts = append(fonts, cascadiacode.Collection()...)

	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(fonts))
	th.Face = font.Typeface("Cascadia Code")
	th.TextSize = unit.Sp(*textSize)

	ui := NewUI(th, *dir)

	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("gitg"),
			app.Size(unit.Dp(1200), unit.Dp(800)),
		)
		if err := ui.Run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()

	app.Main()
}
