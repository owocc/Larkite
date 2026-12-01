package components

import (
	"github.com/larkite/larkite/internal/state"
	viewcomp "github.com/larkite/larkite/internal/views/components"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// AvatarSource converts an optional URL into a core.ImageSource.
func AvatarSource(url string) core.ImageSource {
	if url == "" {
		return core.ImageSource{}
	}
	return core.Src(url)
}

// LabeledField renders a vertical label + ui.Input pair using the shared theme.
func LabeledField(cx *core.Scope, app *state.AppState, label, placeholder string, masked bool, sig *core.Signal[string]) core.Node {
	return core.View{
		Style: core.Style{Gap: 4},
		Children: []core.Node{
			core.Text{
				Content:   label,
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			ui.Input{
				Value:       sig.Get,
				OnChange:    sig.Set,
				Placeholder: placeholder,
				Masked:      masked,
				Style:       core.Style{Width: core.Pct(100)},
			},
		},
	}
}

// SectionDivider renders a Telegram-style inset band separating setting groups.
func SectionDivider(app *state.AppState) core.Node {
	return core.View{
		Style: core.Style{
			Height:  core.Pt(8),
			Borders: core.Edges{Top: 1, Bottom: 1},
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:  app.Theme.Inset(),
				BorderColor: app.Theme.Line(),
			}
		},
	}
}

// NavRow renders a clickable Telegram-style settings menu item with icon, label,
// optional trailing value text, and a right chevron.
func NavRow(
	cx *core.Scope,
	app *state.AppState,
	icon func() *core.SVG,
	label string,
	valueFunc func() string,
	testID string,
	onPress func(),
) core.Node {
	return navRowWithStyle(cx, app, icon, label, valueFunc, testID, nil, false, onPress)
}

// SidebarNavRow renders a clickable Telegram-style settings menu item that can
// highlight as a pill when selected in the master-detail sidebar.
func SidebarNavRow(
	cx *core.Scope,
	app *state.AppState,
	icon func() *core.SVG,
	label string,
	valueFunc func() string,
	testID string,
	selected func() bool,
	onPress func(),
) core.Node {
	return navRowWithStyle(cx, app, icon, label, valueFunc, testID, selected, true, onPress)
}

func navRowWithStyle(
	cx *core.Scope,
	app *state.AppState,
	icon func() *core.SVG,
	label string,
	valueFunc func() string,
	testID string,
	selected func() bool,
	pill bool,
	onPress func(),
) core.Node {
	isSelected := func() bool {
		return selected != nil && selected()
	}

	isCollapsed := func() bool {
		return pill && app.SidebarCollapsed.Get()
	}

	children := []core.Node{
		core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexShrink: core.Shrink(1)},
			Children: []core.Node{
				core.Icon{
					SVG:   icon(),
					Style: core.Style{FontSize: 18},
					StyleFunc: func() core.Style {
						if isSelected() {
							return core.Style{Color: app.Theme.OnBrand()}
						}
						return core.Style{Color: app.Theme.Muted()}
					},
				},
				core.Show{
					When: func() bool { return !isCollapsed() },
					Then: func(cx *core.Scope) core.Node {
						return core.Text{
							Content:  label,
							MaxLines: 1,
							Style:    core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
							StyleFunc: func() core.Style {
								if isSelected() {
									return core.Style{Color: app.Theme.OnBrand()}
								}
								return core.Style{Color: app.Theme.Text()}
							},
						}
					},
				},
			},
		},
	}

	trailing := make([]core.Node, 0, 2)
	if valueFunc != nil {
		trailing = append(trailing, core.Text{
			ContentFunc: valueFunc,
			MaxLines:    1,
			Style:       core.Style{FontSize: 12},
			StyleFunc: func() core.Style {
				if isSelected() {
					return core.Style{Color: app.Theme.OnBrand()}
				}
				return core.Style{Color: app.Theme.Accent()}
			},
		})
	}
	trailing = append(trailing, core.Icon{
		SVG:   lucide.ChevronRight(),
		Style: core.Style{FontSize: 16},
		StyleFunc: func() core.Style {
			if isSelected() {
				return core.Style{Color: app.Theme.OnBrand()}
			}
			return core.Style{Color: app.Theme.Muted()}
		},
	})

	children = append(children, core.Show{
		When: func() bool { return !isCollapsed() },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
				Children: trailing,
			}
		},
	})

	sizes := viewcomp.SizeConfigFor(cx.Env())
	hovered := core.NewSignal(cx, false)
	return core.View{
		Role:   core.RoleButton,
		TestID: testID,
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: func() core.Style {
			if pill {
				return core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					MinHeight:      core.Pt(sizes.FloatingButtonSize),
					Padding:        core.Symmetric(6, 14),
					Margin:         core.Symmetric(1, 8),
					CornerRadius:   999,
					Gap:            10,
				}
			}
			return core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				MinHeight:      core.Pt(sizes.FloatingButtonSize),
				Padding:        core.Symmetric(8, 16),
				Gap:            12,
			}
		}(),
		StyleFunc: func() core.Style {
			bg := core.Transparent
			if isSelected() {
				bg = app.Theme.Accent()
			} else if hovered.Get() {
				bg = app.Theme.Hover()
			}
			if isCollapsed() {
				return core.Style{
					AlignSelf:      core.AlignCenter,
					Width:          core.Pt(48),
					Height:         core.Pt(44),
					JustifyContent: core.JustifyCenter,
					Padding:        core.All(0),
					Margin:         core.Symmetric(1, 0),
					CornerRadius:   14,
					Gap:            0,
					Background:     bg,
				}
			}
			return core.Style{Background: bg}
		},
		Children: children,
	}
}

// ActionRow renders a clickable row with an icon and label (e.g., danger action).
func ActionRow(
	cx *core.Scope,
	app *state.AppState,
	icon func() *core.SVG,
	label string,
	tint func() core.Color,
	testID string,
	onPress func(),
) core.Node {
	sizes := viewcomp.SizeConfigFor(cx.Env())
	hovered := core.NewSignal(cx, false)
	return core.View{
		Role:   core.RoleButton,
		TestID: testID,
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			MinHeight:  core.Pt(sizes.FloatingButtonSize),
			Gap:        14,
			Padding:    core.Symmetric(8, 18),
		},
		StyleFunc: func() core.Style {
			if hovered.Get() {
				return core.Style{Background: app.Theme.Hover()}
			}
			return core.Style{}
		},
		Children: []core.Node{
			core.Icon{
				SVG:       icon(),
				Style:     core.Style{FontSize: 18},
				StyleFunc: func() core.Style { return core.Style{Color: tint()} },
			},
			core.Text{
				Content:   label,
				MaxLines:  1,
				Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: tint()} },
			},
		},
	}
}

// SwitchVariant returns ui.SwitchDefault on Android so switches follow the app's
// theme accent color and capsule geometry instead of Android's Material 3 default palette,
// and ui.SwitchSystem on Apple/Desktop platforms.
func SwitchVariant(app *state.AppState) ui.SwitchVariant {
	if app != nil && app.RootScope != nil && app.RootScope.Env().OS() == core.OSAndroid {
		return ui.SwitchDefault
	}
	return ui.SwitchSystem
}

// SwitchRow renders a settings toggle row with a leading icon, title, description,
// and trailing switch.
func SwitchRow(
	app *state.AppState,
	icon func() *core.SVG,
	title, desc, testID string,
	checked func() bool,
	onChange func(bool),
) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(12, 16),
			Gap:            12,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexShrink: core.Shrink(1)},
				Children: []core.Node{
					core.Icon{
						SVG:       icon(),
						Style:     core.Style{FontSize: 18},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					core.View{
						Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
						Children: []core.Node{
							core.Text{
								Content:   title,
								Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
							},
							core.Text{
								Content:   desc,
								Style:     core.Style{FontSize: 11},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
						},
					},
				},
			},
			ui.Switch{
				Checked:  checked,
				OnChange: onChange,
				Size:     ui.SizeSmall,
				Variant:  SwitchVariant(app),
				Label:    title,
				TestID:   testID,
			},
		},
	}
}
