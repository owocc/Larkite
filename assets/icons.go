package assets

import (
	"embed"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
)

//go:embed icons/*.svg
var iconsFS embed.FS

func loadSVG(name string) func() *core.SVG {
	return sync.OnceValue(func() *core.SVG {
		data, err := iconsFS.ReadFile("icons/" + name)
		if err != nil {
			panic(err)
		}
		return core.MustParseSVG(data)
	})
}

// EmojiCircleOutline returns the custom emoji picker icon from assets/icons/emoji-circle-outline.svg.
var EmojiCircleOutline = loadSVG("emoji-circle-outline.svg")

// Paperclip returns the custom attachment paperclip icon from assets/icons/paperclip.svg.
var Paperclip = loadSVG("paperclip.svg")

// SendFilled returns the custom filled send icon from assets/icons/send-filled.svg.
var SendFilled = loadSVG("send-filled.svg")

// Search returns the custom search icon from assets/icons/search.svg.
var Search = loadSVG("search.svg")

// MoreHFilled returns the custom horizontal more icon from assets/icons/more-h-filled.svg.
var MoreHFilled = loadSVG("more-h-filled.svg")
