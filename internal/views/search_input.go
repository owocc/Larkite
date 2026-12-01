package views

import (
	"github.com/larkite/larkite/internal/theme"
	"github.com/larkite/larkite/internal/views/components"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// searchInput renders a unified full-pill (all-rounded) search input with an
// inline clear button, shared by the sidebar chat search and emoji picker search.
type searchInput struct {
	Value       func() string
	OnChange    func(string)
	OnSubmit    func(string)
	Placeholder string
	TestID      string
	Style       core.Style
}

// Render implements core.Node.
func (s searchInput) Render(cx *core.Scope) core.Node {
	colors := theme.Of(cx)
	sizes := components.SizeConfigFor(cx.Env())
	inputRef := &core.Ref{}
	clearTestID := ""
	if s.TestID != "" {
		clearTestID = s.TestID + "-clear"
	}

	clearBtn := core.Show{
		When: func() bool {
			return s.Value != nil && s.Value() != ""
		},
		Then: func(cx *core.Scope) core.Node {
			return base.Button{
				Label:  "清除搜索",
				TestID: clearTestID,
				Style: core.Style{
					Width:          core.Pt(sizes.SearchClearButtonSize),
					Height:         core.Pt(sizes.SearchClearButtonSize),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					CornerRadius:   9999,
					FlexShrink:     core.NoShrink,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Hover:  &core.Style{Background: colors.Hover()},
						Active: &core.Style{Background: colors.Pressed()},
					}
				},
				OnPress: func(core.PressEvent) {
					if s.OnChange != nil {
						s.OnChange("")
					}
				},
				Children: []core.Node{
					ui.Icon(lucide.X, sizes.SearchClearIconSize, colors.Muted),
				},
			}
		},
	}

	return core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          6,
			Height:       core.Pt(sizes.SearchInputHeight),
			Padding:      core.Edges{Left: 14, Right: 8},
			CornerRadius: 9999,
			Cursor:       core.CursorText,
		}.Merge(s.Style),
		StyleFunc: func() core.Style {
			bg := colors.Inset()
			return core.Style{
				Background: bg,
				Hover:      &core.Style{Background: ui.Mix(bg, colors.Text(), 0.04)},
			}
		},
		OnPress: func(core.PressEvent) {
			inputRef.Focus()
		},
		Children: []core.Node{
			core.Input{
				Ref:         inputRef,
				Value:       s.Value,
				OnChange:    s.OnChange,
				OnSubmit:    s.OnSubmit,
				Placeholder: s.Placeholder,
				Role:        core.RoleSearchField,
				TestID:      s.TestID,
				Style: core.Style{
					FlexGrow:          1,
					FlexShrink:        core.Shrink(1),
					MinWidth:          core.Pt(0),
					Height:            core.Pct(100),
					TextAlignVertical: core.TextAlignVerticalCenter,
					FontSize:          13,
					Padding:           core.All(0),
					BorderWidth:       0,
					Background:        core.Transparent,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Color:            colors.Text(),
						PlaceholderColor: colors.Faint(),
						CaretColor:       colors.Text(),
						SelectionColor:   cx.Palette().Selection,
					}
				},
			},
			clearBtn,
		},
	}
}
