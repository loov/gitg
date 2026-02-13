package main

import (
	"context"
	"flag"
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	dark "github.com/thiagokokada/dark-mode-go"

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

	mth := material.NewTheme()
	mth.Shaper = text.NewShaper(text.WithCollection(fonts))
	mth.Face = font.Typeface("Cascadia Code")
	mth.TextSize = unit.Sp(*textSize)

	isDark, _ := dark.IsDarkMode()
	var colors Colors
	if isDark {
		colors = DarkColors()
	} else {
		colors = LightColors()
	}

	th := NewTheme(mth, colors)

	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("gitg"),
			app.Size(unit.Dp(1200), unit.Dp(800)),
		)

		ui := NewUI(th, *dir, w)

		go func() {
			ctx := context.Background()
			events, _, err := dark.WatchDarkMode(ctx)
			if err != nil {
				return
			}
			for isDark := range events {
				if isDark {
					ui.colors.Set(DarkColors())
				} else {
					ui.colors.Set(LightColors())
				}
			}
		}()

		if err := ui.Run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()

	app.Main()
}
