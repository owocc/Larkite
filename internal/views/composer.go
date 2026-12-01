package views

import (
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/larkite/larkite/assets"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/larkite/larkite/internal/views/components"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	uirich "github.com/nsgo-dev/nsgo/ui/richeditor"
)

var attachSeq atomic.Uint64

const (
	composerMinEditorHeight  core.Points = 32
	composerMaxEditorHeight  core.Points = 168
	composerExpandThreshold  core.Points = 92 // ~4 lines (4 * 20 + 12)
	composerVertPadding      core.Points = 12 // Top 6 + Bottom 6 from Content.Padding
	composerMaxChars                     = 4000
	composerCounterThreshold             = 400
)

type composerDraft struct {
	DocJSON     string
	Attachments []state.PendingAttachment
}

type composerDraftStore struct {
	items map[string]composerDraft
}

func newComposerDraftStore() *composerDraftStore {
	return &composerDraftStore{items: make(map[string]composerDraft)}
}

func (s *composerDraftStore) Save(chatID string, plainText string, docJSON string, atts []state.PendingAttachment) {
	if s == nil || chatID == "" {
		return
	}
	if strings.TrimSpace(plainText) == "" && len(atts) == 0 {
		delete(s.items, chatID)
		return
	}
	copied := make([]state.PendingAttachment, len(atts))
	copy(copied, atts)
	s.items[chatID] = composerDraft{
		DocJSON:     docJSON,
		Attachments: copied,
	}
}

func (s *composerDraftStore) Load(chatID string) (composerDraft, bool) {
	if s == nil || chatID == "" {
		return composerDraft{}, false
	}
	d, ok := s.items[chatID]
	if !ok {
		return composerDraft{}, false
	}
	copied := make([]state.PendingAttachment, len(d.Attachments))
	copy(copied, d.Attachments)
	d.Attachments = copied
	return d, true
}

func (s *composerDraftStore) Clear(chatID string) {
	if s == nil || chatID == "" {
		return
	}
	delete(s.items, chatID)
}

func clampEditorHeight(raw, minH, maxH core.Points) core.Points {
	if raw <= minH {
		return minH
	}
	if raw >= maxH {
		return maxH
	}
	return raw
}

func composerCharCount(text string) int {
	return utf8.RuneCountInString(text)
}

func shouldShowExpandButton(editorHeight core.Points) bool {
	return editorHeight >= composerExpandThreshold
}

func measureEditorHeight(ref *richeditor.Ref, session *richeditor.Session, minH, maxH core.Points) core.Points {
	if ref == nil || session == nil {
		return minH
	}
	doc := session.State().Doc
	if doc == nil {
		return minH
	}
	startPos := richeditor.SelectionAtStart(doc).Head()
	endPos := richeditor.SelectionAtEnd(doc).Head()
	startB := ref.PageBounds(startPos)
	endB := ref.PageBounds(endPos)
	if startB.Size.Height <= 0 || endB.Size.Height <= 0 {
		return minH
	}
	span := (endB.Origin.Y + endB.Size.Height) - startB.Origin.Y
	return clampEditorHeight(span+composerVertPadding, minH, maxH)
}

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
	expandedModalOpen := core.NewSignal(cx, false)
	focused := core.NewSignal(cx, false)
	dragging := core.NewSignal(cx, false)
	mounted := core.NewSignal(cx, false)
	rev := core.NewSignal(cx, 0)
	modalRev := core.NewSignal(cx, 0)
	drafts := newComposerDraftStore()

	var sendComposer func()
	var session *richeditor.Session
	var modalSession *richeditor.Session
	var closeExpandedModal func(syncBack bool)
	var sendFromModal func()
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
				"Escape": func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
					if attachMenuOpen.Get() {
						if dispatch != nil {
							attachMenuOpen.Set(false)
						}
						return true
					}
					if app.ReplyingTo.Get() != nil {
						if dispatch != nil {
							app.ReplyingTo.Set(nil)
						}
						return true
					}
					return false
				},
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

	modalSubmitExt := richeditor.Extension{
		Name:     "tgModalSubmit",
		Priority: 200,
		Keys: func(s *richeditor.Schema) map[string]richeditor.Command {
			return map[string]richeditor.Command{
				"Mod-Enter": func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
					if dispatch != nil && sendFromModal != nil {
						sendFromModal()
					}
					return true
				},
			}
		},
	}
	modalDeleteFallbackExt := richeditor.Extension{
		Name:     "tgModalDeleteChar",
		Priority: 10,
		Keys: func(s *richeditor.Schema) map[string]richeditor.Command {
			delBack := func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
				if modalSession == nil || !st.Selection.Empty() {
					return false
				}
				r := st.Selection.HeadPos()
				if r.ParentOffset == 0 || !r.Parent().InlineContent() {
					return false
				}
				if dispatch != nil {
					modalSession.MoveChar(-1, true)
					modalSession.Run(richeditor.DeleteSelection)
				}
				return true
			}
			delFwd := func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
				if modalSession == nil || !st.Selection.Empty() {
					return false
				}
				r := st.Selection.HeadPos()
				if r.ParentOffset >= r.Parent().Content.Size || !r.Parent().InlineContent() {
					return false
				}
				if dispatch != nil {
					modalSession.MoveChar(1, true)
					modalSession.Run(richeditor.DeleteSelection)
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
	modalExts := append(
		richeditor.StarterKit(richeditor.StarterOptions{
			Link: richeditor.LinkOptions{Open: func(href string) { cx.OpenURL(href, nil) }},
		}),
		modalSubmitExt,
		modalDeleteFallbackExt,
	)
	modalSession, err = richeditor.NewSession(richeditor.SessionConfig{Extensions: modalExts})
	if err != nil {
		return core.Text{Content: "编辑器初始化失败: " + err.Error(), Style: core.Style{Color: colors.Danger(), Padding: core.All(12)}}
	}
	stopModal := modalSession.Subscribe(func(*richeditor.State, []*richeditor.Transaction) {
		modalRev.Update(func(n int) int { return n + 1 })
	})
	cx.Cleanup(stopModal)
	modalRef := &richeditor.Ref{}

	syncEditorDoc := func(dst, src *richeditor.Session) {
		if dst == nil || src == nil {
			return
		}
		if doc, parseErr := richeditor.DocFromJSONString(dst.State().Schema, src.JSON()); parseErr == nil && doc != nil {
			dst.SetContent(doc)
		}
	}

	clearSessionContent := func(s *richeditor.Session) {
		if s == nil {
			return
		}
		if emptyDoc, parseErr := richeditor.ParseMarkdown(s.State().Schema, ""); parseErr == nil && emptyDoc != nil {
			s.SetContent(emptyDoc)
		}
	}

	openExpandedModal := func() {
		syncEditorDoc(modalSession, session)
		clearSessionContent(session)
		expandedModalOpen.Set(true)
		modalRef.Focus()
	}
	closeExpandedModal = func(syncBack bool) {
		if syncBack {
			syncEditorDoc(session, modalSession)
		}
		clearSessionContent(modalSession)
		expandedModalOpen.Set(false)
		ref.Focus()
	}
	sendFromModal = func() {
		syncEditorDoc(session, modalSession)
		if composerCharCount(session.Text()) > composerMaxChars {
			app.Notify("消息过长", fmt.Sprintf("当前 %d 字，最多支持 %d 字", composerCharCount(session.Text()), composerMaxChars), ui.ToastWarning)
			return
		}
		clearSessionContent(modalSession)
		expandedModalOpen.Set(false)
		sendComposer()
	}
	insertEmoji := func(glyph string) {
		session.TypeText(glyph, nil)
		ref.Focus()
	}
	if setEmojiInserter != nil {
		setEmojiInserter(insertEmoji)
	}
	emojiHoverOpen := core.NewSignal(cx, false)

	hasContent := func() bool {
		rev.Get()
		return strings.TrimSpace(session.Text()) != "" || len(attachments.Get()) > 0
	}

	clearEditor := func() {
		if emptyDoc, err := richeditor.ParseMarkdown(session.State().Schema, ""); err == nil && emptyDoc != nil {
			session.SetContent(emptyDoc)
		}
		attachments.Set(nil)
		if chat := app.SelectedChat.Get(); chat != nil {
			drafts.Clear(chat.ChatID)
		}
	}

	var activeDraftChatID string
	stopDraftSync := cx.Effect(func() {
		chat := app.SelectedChat.Get()
		nextID := ""
		if chat != nil {
			nextID = chat.ChatID
		}
		if nextID == activeDraftChatID {
			return
		}
		if activeDraftChatID != "" {
			drafts.Save(activeDraftChatID, session.Text(), session.JSON(), core.Untracked(cx, attachments.Get))
		}
		activeDraftChatID = nextID
		if d, ok := drafts.Load(nextID); ok {
			if doc, parseErr := richeditor.DocFromJSONString(session.State().Schema, d.DocJSON); parseErr == nil && doc != nil {
				session.SetContent(doc)
			}
			attachments.Set(d.Attachments)
		} else {
			if emptyDoc, parseErr := richeditor.ParseMarkdown(session.State().Schema, ""); parseErr == nil && emptyDoc != nil {
				session.SetContent(emptyDoc)
			}
			attachments.Set(nil)
		}
	})
	cx.Cleanup(stopDraftSync)

	sendComposer = func() {
		if app.IsSendingMessage.Get() {
			return
		}
		plain := session.Text()
		atts := attachments.Get()
		if strings.TrimSpace(plain) == "" && len(atts) == 0 {
			return
		}
		if count := composerCharCount(plain); count > composerMaxChars {
			app.Notify("消息过长", fmt.Sprintf("当前 %d 字，最多支持 %d 字", count, composerMaxChars), ui.ToastWarning)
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

	appendClipboardImage := func(pngData []byte) {
		if len(pngData) == 0 {
			return
		}
		att := state.PendingAttachment{
			ID:      fmt.Sprintf("att-%d", attachSeq.Add(1)),
			Name:    fmt.Sprintf("screenshot-%s.png", time.Now().Format("150405")),
			MIME:    "image/png",
			Size:    int64(len(pngData)),
			Data:    pngData,
			IsImage: true,
		}
		attachments.Update(func(prev []state.PendingAttachment) []state.PendingAttachment {
			return append(append([]state.PendingAttachment(nil), prev...), att)
		})
	}

	pasteFromClipboard := func(allowTextFallback bool) {
		attachMenuOpen.Set(false)
		cx.ReadClipboardFiles(func(uris []string) {
			if len(uris) > 0 {
				var files []core.File
				for _, u := range uris {
					if f, err := core.FileFromURL(u); err == nil {
						files = append(files, f)
					}
				}
				if len(files) > 0 {
					addFiles(files)
					return
				}
			}
			cx.ReadClipboardImage(func(img core.ClipboardImage, ok bool, err error) {
				if err != nil {
					app.Notify("读取剪贴板图片失败", err.Error(), ui.ToastWarning)
					return
				}
				if ok && len(img.PNG) > 0 {
					appendClipboardImage(img.PNG)
					return
				}
				if !allowTextFallback {
					return
				}
				cx.ReadClipboard(func(text string) {
					if text == "" {
						app.Notify("剪贴板为空", "未检测到可粘贴的图片、文件或文本", ui.ToastInfo)
						return
					}
					if expandedModalOpen.Get() && modalSession != nil {
						modalSession.TypeText(text, nil)
						modalRef.Focus()
					} else if session != nil {
						session.TypeText(text, nil)
						ref.Focus()
					}
				})
			})
		})
	}

	var lastPasteHandledAt time.Time
	cx.OnKey("mod+v", func() {
		if !focused.Get() && !expandedModalOpen.Get() {
			return
		}
		cx.Post(func() {
			if time.Since(lastPasteHandledAt) < 250*time.Millisecond {
				return
			}
			pasteFromClipboard(false)
		})
	})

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
		lastPasteHandledAt = time.Now()
		var files []core.File
		var localAdded []state.PendingAttachment
		needClipboardFallback := false

		for _, u := range uris {
			if f, err := core.FileFromURL(u); err == nil {
				files = append(files, f)
				continue
			}
			if info, err := os.Stat(u); err == nil && !info.IsDir() {
				if data, rErr := os.ReadFile(u); rErr == nil && len(data) > 0 {
					name := filepath.Base(u)
					mt := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
					localAdded = append(localAdded, state.PendingAttachment{
						ID:      fmt.Sprintf("att-%d", attachSeq.Add(1)),
						Name:    name,
						MIME:    mt,
						Size:    int64(len(data)),
						Data:    data,
						IsImage: strings.HasPrefix(mt, "image/"),
					})
					continue
				}
			}
			// Non-URL names (e.g. "image.png" emitted by richeditor for in-memory PasteEvent.Files)
			// are resolved directly via ReadClipboardFiles / ReadClipboardImage.
			needClipboardFallback = true
		}
		if len(files) > 0 {
			addFiles(files)
		}
		if len(localAdded) > 0 {
			attachments.Update(func(prev []state.PendingAttachment) []state.PendingAttachment {
				return append(append([]state.PendingAttachment(nil), prev...), localAdded...)
			})
		}
		if needClipboardFallback && len(files) == 0 && len(localAdded) == 0 {
			pasteFromClipboard(false)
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
		OnLayout: func(core.Bounds) {
			if !mounted.Get() {
				mounted.Set(true)
			}
		},
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(composerMinEditorHeight),
			MaxHeight:  core.Pt(composerMaxEditorHeight),
		},
		StyleFunc: func() core.Style {
			mounted.Get()
			rev.Get()
			h := measureEditorHeight(ref, session, composerMinEditorHeight, composerMaxEditorHeight)
			return core.Style{
				Height: core.Pt(h),
			}
		},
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

	sizes := components.SizeConfigFor(cx.Env())
	var attachBtnRef core.Ref
	var attachClickPos core.Point
	hasAttachClickPos := false
	showNativeAttachMenu := func() {
		items := []desktop.MenuItem{
			{
				Label:    "发送图片",
				Icon:     core.MenuIcon{SVG: lucide.Image(), Template: true},
				OnSelect: pickImages,
			},
			{
				Label:    "发送文件",
				Icon:     core.MenuIcon{SVG: lucide.FileText(), Template: true},
				OnSelect: pickFiles,
			},
			{
				Label:    "粘贴剪贴板",
				Icon:     core.MenuIcon{SVG: lucide.ClipboardPaste(), Template: true},
				OnSelect: func() { pasteFromClipboard(true) },
			},
		}
		if hasAttachClickPos {
			at := attachClickPos
			hasAttachClickPos = false
			desktop.PopupMenu(cx, items, at, nil)
			return
		}
		attachBtnRef.Measure(func(_, page core.Bounds, ok bool) {
			at := core.Point{}
			if ok {
				at = core.Point{X: page.Origin.X, Y: page.Origin.Y - 4}
			}
			desktop.PopupMenu(cx, items, at, nil)
		})
	}
	attachPill := components.FloatingPill{
		Theme:       app.Theme,
		Glass:       app.LiquidGlassEnabled,
		Material:    app.SurfaceMaterial,
		Highlighted: dragging.Get,
		Shadows: []core.BoxShadow{
			{Offset: core.Point{Y: 2}, Blur: 12, Color: app.Theme.ShadowSubtle()},
			{Offset: core.Point{Y: 6}, Blur: 20, Color: app.Theme.ShadowMedium()},
		},
		Style: core.Style{
			Width:          core.Pt(sizes.FloatingButtonSize),
			Height:         core.Pt(sizes.FloatingButtonSize),
			FlexShrink:     core.NoShrink,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				if isDesktopMenuPlatform(cx) {
					return core.View{
						Ref: &attachBtnRef,
						OnMouseDown: func(ev core.MouseButtonEvent) {
							attachClickPos = ev.PagePosition
							hasAttachClickPos = true
						},
						Children: []core.Node{
							components.CircleIconButton(assets.Paperclip, "添加附件", "btn-attach-menu", sizes.FloatingButtonSize, sizes.FloatingButtonIconSize, showNativeAttachMenu),
						},
					}
				}
				return ui.Popover{
					Open:         attachMenuOpen.Get,
					OnOpenChange: func(open bool, _ base.Reason) { attachMenuOpen.Set(open) },
					Placement:    core.PlaceTop,
					Align:        core.AlignStart,
					Label:        "添加附件",
					TestID:       "btn-attach-menu",
					Trigger:      components.CircleIconButton(assets.Paperclip, "", "", sizes.FloatingButtonSize, sizes.FloatingButtonIconSize, nil),
					Children: []core.Node{
						core.View{
							Style: core.Style{Gap: 2, Width: core.Pt(168)},
							Children: []core.Node{
								components.MenuActionButton("发送图片", lucide.Image, pickImages),
								components.MenuActionButton("发送文件", lucide.FileText, pickFiles),
								components.MenuActionButton("粘贴剪贴板", lucide.ClipboardPaste, func() { pasteFromClipboard(true) }),
							},
						},
					},
				}
			}),
		},
	}

	inputPill := components.FloatingPill{
		Theme:    app.Theme,
		Glass:    app.LiquidGlassEnabled,
		Material: app.SurfaceMaterial,
		TestID:   "chat-composer",
		Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		OnPress: func() {
			ref.Focus()
		},
		CornerRadiusFn: func() core.Points {
			mounted.Get()
			rev.Get()
			if app.ReplyingTo.Get() != nil ||
				measureEditorHeight(ref, session, composerMinEditorHeight, composerMaxEditorHeight) > composerMinEditorHeight+4 {
				return 20
			}
			return 999
		},
		Highlighted: dragging.Get,
		Shadows: []core.BoxShadow{
			{Offset: core.Point{Y: 2}, Blur: 12, Color: app.Theme.ShadowSubtle()},
			{Offset: core.Point{Y: 6}, Blur: 20, Color: app.Theme.ShadowMedium()},
		},
		Style: core.Style{
			FlexGrow:       1,
			FlexShrink:     core.Shrink(1),
			MinWidth:       core.Pt(0),
			MinHeight:      core.Pt(sizes.FloatingButtonSize),
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			// Reply indicator bar (TG-style)
			core.Show{
				When: func() bool { return app.ReplyingTo.Get() != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						TestID: "composer-reply-bar",
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceBetween,
							Padding:        core.Edges{Top: 8, Bottom: 2, Left: 14, Right: 10},
							Gap:            8,
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:   core.Row,
									AlignItems:  core.AlignCenter,
									Gap:         8,
									FlexGrow:    1,
									FlexShrink:  core.Shrink(1),
									MinWidth:    core.Pt(0),
									Borders:     core.Edges{Left: 2},
									BorderColor: colors.Accent(),
									Padding:     core.Edges{Left: 8},
								},
								Children: []core.Node{
									core.Icon{SVG: lucide.Reply(), Style: core.Style{FontSize: 14, Color: colors.Accent(), FlexShrink: core.NoShrink}},
									core.Text{
										ContentFunc: func() string {
											if r := app.ReplyingTo.Get(); r != nil {
												return "回复: " + app.MaskPrivacyMessage(r.ParseContent())
											}
											return ""
										},
										MaxLines:      1,
										EllipsizeMode: core.EllipsizeTail,
										Style:         core.Style{FontSize: 12, Color: colors.Muted(), FlexShrink: core.Shrink(1)},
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

			// Main input row: [Input] [Right Actions Group: Expand (4+ lines) + Emoji + Send]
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
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
						},
						Children: []core.Node{editorView},
					},
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignEnd,
							AlignSelf:  core.AlignStretch,
							FlexShrink: core.NoShrink,
						},
						Children: []core.Node{
							core.Show{
								When: func() bool {
									rev.Get()
									return composerCharCount(session.Text()) >= composerCounterThreshold
								},
								Then: func(cx *core.Scope) core.Node {
									return core.Text{
										ContentFunc: func() string {
											rev.Get()
											return fmt.Sprintf("%d/%d", composerCharCount(session.Text()), composerMaxChars)
										},
										StyleFunc: func() core.Style {
											rev.Get()
											col := colors.Muted()
											if composerCharCount(session.Text()) > composerMaxChars {
												col = colors.Danger()
											}
											return core.Style{
												FontSize:   11,
												Color:      col,
												Margin:     core.Edges{Right: 4},
												FlexShrink: core.NoShrink,
											}
										},
									}
								},
							},
							core.View{
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Gap:        6,
									FlexShrink: core.NoShrink,
									Animated:   &core.AnimatedStyle{TranslateX: iconsSlideX},
								},
								Children: []core.Node{
									base.HoverCard{
										Open:       emojiHoverOpen.Get,
										OpenDelay:  250 * time.Millisecond,
										CloseDelay: 300 * time.Millisecond,
										Placement:  core.PlaceTop,
										Align:      core.AlignEnd,
										Offset:     6,
										Margin:     8,
										TestID:     "emoji-hover-popover",
										OnOpenChange: func(open bool, _ base.Reason) {
											if open && app.ShowInspector.Get() && app.RightPanelMode.Get() == "emoji" {
												return
											}
											emojiHoverOpen.Set(open)
										},
										PopupStyle: core.Style{
											Width:    core.Pt(308),
											Overflow: core.Hidden,
										},
										PopupStyleFunc: func() core.Style {
											return ui.FinOf(cx).Menu().Over(core.Style{
												CornerRadius: ui.RadiusCard,
												BorderWidth:  1,
												Color:        ui.ColorsOf(cx).Text(),
											})
										},
										StartingStyle: core.Style{Opacity: core.Alpha(0)},
										EndingStyle:   core.Style{Opacity: core.Alpha(0)},
										Trigger: composerIconBtn(
											assets.EmojiCircleOutline,
											"打开表情面板",
											"btn-emoji-picker",
											32,
											func() bool { return app.ShowInspector.Get() && app.RightPanelMode.Get() == "emoji" },
											func() {
												emojiHoverOpen.Set(false)
												if app.ShowInspector.Get() && app.RightPanelMode.Get() == "emoji" {
													app.ShowInspector.Set(false)
													return
												}
												app.RightPanelMode.Set("emoji")
												app.ShowInspector.Set(true)
											},
										),
										Children: []core.Node{
											telegramEmojiPanelWithOptions(cx, emojiPanelOptions{
												AdaptiveHeight: true,
												MaxListHeight:  280,
											}, insertEmoji),
										},
									},
								},
							},
							core.View{
								Style: core.Style{
									Direction:  core.Column,
									AlignItems: core.AlignCenter,
									AlignSelf:  core.AlignStretch,
									FlexShrink: core.NoShrink,
								},
								StyleFunc: func() core.Style {
									ml := core.Points(0)
									if sendSlotVisible.Get() {
										ml = 6
									}
									return core.Style{
										Margin: core.Edges{Left: ml},
									}
								},
								Children: []core.Node{
									core.Show{
										When: func() bool {
											mounted.Get()
											rev.Get()
											return shouldShowExpandButton(measureEditorHeight(ref, session, composerMinEditorHeight, composerMaxEditorHeight))
										},
										Then: func(cx *core.Scope) core.Node {
											return composerIconBtn(
												assets.Fullscreen,
												"展开大窗口编辑",
												"btn-expand-composer",
												32,
												expandedModalOpen.Get,
												openExpandedModal,
											)
										},
									},
									core.View{Style: core.Style{FlexGrow: 1}},
									core.View{
										Style: core.Style{
											Height:         core.Pt(32),
											FlexShrink:     core.NoShrink,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifyCenter,
											Overflow:       core.Hidden,
										},
										StyleFunc: func() core.Style {
											w := core.Points(0)
											if sendSlotVisible.Get() {
												w = 42
											}
											return core.Style{
												Width: core.Pt(w),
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
			},
		},
	}

	modalToolBtn := func(icon func() *core.SVG, label, testID, markOrNode, command string) core.Node {
		return ui.IconButton{
			Icon:    icon,
			Label:   label,
			TestID:  testID,
			Variant: ui.IconButtonGhost,
			Size:    32,
			Selected: func() bool {
				if markOrNode == "" {
					return false
				}
				modalRev.Get()
				return modalSession.IsActive(markOrNode, nil)
			},
			OnPress: func() {
				modalSession.RunNamed(command, nil)
				modalRef.Focus()
			},
		}
	}

	expandedDialog := ui.Dialog{
		Open: expandedModalOpen.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				closeExpandedModal(true)
			}
		},
		Bare:  true,
		Label: "大窗口编辑消息",
		StyleFunc: func() core.Style {
			return core.Style{
				Width:        core.Pt(680),
				MaxWidth:     core.Pct(92),
				Height:       core.Pt(500),
				MaxHeight:    core.Pct(85),
				CornerRadius: 20,
				Background:   colors.Surface(),
				BorderWidth:  1,
				BorderColor:  colors.Border(),
				Overflow:     core.Hidden,
				Position:     core.Relative,
			}
		},
		Children: []core.Node{
			// Full-panel solid editing surface
			uirich.View{
				Editor:      modalSession,
				Ref:         modalRef,
				AutoFocus:   true,
				TestID:      "expanded-composer-input",
				Label:       "大窗口消息输入框",
				Placeholder: "Write a message...",
				OnPasteFiles: func(paths []string) {
					handleFileURIs(paths)
				},
				StylesFunc: func() richeditor.Styles {
					return richeditor.Styles{
						Content: core.Style{
							FontSize:   14.5,
							LineHeight: 22,
							Padding:    core.Edges{Top: 68, Bottom: 28, Left: 20, Right: 20},
							Gap:        6,
						},
						Placeholder: core.Style{Color: colors.Faint()},
					}
				},
				Style: core.Style{
					Width:  core.Pct(100),
					Height: core.Pct(100),
				},
			},
			// Top floating Liquid Glass controls (Close + Tools Pill + Send)
			core.View{
				Style: core.Style{
					Position:       core.Absolute,
					Top:            core.Pt(14),
					Left:           core.Pt(16),
					Right:          core.Pt(16),
					ZIndex:         2,
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Gap:            10,
				},
				Children: []core.Node{
					components.FloatingIconButton{
						Theme:    app.Theme,
						Glass:    app.LiquidGlassEnabled,
						Material: app.SurfaceMaterial,
						Icon:     lucide.X,
						IconSize: sizes.ToolbarButtonIconSize,
						Size:     sizes.FloatingButtonSize,
						Label:    "关闭",
						TestID:   "btn-modal-close",
						OnPress:  func() { closeExpandedModal(true) },
					},
					components.FloatingPill{
						Theme:        app.Theme,
						Glass:        app.LiquidGlassEnabled,
						Material:     app.SurfaceMaterial,
						CornerRadius: 999,
						TestID:       "expanded-composer-toolbar",
						Style: core.Style{
							Height:     core.Pt(sizes.HeaderPillHeight),
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Padding:    core.Symmetric(0, 6),
							Gap:        2,
							FlexShrink: core.Shrink(1),
						},
						Children: []core.Node{
							ui.Tooltip{
								Text:    "添加图片",
								Trigger: components.CircleIconButton(lucide.Plus, "添加图片", "btn-modal-add-image", sizes.ToolbarButtonSize, sizes.ToolbarButtonIconSize, pickImages),
							},
							modalToolBtn(lucide.Bold, "加粗", "btn-modal-bold", "bold", "toggleBold"),
							modalToolBtn(lucide.Italic, "斜体", "btn-modal-italic", "italic", "toggleItalic"),
							modalToolBtn(lucide.Strikethrough, "删除线", "btn-modal-strike", "strike", "toggleStrike"),
							modalToolBtn(lucide.List, "无序列表", "btn-modal-list", "bulletList", "toggleBulletList"),
							modalToolBtn(lucide.TextQuote, "引用", "btn-modal-quote", "blockquote", "toggleBlockquote"),
							modalToolBtn(lucide.SquareCode, "代码块", "btn-modal-code", "codeBlock", "toggleCodeBlock"),
							ui.Tooltip{
								Text:    "添加文件",
								Trigger: components.CircleIconButton(assets.Paperclip, "添加文件", "btn-modal-attach", sizes.ToolbarButtonSize, sizes.ToolbarButtonIconSize, pickFiles),
							},
							ui.Tooltip{
								Text:    "粘贴剪贴板",
								Trigger: components.CircleIconButton(lucide.ClipboardPaste, "粘贴剪贴板", "btn-modal-paste-clipboard", sizes.ToolbarButtonSize, sizes.ToolbarButtonIconSize, func() { pasteFromClipboard(true) }),
							},
							ui.Tooltip{
								Text: "打开表情面板",
								Trigger: components.CircleIconButton(assets.EmojiCircleOutline, "打开表情面板", "btn-modal-emoji", sizes.ToolbarButtonSize, sizes.ToolbarButtonIconSize, func() {
									closeExpandedModal(true)
									app.RightPanelMode.Set("emoji")
									app.ShowInspector.Set(true)
								}),
							},
						},
					},
					base.Button{
						Label:   "发送",
						TestID:  "btn-modal-send-message",
						Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
						Disabled: func() bool {
							modalRev.Get()
							return app.IsSendingMessage.Get() || (strings.TrimSpace(modalSession.Text()) == "" && len(attachments.Get()) == 0)
						},
						Style: core.Style{
							Width:          core.Pt(sizes.FloatingButtonSize),
							Height:         core.Pt(sizes.FloatingButtonSize),
							CornerRadius:   999,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Cursor:         core.CursorPointer,
							FlexShrink:     core.NoShrink,
						},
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
							sendFromModal()
						},
						Children: []core.Node{
							ui.IconOf(assets.SendFilled, 18, colors.OnAccent),
						},
					},
				},
			},
			// Subtle bottom-right character counter when text gets long
			core.Show{
				When: func() bool {
					modalRev.Get()
					return composerCharCount(modalSession.Text()) >= composerCounterThreshold
				},
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: func() string {
							modalRev.Get()
							return fmt.Sprintf("%d / %d", composerCharCount(modalSession.Text()), composerMaxChars)
						},
						StyleFunc: func() core.Style {
							modalRev.Get()
							col := colors.Muted()
							if composerCharCount(modalSession.Text()) > composerMaxChars {
								col = colors.Danger()
							}
							return core.Style{
								Position: core.Absolute,
								Bottom:   core.Pt(10),
								Right:    core.Pt(18),
								FontSize: 11,
								Color:    col,
							}
						},
					}
				},
			},
		},
	}

	attachmentsStrip := core.Show{
		When: func() bool { return len(attachments.Get()) > 0 },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "composer-attachments-strip",
				Style: core.Style{
					Direction: core.Row,
					Wrap:      core.Wrap,
					Gap:       8,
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
							return attachmentChip(cx, app, att, remove)
						},
					),
				},
			}
		},
	}

	return core.Group{
		core.View{
			OnFileDragEnter: func() { dragging.Set(true) },
			OnFileDragLeave: func() { dragging.Set(false) },
			OnFileDrop: func(uris []string) {
				dragging.Set(false)
				handleFileURIs(uris)
			},
			Style: core.Style{
				Position: core.Absolute,
				Bottom:   core.Pt(12),
				Left:     core.Pt(14),
				Right:    core.Pt(14),
				ZIndex:   3,
				Gap:      8,
			},
			Children: []core.Node{
				attachmentsStrip,
				core.View{
					Style: core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignEnd,
						Gap:        8,
					},
					Children: []core.Node{
						attachPill,
						inputPill,
					},
				},
			},
		},
		expandedDialog,
	}
}

func attachmentChip(cx *core.Scope, app *state.AppState, att state.PendingAttachment, onRemove func()) core.Node {
	colors := theme.Of(cx)
	var leading core.Node
	if att.IsImage && len(att.Data) > 0 {
		leading = core.Image{
			Source:     core.ImageSource{Data: att.Data},
			ResizeMode: core.Cover,
			Style:      core.Style{Width: core.Pt(36), Height: core.Pt(36), CornerRadius: 999, FlexShrink: core.NoShrink},
		}
	} else {
		leading = core.View{
			Style: core.Style{
				Width:          core.Pt(36),
				Height:         core.Pt(36),
				CornerRadius:   999,
				Background:     colors.AccentTint(),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				FlexShrink:     core.NoShrink,
			},
			Children: []core.Node{
				core.Icon{SVG: lucide.FileText(), Style: core.Style{FontSize: 18, Color: colors.Accent()}},
			},
		}
	}

	return components.FloatingPill{
		Theme:    app.Theme,
		Glass:    app.LiquidGlassEnabled,
		Material: app.SurfaceMaterial,
		TestID:   "composer-attachment-" + att.ID,
		Shadows: []core.BoxShadow{
			{Offset: core.Point{Y: 2}, Blur: 12, Color: app.Theme.ShadowSubtle()},
			{Offset: core.Point{Y: 6}, Blur: 20, Color: app.Theme.ShadowMedium()},
		},
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        8,
			Padding:    core.Edges{Top: 4, Bottom: 4, Left: 4, Right: 8},
			MaxWidth:   core.Pt(220),
		},
		Children: []core.Node{
			leading,
			core.View{
				Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 1},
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
