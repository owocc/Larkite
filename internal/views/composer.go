package views

import (
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/larkite/larkite/assets"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	uirich "github.com/nsgo-dev/nsgo/ui/richeditor"
)

var attachSeq atomic.Uint64

// telegramComposer renders a Telegram-style bottom input bar with attachments,
// rich-text editor (nsgo richeditor), and a toggle for the right-side emoji panel.
func telegramComposer(
	cx *core.Scope,
	app *state.AppState,
	setEmojiInserter func(func(string)),
) core.Node {
	colors := ui.ColorsOf(cx)
	attachments := core.NewSignalFunc(cx, []state.PendingAttachment(nil), func(a, b []state.PendingAttachment) bool {
		return false
	})
	attachMenuOpen := core.NewSignal(cx, false)
	toolbarOpen := core.NewSignal(cx, false)
	focused := core.NewSignal(cx, false)
	dragging := core.NewSignal(cx, false)
	rev := core.NewSignal(cx, 0)

	var sendComposer func()
	var session *richeditor.Session
	submitExt := richeditor.Extension{
		Name:     "tgSubmit",
		Priority: 200,
		Keys: func(s *richeditor.Schema) map[string]richeditor.Command {
			newline := richeditor.ChainCommands(
				richeditor.NewlineInCode,
				richeditor.CreateParagraphNear,
				richeditor.LiftEmptyBlock,
				richeditor.SplitBlock,
			)
			return map[string]richeditor.Command{
				"Enter": func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
					if dispatch != nil && sendComposer != nil {
						sendComposer()
					}
					return true
				},
				"Shift-Enter": newline,
				"Mod-Enter":   newline,
			}
		},
	}
	// Low-priority fallback so StarterKit's UndoInputRule, DeleteSelection,
	// JoinBackward/JoinForward, and list/codeBlock backspace run first, and
	// single-character Backspace/Delete inside text works without selection.
	deleteFallbackExt := richeditor.Extension{
		Name:     "tgDeleteChar",
		Priority: 10,
		Keys: func(s *richeditor.Schema) map[string]richeditor.Command {
			delBack := func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
				if session == nil || !st.Selection.Empty() {
					return false
				}
				r := st.Selection.HeadPos()
				if r.ParentOffset == 0 || !r.Parent().InlineContent() {
					return false
				}
				if dispatch != nil {
					session.MoveChar(-1, true)
					session.Run(richeditor.DeleteSelection)
				}
				return true
			}
			delFwd := func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
				if session == nil || !st.Selection.Empty() {
					return false
				}
				r := st.Selection.HeadPos()
				if r.ParentOffset >= r.Parent().Content.Size || !r.Parent().InlineContent() {
					return false
				}
				if dispatch != nil {
					session.MoveChar(1, true)
					session.Run(richeditor.DeleteSelection)
				}
				return true
			}
			return map[string]richeditor.Command{
				"Backspace":       delBack,
				"Shift-Backspace": delBack,
				"Delete":          delFwd,
			}
		},
	}

	exts := append(
		richeditor.StarterKit(richeditor.StarterOptions{
			Link: richeditor.LinkOptions{Open: func(href string) { cx.OpenURL(href, nil) }},
		}),
		submitExt,
		deleteFallbackExt,
	)
	var err error
	session, err = richeditor.NewSession(richeditor.SessionConfig{Extensions: exts})
	if err != nil {
		return core.Text{Content: "编辑器初始化失败: " + err.Error(), Style: core.Style{Color: colors.Danger(), Padding: core.All(12)}}
	}

	stop := session.Subscribe(func(*richeditor.State, []*richeditor.Transaction) {
		rev.Update(func(n int) int { return n + 1 })
	})
	cx.Cleanup(stop)
	ref := &richeditor.Ref{}
	if setEmojiInserter != nil {
		setEmojiInserter(func(glyph string) {
			session.TypeText(glyph, nil)
			ref.Focus()
		})
	}

	hasContent := func() bool {
		rev.Get()
		return strings.TrimSpace(session.Text()) != "" || len(attachments.Get()) > 0
	}

	clearEditor := func() {
		if emptyDoc, err := richeditor.ParseMarkdown(session.State().Schema, ""); err == nil && emptyDoc != nil {
			session.SetContent(emptyDoc)
		}
		attachments.Set(nil)
	}

	sendComposer = func() {
		if app.IsSendingMessage.Get() {
			return
		}
		plain := session.Text()
		atts := attachments.Get()
		if strings.TrimSpace(plain) == "" && len(atts) == 0 {
			return
		}
		doc := session.State().Doc
		rich := docHasRichFormatting(doc)
		var postRows [][]map[string]any
		if rich || len(atts) > 0 {
			postRows = docToFeishuPostRows(doc)
		}
		app.SendComposerMessage(plain, postRows, rich, atts, func(err error) {
			if err == nil {
				clearEditor()
				ref.Focus()
			}
		})
	}

	addFiles := func(files []core.File) {
		if len(files) == 0 {
			return
		}
		var added []state.PendingAttachment
		for _, f := range files {
			rc, err := f.Open()
			if err != nil {
				app.Notify("读取文件失败", f.Name+": "+err.Error(), ui.ToastError)
				continue
			}
			data, readErr := io.ReadAll(rc)
			_ = rc.Close()
			if readErr != nil {
				app.Notify("读取文件失败", f.Name+": "+readErr.Error(), ui.ToastError)
				continue
			}
			isImg := isImageFile(f.Name, f.MIME)
			if isImg && len(data) > 5*1024*1024 {
				app.Notify("图片过大", f.Name+" 超过 5MB 限制", ui.ToastWarning)
				continue
			}
			if !isImg && len(data) > 100*1024*1024 {
				app.Notify("文件过大", f.Name+" 超过 100MB 限制", ui.ToastWarning)
				continue
			}
			id := fmt.Sprintf("att-%d", attachSeq.Add(1))
			added = append(added, state.PendingAttachment{
				ID:      id,
				Name:    f.Name,
				MIME:    f.MIME,
				Size:    int64(len(data)),
				Data:    data,
				IsImage: isImg,
			})
		}
		if len(added) > 0 {
			attachments.Update(func(prev []state.PendingAttachment) []state.PendingAttachment {
				return append(append([]state.PendingAttachment(nil), prev...), added...)
			})
		}
	}

	pickImages := func() {
		attachMenuOpen.Set(false)
		cx.PickImages(core.PickOptions{Multiple: true}, func(picked []core.PickedFile) {
			if len(picked) == 0 {
				return
			}
			var added []state.PendingAttachment
			for _, p := range picked {
				if len(p.Data) == 0 {
					continue
				}
				name := p.Name
				if name == "" {
					name = "image.png"
				}
				added = append(added, state.PendingAttachment{
					ID:      fmt.Sprintf("att-%d", attachSeq.Add(1)),
					Name:    name,
					MIME:    p.MIME,
					Size:    int64(len(p.Data)),
					Data:    p.Data,
					IsImage: true,
				})
			}
			if len(added) > 0 {
				attachments.Update(func(prev []state.PendingAttachment) []state.PendingAttachment {
					return append(append([]state.PendingAttachment(nil), prev...), added...)
				})
			}
		})
	}

	pickFiles := func() {
		attachMenuOpen.Set(false)
		cx.PickFiles(core.PickFilesOptions{Multiple: true, Title: "选择要发送的文件或图片"}, func(files []core.File, err error) {
			if err != nil {
				app.Notify("选择文件失败", err.Error(), ui.ToastError)
				return
			}
			addFiles(files)
		})
	}

	handleFileURIs := func(uris []string) {
		var files []core.File
		for _, u := range uris {
			if f, err := core.FileFromURL(u); err == nil {
				files = append(files, f)
			}
		}
		addFiles(files)
	}

	activeMark := func(name string, attrs richeditor.Attrs) func() bool {
		return func() bool {
			rev.Get()
			return session.IsActive(name, attrs)
		}
	}
	fmtBtn := func(icon func() *core.SVG, label, name, command string, args richeditor.Attrs) core.Node {
		return ui.IconButton{
			Icon:     icon,
			Label:    label,
			Selected: activeMark(name, args),
			Size:     26,
			Disabled: func() bool { rev.Get(); return !session.CanNamed(command, args) },
			OnPress: func() {
				session.RunNamed(command, args)
				ref.Focus()
			},
		}
	}
	inlineMarks := func() []core.Node {
		return []core.Node{
			fmtBtn(lucide.Bold, "加粗", "bold", "toggleBold", nil),
			fmtBtn(lucide.Italic, "斜体", "italic", "toggleItalic", nil),
			fmtBtn(lucide.Strikethrough, "删除线", "strike", "toggleStrike", nil),
			fmtBtn(lucide.Code, "行内代码", "code", "toggleCode", nil),
			fmtBtn(lucide.Highlighter, "高亮", "highlight", "toggleHighlight", nil),
		}
	}

	editorView := uirich.View{
		Editor:      session,
		Ref:         ref,
		TestID:      "message-composer-input",
		Label:       "消息输入框",
		Placeholder: "Write a message...",
		OnFocus:     func() { focused.Set(true) },
		OnBlur:      func() { focused.Set(false) },
		OnPasteFiles: func(paths []string) {
			handleFileURIs(paths)
		},
		BubbleMenuPlacement: core.PlaceTop,
		BubbleMenuOffset:    6,
		BubbleMenu: func() core.Node {
			rev.Get()
			sel := session.State().Selection
			if _, ok := sel.(*richeditor.TextSelection); !ok || sel.Empty() {
				return nil
			}
			return ui.Toolbar{Label: "文本格式", Children: inlineMarks()}
		},
		StylesFunc: func() richeditor.Styles {
			return richeditor.Styles{
				Content: core.Style{
					FontSize:   13.5,
					LineHeight: 20,
					Padding:    core.Symmetric(6, 4),
					Gap:        4,
				},
				Placeholder: core.Style{Color: colors.Faint()},
			}
		},
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: 1,
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(32),
			MaxHeight:  core.Pt(160),
		},
	}

	composerPillStyle := func(cornerRadius core.Points) core.Style {
		style := core.Style{
			CornerRadius:    cornerRadius,
			Overflow:        core.Hidden,
			BackdropFilters: []core.Filter{core.Blur(16)},
			Shadows: []core.BoxShadow{
				{Offset: core.Point{Y: 2}, Blur: 12, Color: app.Theme.ShadowSubtle()},
				{Offset: core.Point{Y: 6}, Blur: 20, Color: app.Theme.ShadowMedium()},
			},
		}
		if runtime.GOOS == "darwin" {
			style.GlassEffect = core.GlassRegular
			if dragging.Get() {
				style.Background = ui.Alpha(colors.Accent(), 0.12)
				style.Borders = core.All(1)
				style.BorderColor = colors.Accent()
			}
		} else {
			bg := app.Theme.GlassSurface()
			if dragging.Get() {
				bg = ui.Mix(bg, colors.Accent(), 0.08)
				style.Borders = core.All(1)
				style.BorderColor = colors.Accent()
			}
			style.Background = bg
		}
		return style
	}

	sendSlotVisible := core.NewSignal(cx, false)
	stopSyncSendSlot := cx.Effect(func() {
		sendSlotVisible.Set(app.IsSendingMessage.Get() || hasContent())
	})
	cx.Cleanup(stopSyncSendSlot)

	iconsSlideX := core.NewAnimatedValue(cx, 0)
	prevSendVisible := sendSlotVisible.Get()
	firstSlide := true
	var slideRun *core.AnimationRun
	stopSlideEffect := cx.Effect(func() {
		visible := sendSlotVisible.Get()
		if firstSlide {
			firstSlide = false
			prevSendVisible = visible
			return
		}
		if visible == prevSendVisible {
			return
		}
		prevSendVisible = visible
		if slideRun != nil {
			slideRun.Stop()
			slideRun = nil
		}
		if !app.InterfaceAnimationsEnabled() {
			iconsSlideX.Set(0)
			return
		}
		startX := 48.0
		if !visible {
			startX = -48.0
		}
		iconsSlideX.Set(startX)
		slideRun = cx.StartAnimation(
			core.Timing(iconsSlideX, 0, core.TimingConfig{
				Duration: 240 * time.Millisecond,
				Easing:   core.BezierEasing(core.Curve{X1: 0.22, Y1: 1, X2: 0.36, Y2: 1}),
			}),
			nil,
		)
	})
	cx.Cleanup(func() {
		stopSlideEffect()
		if slideRun != nil {
			slideRun.Stop()
		}
	})

	// composerIconBtn renders a transparent icon button (24pt icon) whose icon
	// highlights to the theme accent color on hover/selected without showing a
	// hover background.
	composerIconBtn := func(
		icon func() *core.SVG,
		label string,
		testID string,
		size core.Points,
		selected func() bool,
		onPress func(),
	) core.Node {
		groupName := "composer-icon-" + testID
		btn := base.Button{
			Label:    label,
			TestID:   testID,
			Selected: selected,
			Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
			Style: core.Style{
				Group:          groupName,
				Width:          core.Pt(size),
				Height:         core.Pt(size),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				CornerRadius:   999,
				Cursor:         core.CursorPointer,
			},
			StyleFunc: func() core.Style {
				return core.Style{
					FocusVisible: ui.FocusRing(cx, -2),
				}
			},
			OnPress: func(core.PressEvent) {
				if onPress != nil {
					onPress()
				}
			},
			Children: []core.Node{
				core.View{
					StyleFunc: func() core.Style {
						col := colors.Text()
						if selected != nil && selected() {
							col = colors.Accent()
						}
						return core.Style{
							Color: col,
							GroupStyle: &core.GroupStyle{
								Name:  groupName,
								Hover: &core.Style{Color: colors.Accent()},
							},
						}
					},
					Children: []core.Node{
						ui.IconOf(icon, 20, ui.Inherited),
					},
				},
			},
		}
		return ui.Tooltip{Text: label, Trigger: btn}
	}

	attachPill := core.View{
		StyleFunc: func() core.Style {
			s := composerPillStyle(999)
			s.Width = core.Pt(40)
			s.Height = core.Pt(40)
			s.FlexShrink = 0
			s.AlignItems = core.AlignCenter
			s.JustifyContent = core.JustifyCenter
			return s
		},
		Children: []core.Node{
			ui.Popover{
				Open:         attachMenuOpen.Get,
				OnOpenChange: func(open bool, _ base.Reason) { attachMenuOpen.Set(open) },
				Placement:    core.PlaceTop,
				Align:        core.AlignStart,
				Label:        "添加附件",
				TestID:       "btn-attach-menu",
				Trigger: ui.Button{
					Variant:  ui.ButtonGhost,
					Icon:     assets.Paperclip,
					IconSize: 20,
					Style:    core.Style{Width: core.Pt(40), Height: core.Pt(40), Padding: core.All(0), CornerRadius: 999},
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Gap: 2, Width: core.Pt(168)},
						Children: []core.Node{
							ui.Button{
								Text:    "发送图片",
								Icon:    lucide.Image,
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								Style:   core.Style{Width: core.Pct(100), JustifyContent: core.JustifyStart},
								OnPress: pickImages,
							},
							ui.Button{
								Text:    "发送文件",
								Icon:    lucide.FileText,
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								Style:   core.Style{Width: core.Pct(100), JustifyContent: core.JustifyStart},
								OnPress: pickFiles,
							},
							ui.Button{
								Text:    "切换富文本工具栏",
								Icon:    lucide.ALargeSmall,
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								Style:   core.Style{Width: core.Pct(100), JustifyContent: core.JustifyStart},
								OnPress: func() {
									attachMenuOpen.Set(false)
									toolbarOpen.Set(!toolbarOpen.Get())
									ref.Focus()
								},
							},
						},
					},
				},
			},
		},
	}

	inputPill := core.View{
		TestID: "chat-composer",
		StyleFunc: func() core.Style {
			cornerRadius := core.Points(999)
			if app.ReplyingTo.Get() != nil || len(attachments.Get()) > 0 || toolbarOpen.Get() {
				cornerRadius = 22
			}
			s := composerPillStyle(cornerRadius)
			s.FlexGrow = 1
			s.FlexShrink = 1
			s.MinWidth = core.Pt(0)
			return s
		},
		Children: []core.Node{
			// Reply indicator bar (TG-style)
			core.Show{
				When: func() bool { return app.ReplyingTo.Get() != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceBetween,
							Padding:        core.Symmetric(6, 12),
							Background:     colors.Inset(),
							Borders:        core.Edges{Bottom: 1},
							BorderColor:    colors.Line(),
							Gap:            8,
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:   core.Row,
									AlignItems:  core.AlignCenter,
									Gap:         8,
									FlexGrow:    1,
									FlexShrink:  1,
									MinWidth:    core.Pt(0),
									Borders:     core.Edges{Left: 2},
									BorderColor: colors.Accent(),
									Padding:     core.Edges{Left: 8},
								},
								Children: []core.Node{
									core.Icon{SVG: lucide.Reply(), Style: core.Style{FontSize: 14, Color: colors.Accent(), FlexShrink: 0}},
									core.Text{
										ContentFunc: func() string {
											if r := app.ReplyingTo.Get(); r != nil {
												return "回复: " + r.ParseContent()
											}
											return ""
										},
										MaxLines:      1,
										EllipsizeMode: core.EllipsizeTail,
										Style:         core.Style{FontSize: 12, Color: colors.Muted(), FlexShrink: 1},
									},
								},
							},
							ui.IconButton{
								Icon:    lucide.X,
								Label:   "取消回复",
								Variant: ui.IconButtonGhost,
								Size:    24,
								OnPress: func() { app.ReplyingTo.Set(nil) },
							},
						},
					}
				},
			},

			// Pending attachments preview strip
			core.Show{
				When: func() bool { return len(attachments.Get()) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Direction:   core.Row,
							Wrap:        core.Wrap,
							Gap:         8,
							Padding:     core.Symmetric(8, 12),
							Borders:     core.Edges{Bottom: 1},
							BorderColor: colors.Line(),
							Background:  colors.Inset(),
						},
						Children: []core.Node{
							core.Each(attachments.Get, func(a state.PendingAttachment) string { return a.ID },
								func(cx *core.Scope, item func() state.PendingAttachment, _ func() int) core.Node {
									att := item()
									remove := func() {
										id := att.ID
										attachments.Update(func(prev []state.PendingAttachment) []state.PendingAttachment {
											out := make([]state.PendingAttachment, 0, len(prev))
											for _, p := range prev {
												if p.ID != id {
													out = append(out, p)
												}
											}
											return out
										})
									}
									return attachmentChip(cx, att, remove)
								},
							),
						},
					}
				},
			},

			// Collapsible rich-text formatting toolbar
			core.Show{
				When: toolbarOpen.Get,
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Padding:     core.Symmetric(4, 10),
							Borders:     core.Edges{Bottom: 1},
							BorderColor: colors.Line(),
							Background:  colors.Inset(),
						},
						Children: []core.Node{
							ui.Toolbar{
								Label: "富文本格式工具栏",
								Children: append(inlineMarks(),
									fmtBtn(lucide.List, "无序列表", "bulletList", "toggleBulletList", nil),
									fmtBtn(lucide.ListOrdered, "有序列表", "orderedList", "toggleOrderedList", nil),
									fmtBtn(lucide.TextQuote, "引用", "blockquote", "toggleBlockquote", nil),
									fmtBtn(lucide.SquareCode, "代码块", "codeBlock", "toggleCodeBlock", nil),
									fmtBtn(lucide.Undo2, "撤销", "", "undo", nil),
									fmtBtn(lucide.Redo2, "重做", "", "redo", nil),
								),
							},
						},
					}
				},
			},

			// Main input row: [Rich Input] [Right Actions Group: Format + Emoji + Send]
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignEnd,
					Padding:    core.Edges{Top: 4, Bottom: 4, Left: 12, Right: 6},
					Gap:        6,
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							FlexGrow:   1,
							FlexShrink: 1,
							MinWidth:   core.Pt(0),
						},
						Children: []core.Node{editorView},
					},
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							FlexShrink: 0,
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Gap:        6,
									FlexShrink: 0,
									Animated:   &core.AnimatedStyle{TranslateX: iconsSlideX},
								},
								Children: []core.Node{
									composerIconBtn(
										lucide.ALargeSmall,
										"富文本格式",
										"btn-toggle-format",
										32,
										toolbarOpen.Get,
										func() {
											toolbarOpen.Set(!toolbarOpen.Get())
											ref.Focus()
										},
									),
									composerIconBtn(
										assets.EmojiCircleOutline,
										"打开表情面板",
										"btn-emoji-picker",
										32,
										func() bool { return app.ShowInspector.Get() && app.RightPanelMode.Get() == "emoji" },
										func() {
											if app.ShowInspector.Get() && app.RightPanelMode.Get() == "emoji" {
												app.ShowInspector.Set(false)
												return
											}
											app.RightPanelMode.Set("emoji")
											app.ShowInspector.Set(true)
										},
									),
								},
							},
							core.View{
								Style: core.Style{
									Height:         core.Pt(32),
									FlexShrink:     0,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
									Overflow:       core.Hidden,
								},
								StyleFunc: func() core.Style {
									visible := sendSlotVisible.Get()
									w := core.Points(0)
									ml := core.Points(0)
									if visible {
										w = 42
										ml = 6
									}
									return core.Style{
										Width:  core.Pt(w),
										Margin: core.Edges{Left: ml},
									}
								},
								Children: []core.Node{
									core.Show{
										When: app.IsSendingMessage.Get,
										Then: func(cx *core.Scope) core.Node {
											return core.View{
												Style: core.Style{Width: core.Pt(42), Height: core.Pt(32), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
												Children: []core.Node{
													ui.Spinner{Label: "正在发送"},
												},
											}
										},
									},
									core.Show{
										When: func() bool { return !app.IsSendingMessage.Get() && hasContent() },
										Then: func(cx *core.Scope) core.Node {
											btnStyle := core.Style{
												Width:          core.Pt(42),
												Height:         core.Pt(32),
												CornerRadius:   16,
												Overflow:       core.Hidden,
												AlignItems:     core.AlignCenter,
												JustifyContent: core.JustifyCenter,
												Cursor:         core.CursorPointer,
											}
											iconStyle := core.Style{
												AlignItems:     core.AlignCenter,
												JustifyContent: core.JustifyCenter,
											}

											if app.InterfaceAnimationsEnabled() {
												progress := core.NewAnimatedValue(cx, 0)
												run := cx.StartAnimation(
													core.Timing(progress, 1, core.TimingConfig{
														Duration: 360 * time.Millisecond,
														Easing:   core.BezierEasing(core.Curve{X1: 0.22, Y1: 1, X2: 0.36, Y2: 1}),
													}),
													nil,
												)
												cx.Cleanup(func() {
													if run != nil {
														run.Stop()
													}
												})
												btnStyle.Animated = &core.AnimatedStyle{
													Opacity: core.Interpolate(progress, core.Interpolation{
														Input:       []float64{0, 0.45, 1},
														Output:      []float64{0, 1, 1},
														Extrapolate: core.ExtrapolateClamp,
													}),
													Scale: core.Interpolate(progress, core.Interpolation{
														Input:       []float64{0, 0.45, 1},
														Output:      []float64{0.72, 1, 1},
														Extrapolate: core.ExtrapolateClamp,
													}),
												}
												iconStyle.Animated = &core.AnimatedStyle{
													Opacity: core.Interpolate(progress, core.Interpolation{
														Input:       []float64{0, 0.3, 0.65, 1},
														Output:      []float64{0, 0, 1, 1},
														Extrapolate: core.ExtrapolateClamp,
													}),
													TranslateX: core.Interpolate(progress, core.Interpolation{
														Input:       []float64{0, 0.3, 1},
														Output:      []float64{-20, -20, 0},
														Extrapolate: core.ExtrapolateClamp,
													}),
													TranslateY: core.Interpolate(progress, core.Interpolation{
														Input:       []float64{0, 0.3, 1},
														Output:      []float64{20, 20, 0},
														Extrapolate: core.ExtrapolateClamp,
													}),
													Scale: core.Interpolate(progress, core.Interpolation{
														Input:       []float64{0, 0.3, 1},
														Output:      []float64{0.6, 0.6, 1},
														Extrapolate: core.ExtrapolateClamp,
													}),
												}
											}

											btn := base.Button{
												Label:   "发送",
												TestID:  "btn-send-message",
												Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
												Style:   btnStyle,
												StyleFunc: func() core.Style {
													p := cx.Palette()
													return core.Style{
														Background:   p.Accent,
														Hover:        &core.Style{Background: p.AccentHover},
														Active:       &core.Style{Background: p.AccentPressed},
														FocusVisible: ui.FocusRing(cx, 2),
													}
												},
												OnPress: func(core.PressEvent) {
													sendComposer()
												},
												Children: []core.Node{
													core.View{
														Style: iconStyle,
														Children: []core.Node{
															ui.IconOf(assets.SendFilled, 20, colors.OnAccent),
														},
													},
												},
											}
											return ui.Tooltip{Text: "发送", Trigger: btn}
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	return core.View{
		OnFileDragEnter: func() { dragging.Set(true) },
		OnFileDragLeave: func() { dragging.Set(false) },
		OnFileDrop: func(uris []string) {
			dragging.Set(false)
			handleFileURIs(uris)
		},
		Style: core.Style{
			Position:   core.Absolute,
			Bottom:     core.Pt(12),
			Left:       core.Pt(14),
			Right:      core.Pt(14),
			ZIndex:     3,
			Direction:  core.Row,
			AlignItems: core.AlignEnd,
			Gap:        8,
		},
		Children: []core.Node{
			attachPill,
			inputPill,
		},
	}
}

func attachmentChip(cx *core.Scope, att state.PendingAttachment, onRemove func()) core.Node {
	colors := theme.Of(cx)
	var leading core.Node
	if att.IsImage && len(att.Data) > 0 {
		leading = core.Image{
			Source:     core.ImageSource{Data: att.Data},
			ResizeMode: core.Cover,
			Style:      core.Style{Width: core.Pt(36), Height: core.Pt(36), CornerRadius: 6, FlexShrink: 0},
		}
	} else {
		leading = core.View{
			Style: core.Style{
				Width:          core.Pt(36),
				Height:         core.Pt(36),
				CornerRadius:   6,
				Background:     colors.AccentTint(),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				FlexShrink:     0,
			},
			Children: []core.Node{
				core.Icon{SVG: lucide.FileText(), Style: core.Style{FontSize: 18, Color: colors.Accent()}},
			},
		}
	}

	return core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          8,
			Padding:      core.Edges{Top: 4, Bottom: 4, Left: 4, Right: 6},
			CornerRadius: 8,
			Background:   colors.Surface(),
			BorderWidth:  1,
			BorderColor:  colors.Border(),
			MaxWidth:     core.Pt(220),
		},
		Children: []core.Node{
			leading,
			core.View{
				Style: core.Style{FlexShrink: 1, MinWidth: core.Pt(0), Gap: 1},
				Children: []core.Node{
					core.Text{
						Content:       att.Name,
						MaxLines:      1,
						EllipsizeMode: core.EllipsizeTail,
						Style:         core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: colors.Text()},
					},
					core.Text{
						Content: formatByteSize(att.Size),
						Style:   core.Style{FontSize: 10, Color: colors.Muted()},
					},
				},
			},
			ui.IconButton{
				Icon:    lucide.X,
				Label:   "移除附件",
				Variant: ui.IconButtonGhost,
				Size:    22,
				OnPress: onRemove,
			},
		},
	}
}

func isImageFile(name, mimeType string) bool {
	if strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		return true
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext != "" {
		if detected := mime.TypeByExtension(ext); strings.HasPrefix(detected, "image/") {
			return true
		}
	}
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".heic", ".svg":
		return true
	}
	return false
}

func formatByteSize(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func docHasRichFormatting(doc *richeditor.Node) bool {
	if doc == nil {
		return false
	}
	for i := 0; i < doc.ChildCount(); i++ {
		block := doc.Child(i)
		if block.Type != nil && block.Type.Name != "paragraph" {
			return true
		}
		for j := 0; j < block.ChildCount(); j++ {
			inline := block.Child(j)
			if len(inline.Marks) > 0 {
				return true
			}
			if inline.Type != nil && inline.Type.Name != "text" {
				return true
			}
		}
	}
	return false
}

// docToFeishuPostRows converts a richeditor document AST into Feishu IM "post"
// content rows (each row is a slice of Feishu post elements: text, a, at,
// code_block, hr).
func docToFeishuPostRows(doc *richeditor.Node) [][]map[string]any {
	if doc == nil {
		return nil
	}
	var rows [][]map[string]any
	appendBlockChildren := func(parent *richeditor.Node, prefix string) {
		for i := 0; i < parent.ChildCount(); i++ {
			child := parent.Child(i)
			switch child.Type.Name {
			case "paragraph", "heading":
				var prefixElems []map[string]any
				if prefix != "" && i == 0 {
					prefixElems = append(prefixElems, map[string]any{"tag": "text", "text": prefix})
				}
				rows = append(rows, inlineNodesToFeishuRows(child, prefixElems)...)
			case "codeBlock":
				lang := child.AttrStr("language")
				elem := map[string]any{"tag": "code_block", "text": child.TextContent()}
				if lang != "" {
					elem["language"] = lang
				}
				rows = append(rows, []map[string]any{elem})
			case "horizontalRule":
				rows = append(rows, []map[string]any{{"tag": "hr"}})
			default:
				txt := strings.TrimSpace(child.TextContent())
				if txt != "" {
					if prefix != "" && i == 0 {
						txt = prefix + txt
					}
					rows = append(rows, []map[string]any{{"tag": "text", "text": txt}})
				}
			}
		}
	}

	for i := 0; i < doc.ChildCount(); i++ {
		block := doc.Child(i)
		switch block.Type.Name {
		case "paragraph":
			rows = append(rows, inlineNodesToFeishuRows(block, nil)...)
		case "heading":
			rows = append(rows, inlineNodesToFeishuRows(block, []map[string]any{
				{"tag": "text", "text": "", "style": []string{"bold"}},
			}, true)...)
		case "codeBlock":
			lang := block.AttrStr("language")
			elem := map[string]any{"tag": "code_block", "text": block.TextContent()}
			if lang != "" {
				elem["language"] = lang
			}
			rows = append(rows, []map[string]any{elem})
		case "horizontalRule":
			rows = append(rows, []map[string]any{{"tag": "hr"}})
		case "blockquote":
			appendBlockChildren(block, "> ")
		case "bulletList":
			for j := 0; j < block.ChildCount(); j++ {
				appendBlockChildren(block.Child(j), "• ")
			}
		case "orderedList":
			start := int(block.AttrNum("start"))
			if start <= 0 {
				start = 1
			}
			for j := 0; j < block.ChildCount(); j++ {
				appendBlockChildren(block.Child(j), fmt.Sprintf("%d. ", start+j))
			}
		case "taskList":
			for j := 0; j < block.ChildCount(); j++ {
				item := block.Child(j)
				mark := "[ ] "
				if checked, ok := item.Attrs["checked"].(bool); ok && checked {
					mark = "[x] "
				}
				appendBlockChildren(item, mark)
			}
		default:
			if txt := strings.TrimSpace(block.TextContent()); txt != "" {
				rows = append(rows, []map[string]any{{"tag": "text", "text": txt}})
			}
		}
	}
	return rows
}

func inlineNodesToFeishuRows(block *richeditor.Node, prefix []map[string]any, forceBold ...bool) [][]map[string]any {
	boldAll := len(forceBold) > 0 && forceBold[0]
	var rows [][]map[string]any
	var current []map[string]any
	for _, p := range prefix {
		if t, _ := p["text"].(string); t != "" {
			current = append(current, p)
		}
	}

	flush := func() {
		if len(current) > 0 {
			rows = append(rows, current)
			current = nil
		}
	}

	for i := 0; i < block.ChildCount(); i++ {
		child := block.Child(i)
		switch child.Type.Name {
		case "hardBreak":
			flush()
		case "mention":
			id := child.AttrStr("id")
			label := child.AttrStr("label")
			if id == "" {
				id = "all"
			}
			elem := map[string]any{"tag": "at", "user_id": id}
			if label != "" {
				elem["user_name"] = label
			}
			current = append(current, elem)
		case "text":
			txt := child.Text
			if txt == "" {
				continue
			}
			var styles []string
			var href string
			hasCode := false
			for _, m := range child.Marks {
				switch m.Type.Name {
				case "bold":
					styles = append(styles, "bold")
				case "italic":
					styles = append(styles, "italic")
				case "underline":
					styles = append(styles, "underline")
				case "strike":
					styles = append(styles, "lineThrough")
				case "code":
					hasCode = true
				case "link":
					if h, ok := m.Attrs["href"].(string); ok {
						href = h
					}
				}
			}
			if boldAll && !hasStyle(styles, "bold") {
				styles = append(styles, "bold")
			}
			if hasCode && !strings.HasPrefix(txt, "`") {
				txt = "`" + txt + "`"
			}
			var elem map[string]any
			if href != "" {
				elem = map[string]any{"tag": "a", "text": txt, "href": href}
			} else {
				elem = map[string]any{"tag": "text", "text": txt}
			}
			if len(styles) > 0 {
				elem["style"] = styles
			}
			current = append(current, elem)
		}
	}
	flush()
	if len(rows) == 0 {
		rows = append(rows, []map[string]any{{"tag": "text", "text": ""}})
	}
	return rows
}

func hasStyle(styles []string, target string) bool {
	for _, s := range styles {
		if s == target {
			return true
		}
	}
	return false
}
