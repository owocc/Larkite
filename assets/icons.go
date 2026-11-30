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

// MessagesFilled returns the custom filled messages icon from assets/icons/messages-filled.svg.
var MessagesFilled = loadSVG("messages-filled.svg")

// ContactFilled returns the custom filled contact icon from assets/icons/contact-filled.svg.
var ContactFilled = loadSVG("contact-filled.svg")

// GroupFilled returns the custom filled group icon from assets/icons/group-filled.svg.
var GroupFilled = loadSVG("group-filled.svg")

// Plus returns the custom plus icon from assets/icons/plus.svg.
var Plus = loadSVG("plus.svg")

// Gear returns the custom gear icon from assets/icons/gear.svg.
var Gear = loadSVG("gear.svg")

// Paintbrush returns the custom paintbrush icon from assets/icons/paintbrush.svg.
var Paintbrush = loadSVG("paintbrush.svg")

// Code returns the custom code icon from assets/icons/code.svg.
var Code = loadSVG("code.svg")

// UsersFilled returns the custom filled users icon from assets/icons/users-filled.svg.
var UsersFilled = loadSVG("users-filled.svg")

// Fullscreen returns the custom fullscreen expand icon from assets/icons/fullscreen.svg.
var Fullscreen = loadSVG("fullscreen.svg")

// ChevronLeft returns the custom left chevron back icon from assets/icons/chevron-left.svg.
var ChevronLeft = loadSVG("chevron-left.svg")

// UserID returns the custom user-id detail icon from assets/icons/user-id.svg.
var UserID = loadSVG("user-id.svg")
