package components

import (
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// MessageRowProps configures the shared message row renderer used by both
// the chat conversation view and the appearance settings live preview.
type MessageRowProps struct {
	Theme theme.Colors

	// Reactive layout and grouping flags.
	BubbleMode       func() bool
	NoBubble         bool
	OverlayTime      bool
	ShowAvatar       func() bool
	IsSelf           bool
	IsGroupChat      func() bool
	ClusterPos       func() BubbleClusterPosition
	HasTopGroupSpace func() bool

	// Message metadata.
	SenderName     string
	SenderNameFunc func() string
	TimeText       string
	ReplySender    string
	ReplyText      string

	// Sizing and test identifiers.
	RowTestID     string
	ContentTestID string
	ShapeTestID   string
	SenderTestID  string
	AvatarSize    core.Points
	BubbleMaxPct  float32
	BubblePadV    core.Points
	BubblePadH    core.Points
	BubblePadding *core.Edges
	RowGap        core.Points

	// Slots.
	RenderAvatar func(cx *core.Scope) core.Node
	RenderBody   func(cx *core.Scope, textCol func() core.Color, onAccent func() bool) core.Node
	WrapContent  func(cx *core.Scope, content core.Node) core.Node
}

// ReplyQuoteBox renders a quoted reply block with a left accent bar and tinted background.
func ReplyQuoteBox(t theme.Colors, sender, text string) core.Node {
	return core.View{
		Style: core.Style{
			AlignSelf:    core.AlignStart,
			Padding:      core.Symmetric(4, 8),
			CornerRadius: 6,
			Borders:      core.Edges{Left: 3},
			Gap:          1,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:   t.AccentTint(),
				BorderColors: core.EdgeColors{Left: t.Accent()},
			}
		},
		Children: []core.Node{
			core.Text{
				Content:   sender,
				Style:     core.Style{FontSize: 11, FontWeight: core.FontWeightSemibold},
				StyleFunc: func() core.Style { return core.Style{Color: t.Accent()} },
			},
			core.Text{
				Content:   text,
				MaxLines:  1,
				Style:     core.Style{FontSize: 11},
				StyleFunc: func() core.Style { return core.Style{Color: t.Text()} },
			},
		},
	}
}

// MessageRow renders a message either as a Telegram-style speech bubble (when BubbleMode is true)
// or as a flat Discord-style row without a bubble box (when BubbleMode is false).
func MessageRow(cx *core.Scope, p MessageRowProps) core.Node {
	avatarSize := p.AvatarSize
	if avatarSize <= 0 {
		avatarSize = 32
	}
	bubbleMaxPct := p.BubbleMaxPct
	if bubbleMaxPct <= 0 {
		bubbleMaxPct = 80
	}
	padV := p.BubblePadV
	if padV <= 0 {
		padV = 8
	}
	padH := p.BubblePadH
	if padH <= 0 {
		padH = 12
	}
	rowGap := p.RowGap
	if rowGap <= 0 {
		rowGap = 8
	}
	bubbleMode := p.BubbleMode
	if bubbleMode == nil {
		bubbleMode = func() bool { return true }
	}
	showAvatar := p.ShowAvatar
	if showAvatar == nil {
		showAvatar = func() bool { return true }
	}
	clusterPos := p.ClusterPos
	if clusterPos == nil {
		clusterPos = func() BubbleClusterPosition { return BubbleSingle }
	}
	wrap := func(cx *core.Scope, node core.Node) core.Node {
		if p.WrapContent != nil {
			return p.WrapContent(cx, node)
		}
		return node
	}

	return core.Show{
		When: bubbleMode,
		Then: func(cx *core.Scope) core.Node {
			return renderBubbleMessageRow(cx, p, avatarSize, bubbleMaxPct, padV, padH, rowGap, showAvatar, clusterPos, wrap)
		},
		Else: func(cx *core.Scope) core.Node {
			return renderFlatMessageRow(cx, p, avatarSize, rowGap, showAvatar, clusterPos, wrap)
		},
	}
}

func renderBubbleMessageRow(
	cx *core.Scope,
	p MessageRowProps,
	avatarSize core.Points,
	bubbleMaxPct float32,
	padV, padH, rowGap core.Points,
	showAvatar func() bool,
	clusterPos func() BubbleClusterPosition,
	wrap func(*core.Scope, core.Node) core.Node,
) core.Node {
	hasTail := func() bool { return clusterPos().HasTail() }
	onAccent := func() bool { return p.IsSelf && !p.NoBubble }
	textCol := func() core.Color {
		if onAccent() {
			return p.Theme.OnAccent()
		}
		return p.Theme.Text()
	}
	timeCol := func() core.Color {
		if onAccent() {
			return ui.Alpha(p.Theme.OnAccent(), 0.72)
		}
		return p.Theme.Faint()
	}

	innerChildren := make([]core.Node, 0, 4)
	isGroupChat := p.IsGroupChat
	if isGroupChat == nil {
		isGroupChat = func() bool { return true }
	}
	showGroupSender := func() bool {
		return !p.IsSelf && isGroupChat() && clusterPos().IsFirstInGroup()
	}
	senderNameFunc := func() string {
		if p.SenderNameFunc != nil {
			return p.SenderNameFunc()
		}
		return p.SenderName
	}
	innerChildren = append(innerChildren, core.Show{
		When: showGroupSender,
		Then: func(cx *core.Scope) core.Node {
			return core.Text{
				TestID:      p.SenderTestID,
				ContentFunc: senderNameFunc,
				Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
				StyleFunc: func() core.Style {
					return core.Style{Color: p.Theme.Accent()}
				},
			}
		},
	})
	if p.ReplySender != "" {
		innerChildren = append(innerChildren, ReplyQuoteBox(p.Theme, p.ReplySender, p.ReplyText))
	}
	if p.RenderBody != nil {
		body := p.RenderBody(cx, textCol, onAccent)
		if p.OverlayTime {
			innerChildren = append(innerChildren, core.View{
				Style: core.Style{
					Position:     core.Relative,
					CornerRadius: 13,
					Overflow:     core.Hidden,
					MaxWidth:     core.Pct(100),
					MinWidth:     core.Pt(0),
				},
				Children: []core.Node{
					body,
					core.View{
						Style: core.Style{
							Position:      core.Absolute,
							Right:         core.Pt(6),
							Bottom:        core.Pt(6),
							Padding:       core.Symmetric(2, 6),
							CornerRadius:  10,
							Background:    core.RGBA(0x000000, 0.45),
							PointerEvents: core.PointerEventsNone,
						},
						Children: []core.Node{
							core.Text{
								Content: p.TimeText,
								Style:   core.Style{FontSize: 10, FontWeight: core.FontWeightMedium, Color: core.RGB(0xffffff)},
							},
						},
					},
				},
			})
		} else {
			innerChildren = append(innerChildren, body)
		}
	}
	if !p.OverlayTime {
		innerChildren = append(innerChildren, core.View{
			Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd},
			Children: []core.Node{
				core.Text{
					Content:   p.TimeText,
					Style:     core.Style{FontSize: 10},
					StyleFunc: func() core.Style { return core.Style{Color: timeCol()} },
				},
			},
		})
	}

	bubblePadding := BubbleContentPadding(p.IsSelf, padV, padH)
	if p.BubblePadding != nil {
		bubblePadding = *p.BubblePadding
	}
	contentStyle := core.Style{
		Position: core.Relative,
		Gap:      4,
		MaxWidth: core.Pct(100),
		MinWidth: core.Pt(0),
		Padding:  bubblePadding,
		Overflow: core.Hidden,
	}
	if p.OverlayTime || p.BubblePadding != nil {
		contentStyle.CornerRadius = 13
	}

	var bubbleNode core.Node
	if p.NoBubble {
		bubbleNode = core.View{
			TestID:   p.ContentTestID,
			Style:    core.Style{Gap: 4, MaxWidth: core.Pct(100), MinWidth: core.Pt(0), Overflow: core.Hidden},
			Children: innerChildren,
		}
	} else {
		bubbleNode = core.View{
			TestID: p.ContentTestID,
			Style:  core.Style{Position: core.Relative, MaxWidth: core.Pct(100), MinWidth: core.Pt(0), Overflow: core.Hidden},
			Children: []core.Node{
				core.Canvas{
					TestID: p.ShapeTestID,
					LabelFunc: func() string {
						if hasTail() {
							return "tail"
						}
						return "no-tail"
					},
					Style: core.Style{
						Position:      core.Absolute,
						Top:           core.Pt(0),
						Right:         core.Pt(0),
						Bottom:        core.Pt(0),
						Left:          core.Pt(0),
						PointerEvents: core.PointerEventsNone,
					},
					Draw: func(d *core.Drawing, size core.Size) {
						pos := clusterPos()
						if p.IsSelf {
							DrawChatBubble(d, size, true, pos, p.Theme.AccentFill(), 0, false)
						} else {
							DrawChatBubble(d, size, false, pos, p.Theme.Surface(), 0, false)
						}
					},
				},
				core.View{
					Style:    contentStyle,
					Children: innerChildren,
				},
			},
		}
	}

	contentAlign := core.AlignStart
	rowJustify := core.JustifyStart
	if p.IsSelf {
		contentAlign = core.AlignEnd
		rowJustify = core.JustifyEnd
	}

	rowChildren := []core.Node{
		core.Show{
			When: func() bool { return !p.IsSelf && showAvatar() },
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{Width: core.Pt(avatarSize), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd},
					Children: []core.Node{
						core.Show{
							When: hasTail,
							Then: func(cx *core.Scope) core.Node {
								if p.RenderAvatar != nil {
									return p.RenderAvatar(cx)
								}
								return nil
							},
							Else: func(cx *core.Scope) core.Node {
								return core.View{Style: core.Style{Width: core.Pt(avatarSize), Height: core.Pt(avatarSize)}}
							},
						},
					},
				}
			},
		},
		core.View{
			Style: core.Style{MaxWidth: core.Pct(bubbleMaxPct), MinWidth: core.Pt(0), FlexShrink: core.Shrink(1), Gap: 3, AlignItems: contentAlign},
			Children: []core.Node{
				wrap(cx, bubbleNode),
			},
		},
	}

	return core.View{
		TestID: p.RowTestID,
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignEnd,
			Gap:        rowGap,
		},
		StyleFunc: func() core.Style {
			st := core.Style{JustifyContent: rowJustify}
			if p.HasTopGroupSpace != nil && p.HasTopGroupSpace() {
				st.Margin = core.Edges{Top: 8}
			}
			return st
		},
		Children: rowChildren,
	}
}

func renderFlatMessageRow(
	cx *core.Scope,
	p MessageRowProps,
	avatarSize core.Points,
	rowGap core.Points,
	showAvatar func() bool,
	clusterPos func() BubbleClusterPosition,
	wrap func(*core.Scope, core.Node) core.Node,
) core.Node {
	isFirst := func() bool { return clusterPos().IsFirstInGroup() }
	isGroupChat := p.IsGroupChat
	if isGroupChat == nil {
		isGroupChat = func() bool { return true }
	}
	showHeader := func() bool { return isGroupChat() && isFirst() }
	showInlineTime := func() bool { return !isGroupChat() && isFirst() }
	onAccent := func() bool { return false }
	textCol := p.Theme.Text

	var senderFontSize core.Points = 13
	var timeFontSize core.Points = 11
	if avatarSize <= 24 {
		senderFontSize = 12
		timeFontSize = 10
	}

	senderNameFunc := func() string {
		if p.SenderNameFunc != nil {
			return p.SenderNameFunc()
		}
		return p.SenderName
	}
	contentChildren := make([]core.Node, 0, 3)
	contentChildren = append(contentChildren, core.Show{
		When: showHeader,
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Gap:            8,
				},
				Children: []core.Node{
					core.Text{
						TestID:      p.SenderTestID,
						ContentFunc: senderNameFunc,
						Style:       core.Style{FontSize: senderFontSize, FontWeight: core.FontWeightSemibold},
						StyleFunc: func() core.Style {
							return core.Style{Color: p.Theme.Accent()}
						},
					},
					core.Text{
						Content:   p.TimeText,
						Style:     core.Style{FontSize: timeFontSize},
						StyleFunc: func() core.Style { return core.Style{Color: p.Theme.Faint()} },
					},
				},
			}
		},
	})
	if p.ReplySender != "" {
		contentChildren = append(contentChildren, ReplyQuoteBox(p.Theme, p.ReplySender, p.ReplyText))
	}
	if p.RenderBody != nil {
		bodyNode := p.RenderBody(cx, textCol, onAccent)
		contentChildren = append(contentChildren, core.Show{
			When: showInlineTime,
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{
						Direction:      core.Row,
						AlignItems:     core.AlignEnd,
						JustifyContent: core.JustifySpaceBetween,
						Gap:            8,
					},
					Children: []core.Node{
						core.View{
							Style:    core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
							Children: []core.Node{bodyNode},
						},
						core.Text{
							Content:   p.TimeText,
							Style:     core.Style{FontSize: timeFontSize, FlexShrink: core.NoShrink},
							StyleFunc: func() core.Style { return core.Style{Color: p.Theme.Faint()} },
						},
					},
				}
			},
			Else: func(cx *core.Scope) core.Node {
				return bodyNode
			},
		})
	}

	flatContent := core.View{
		TestID:   p.ContentTestID,
		Style:    core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 3},
		Children: contentChildren,
	}

	rowChildren := []core.Node{
		core.Show{
			When: showAvatar,
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{Width: core.Pt(avatarSize), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyStart},
					Children: []core.Node{
						core.Show{
							When: isFirst,
							Then: func(cx *core.Scope) core.Node {
								if p.RenderAvatar != nil {
									return p.RenderAvatar(cx)
								}
								return nil
							},
							Else: func(cx *core.Scope) core.Node {
								return core.View{Style: core.Style{Width: core.Pt(avatarSize), Height: core.Pt(1)}}
							},
						},
					},
				}
			},
		},
		core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Children: []core.Node{
				wrap(cx, flatContent),
			},
		},
	}

	return core.View{
		TestID: p.RowTestID,
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignStart,
			JustifyContent: core.JustifyStart,
			Gap:            rowGap,
		},
		StyleFunc: func() core.Style {
			if p.HasTopGroupSpace != nil && p.HasTopGroupSpace() {
				return core.Style{Margin: core.Edges{Top: 8}}
			}
			return core.Style{}
		},
		Children: rowChildren,
	}
}
