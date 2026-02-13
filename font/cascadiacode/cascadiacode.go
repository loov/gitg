// Package cascadiacode exports Cascadia Code fonts as a []font.FontFace.
//
// See https://github.com/microsoft/cascadia-code for more information.
// The fonts are licensed under the SIL Open Font License, Version 1.1.
package cascadiacode

import (
	_ "embed"
	"fmt"
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

var (
	once       sync.Once
	collection []font.FontFace
)

//go:embed CascadiaCode-Regular.ttf
var regular []byte

//go:embed CascadiaCode-Bold.ttf
var bold []byte

//go:embed CascadiaCode-Italic.ttf
var italic []byte

//go:embed CascadiaCode-BoldItalic.ttf
var boldItalic []byte

// Collection returns a collection of all available Cascadia Code font faces.
func Collection() []font.FontFace {
	once.Do(func() {
		register(regular)
		register(bold)
		register(italic)
		register(boldItalic)
		n := len(collection)
		collection = collection[:n:n]
	})
	return collection
}

func register(ttf []byte) {
	faces, err := opentype.ParseCollection(ttf)
	if err != nil {
		panic(fmt.Errorf("failed to parse font: %v", err))
	}
	collection = append(collection, faces[0])
}
