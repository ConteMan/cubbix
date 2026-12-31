package main

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func translateResultLines(value string) int {
	const columns = 56
	lines := 0
	for _, line := range splitTranslateLines(value) {
		lines++
		count := len([]rune(line))
		if count > columns {
			lines += (count - 1) / columns
		}
	}
	if lines < 1 {
		lines = 1
	}
	return lines
}

func clampTranslate(value, low, high float32) float32 {
	return float32(math.Max(float64(low), math.Min(float64(high), float64(value))))
}

func (a *application) translateResultHeight(t tokenValues, s *translateState) float32 {
	needed := 2*t.Space12 + float32(translateResultLines(s.output))*t.FontSizeBody*t.LineHeightBody
	switch s.phase {
	case translateFailed, translateNotConfigured:
		needed += t.Space8 + t.SizeSegmentHeight
	case translateLoading, translateStreaming:
		needed += t.FontSizeSmall * t.LineHeightBody
	}
	return clampTranslate(needed, 64, t.SizeTranslateResultMax)
}

// dictionaryHeaderHeight is the folded row (chevron + label).
func dictionaryHeaderHeight(t tokenValues) float32 { return t.Space20 + t.Space4 }

// dictionaryBodyHeight is the expanded preview: the first few lines, bounded
// by SizeTranslateDictionaryMax. Longer definitions scroll inside the block.
func dictionaryBodyHeight(t tokenValues) float32 {
	return clampTranslate(t.SizeTranslateDictionaryPreviewLines*t.FontSizeSmall*t.LineHeightBody,
		0, t.SizeTranslateDictionaryMax)
}

func dictionaryBlockHeight(t tokenValues, expanded bool) float32 {
	height := dictionaryHeaderHeight(t)
	if expanded {
		height += dictionaryBodyHeight(t)
	}
	return height
}

func translateNonResultHeight(t tokenValues, s *translateState) float32 {
	input := t.SizeTranslateInputBase + float32(translateInputLines(s.input)-1)*t.SizeTranslateInputLine
	height := t.SizeJSONToolbarHeight + t.StrokeHairline + 2*t.Space12 + input + 2*t.Space8 + t.SizeTranslateDirectionHeight
	if s.clipped > 0 {
		height += t.FontSizeSmall*t.LineHeightBody + t.Space8
	}
	if s.denied {
		height += t.SizeSegmentHeight + t.Space8
	}
	if strings.TrimSpace(s.dictionary) != "" {
		height += t.Space8 + t.StrokeHairline + t.Space8 + dictionaryBlockHeight(t, s.dictionaryExpanded)
	}
	return height
}

func (a *application) translateHeight(t tokenValues, s *translateState) float32 {
	if s == nil {
		return t.SizeTranslateMinHeight
	}
	height := translateNonResultHeight(t, s) + a.translateResultHeightForState(t, s)
	return clampTranslate(height, t.SizeTranslateMinHeight, t.SizeTranslateMaxHeight)
}

func (a *application) translateView(c *ui.Context) {
	locale, t := applyTheme(c)
	s := a.translate
	if s == nil {
		return
	}
	text := func(key string) string { return a.text(locale, key) }
	if a.translateCopyExpired(c.Now()) {
		s.copiedUntil = time.Time{}
	}
	c.OnShortcut(0, ui.KeyEscape, a.closeTranslate)
	c.OnShortcut(ui.Cmd, ui.KeyW, a.closeTranslate)
	c.OnShortcut(ui.Cmd|ui.Alt, ui.KeyP, func() { a.setTranslatePinned(!s.pinned) })
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyC, a.copyTranslateResult)
	c.OnShortcut(ui.Cmd, ui.KeyK, a.clearTranslateInput)
	c.OnShortcut(ui.Cmd, ui.KeyR, func() {
		if strings.TrimSpace(s.input) != "" {
			a.submitTranslate()
		}
	})
	c.Root().Background(ui.Hex(t.ColorCard))
	ui.Column(c.Key("translate-root")).Fill().Children(func() {
		a.translateToolbar(c, t, locale, s)
		ui.Box(c).FillWidth().Height(t.StrokeHairline).Background(ui.Hex(t.ColorSeparator))
		ui.Column(c.Key("translate-panel")).FillWidth().Grow(1).MinHeight(0).
			Padding(t.Space12).Gap(t.Space8).Children(func() {
			a.translateSourceCard(c, t, locale, s)
			if s.denied {
				a.translateSelectionHint(c, t, locale)
			}
			if s.clipped > 0 {
				ui.Text(c, fmt.Sprintf(text("TranslateTooLong"), maxTranslateInput)).
					Height(t.FontSizeSmall * t.LineHeightBody).Shrink(0).
					FontSize(t.FontSizeSmall).LineHeight(t.LineHeightBody).
					TextColor(ui.Hex(t.ColorTextSecondary)).SingleLine()
			}
			a.translateDirectionBar(c, t, locale, s)
			a.translateResultCard(c, t, locale, s)
			if strings.TrimSpace(s.dictionary) != "" {
				ui.Box(c.Key("translate-dictionary-separator")).FillWidth().
					Height(t.StrokeHairline).Shrink(0).Background(ui.Hex(t.ColorSeparator))
				a.translateDictionaryBlock(c, t, locale, s)
			}
		})
	})
}

func (a *application) translateToolbar(c *ui.Context, t tokenValues, locale string, s *translateState) {
	ui.Row(c.Key("translate-toolbar")).FillWidth().Height(t.SizeJSONToolbarHeight).Shrink(0).
		Padding(t.Space8, t.Space12, t.Space8, t.SizeJSONTitleInset).Gap(t.Space4).AlignItems(ui.Center).Children(func() {
		ui.Row(c.Key("translate-title-drag")).Grow(1).FillHeight().DragWindow().AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.text(locale, "Translate")).FontSize(t.FontSizeSmall).TextColor(ui.Hex(t.ColorTextSecondary)).SingleLine()
		})
		glyph, label := "pin", a.text(locale, "R07Pin")
		if s.pinned {
			label = a.text(locale, "R07Unpin")
		}
		pinBtn := ui.ButtonBase(c.Key("translate-pin")).Size(t.SizeIconButton, t.SizeIconButton).
			Radius(t.RadiusControl).FocusRing(true).Label(label).Tooltip(label + " (⌥⌘P)").
			OnClick(func() { a.setTranslatePinned(!s.pinned) })
		if s.pinned {
			pinBtn.Background(ui.Hex(t.ColorAccentSoft))
		} else if pinBtn.Hovered() {
			pinBtn.Background(ui.Hex(t.ColorControlHover))
		}
		pinBtn.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, icon(glyph)).Size(t.SizeIcon, t.SizeIcon).TextColor(ui.Hex(t.ColorTextSecondary))
			})
		})
		settingsLabel := a.text(locale, "TranslateOpenSettings")
		settingsBtn := ui.ButtonBase(c.Key("translate-toolbar-settings")).Size(t.SizeIconButton, t.SizeIconButton).
			Radius(t.RadiusControl).FocusRing(true).Label(settingsLabel).Tooltip(settingsLabel).
			OnClick(a.openTranslateSettings)
		if settingsBtn.Hovered() {
			settingsBtn.Background(ui.Hex(t.ColorControlHover))
		}
		settingsBtn.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, icon("settings-2")).Size(t.SizeIcon, t.SizeIcon).TextColor(ui.Hex(t.ColorTextSecondary))
			})
		})
	})
}

func (a *application) translateSourceCard(c *ui.Context, t tokenValues, locale string, s *translateState) {
	text := func(key string) string { return a.text(locale, key) }
	isLong := translateInputIsLong(s.input)
	inputHeight := t.SizeTranslateInputBase + float32(translateInputLines(s.input)-1)*t.SizeTranslateInputLine
	hasInput := strings.TrimSpace(s.input) != ""
	runeCount := utf8.RuneCountInString(s.input)

	card := ui.Column(c.Key("translate-source-card")).FillWidth().
		Radius(t.RadiusCard).Background(ui.Hex(t.ColorControl)).
		Padding(t.Space4, t.Space4, t.Space4, t.Space4)
	if isLong {
		card = card.Grow(2).MinHeight(inputHeight + t.SizeIconButton + t.Space8)
	} else {
		card = card.Shrink(0)
	}
	card.Children(func() {
		box := ui.Box(c).FillWidth()
		if isLong {
			box = box.Grow(1).MinHeight(0)
		} else {
			box = box.Height(inputHeight).Shrink(0)
		}
		box.Children(func() {
			input := ui.TextArea(c.Key("translate-source"), &s.input).Fill().MinHeight(0).Padding(t.Space4, t.Space8).
				Border(0, ui.Hex(t.ColorTransparent)).Radius(t.RadiusControl).Background(ui.Hex(t.ColorTransparent)).
				FontSize(t.FontSizeBody).LineHeight(t.LineHeightBody).
				Placeholder(text("TranslateInputPlaceholder")).Label(text("TranslateInputPlaceholder")).FocusRing(true)
			input.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false // Shift+Enter breaks the line.
				}
				s.input = k.Text()
				a.submitTranslate()
				k.SetText(s.input)
				return true
			})
			input.OnChange(a.syncTranslateInput)
			if s.focus {
				s.focus = false
				input.Focus()
			}
		})
		if hasInput || s.speaking {
			ui.Row(c.Key("translate-source-actions")).FillWidth().Height(t.SizeIconButton).Shrink(0).
				Padding(0, t.Space4, 0, t.Space8).Gap(t.Space4).AlignItems(ui.Center).Children(func() {
				if runeCount >= 200 {
					ui.Text(c, fmt.Sprintf("%d", runeCount)).FontSize(t.FontSizeSmall).
						TextColor(ui.Hex(t.ColorTextDisabled)).SingleLine()
				}
				ui.Row(c).Grow(1).FillHeight()
				a.translateSpeakButton(c, t, locale, s)
				if hasInput {
					clearLabel := text("TranslateClear")
					clearBtn := ui.ButtonBase(c.Key("translate-clear")).Size(t.SizeIconButton, t.SizeIconButton).
						Shrink(0).Radius(t.RadiusControl).FocusRing(true).Label(clearLabel).Tooltip(clearLabel + " (⌘K)").
						OnClick(a.clearTranslateInput)
					if clearBtn.Hovered() {
						clearBtn.Background(ui.Hex(t.ColorControlHover))
					}
					clearBtn.Children(func() {
						ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
							ui.Icon(c, icon("x")).Size(t.SizeIconSmall, t.SizeIconSmall).TextColor(ui.Hex(t.ColorTextSecondary))
						})
					})
				}
			})
		}
	})
}

// translateSelectionHint is the one-line, in-panel permission guide. It sits
// directly under the input and above the direction row; the text button opens
// System Settings on demand and never shows a system dialog by itself.
func (a *application) translateSelectionHint(c *ui.Context, t tokenValues, locale string) {
	text := func(key string) string { return a.text(locale, key) }
	label := text("TranslateSelectionDenied")
	ui.Row(c.Key("translate-selection-hint")).FillWidth().Height(t.SizeSegmentHeight).Shrink(0).
		Gap(t.Space8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).Grow(1).MinWidth(0).FontSize(t.FontSizeSmall).
			LineHeight(t.LineHeightBody).TextColor(ui.Hex(t.ColorTextSecondary)).
			SingleLine().Label(label).Tooltip(label)
		a.translateTextButton(c, t, "translate-selection-grant-panel",
			text("TranslateGrantAccess"), a.grantAccessibility)
	})
}

func (a *application) translateDirectionBar(c *ui.Context, t tokenValues, locale string, s *translateState) {
	text := func(key string) string { return a.text(locale, key) }
	_, target := a.translateDirection(s)
	label := text("TranslateToEnglish")
	if target == "zh-Hans" {
		label = text("TranslateToChinese")
	}
	hasInput := strings.TrimSpace(s.input) != ""
	ui.Row(c.Key("translate-direction-bar")).FillWidth().Height(t.SizeIconButton).Shrink(0).
		Gap(t.Space8).AlignItems(ui.Center).Children(func() {
		swapBtn := ui.ButtonBase(c.Key("translate-direction")).Height(t.SizeIconButton).
			PaddingX(t.Space8).Radius(t.RadiusControl).
			Justify(ui.Start).AlignItems(ui.Center).
			FocusRing(true).Label(text("TranslateSwapDirection")).Tooltip(text("TranslateSwapDirection")).
			OnClick(a.swapTranslateDirection)
		if swapBtn.Hovered() {
			swapBtn.Background(ui.Hex(t.ColorControlHover))
		}
		swapBtn.Children(func() {
			ui.Row(c).Gap(t.Space4).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icon("languages")).Size(t.SizeIconSmall, t.SizeIconSmall).
					TextColor(ui.Hex(t.ColorTextSecondary))
				ui.Text(c, label).FontSize(t.FontSizeSmall).LineHeight(t.LineHeightBody).
					TextColor(ui.Hex(t.ColorTextSecondary)).SingleLine()
			})
		})
		ui.Row(c).Grow(1).FillHeight()
		if hasInput {
			retryLabel := text("TranslateRetranslate")
			reBtn := ui.ButtonBase(c.Key("translate-retranslate")).Size(t.SizeIconButton, t.SizeIconButton).
				Shrink(0).Radius(t.RadiusControl).FocusRing(true).Label(retryLabel).Tooltip(retryLabel + " (⌘R)")
			if s.phase != translateLoading {
				reBtn = reBtn.OnClick(a.submitTranslate)
				if reBtn.Hovered() {
					reBtn.Background(ui.Hex(t.ColorControlHover))
				}
			} else {
				reBtn = reBtn.Disabled(true).Opacity(t.OpacityDisabled)
			}
			reBtn.Children(func() {
				ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Icon(c, icon("refresh-cw")).Size(t.SizeIconSmall, t.SizeIconSmall).
						TextColor(ui.Hex(t.ColorTextSecondary))
				})
			})
		}
	})
}

func (a *application) translateResultCard(c *ui.Context, t tokenValues, locale string, s *translateState) {
	text := func(key string) string { return a.text(locale, key) }
	hasOutput := (s.phase == translateStreaming || s.phase == translateDone) && strings.TrimSpace(s.output) != ""
	ui.Column(c.Key("translate-result-card")).FillWidth().Grow(3).MinHeight(64).
		Radius(t.RadiusCard).Border(t.StrokeHairline, ui.Hex(t.ColorSeparator)).
		Background(ui.Hex(t.ColorCard)).Padding(t.Space8, t.Space12, t.Space8, t.Space12).Gap(t.Space4).Children(func() {
		if hasOutput || s.phase == translateLoading {
			ui.Row(c.Key("translate-result-header")).FillWidth().Height(t.SizeIconButton).Shrink(0).
				Gap(t.Space4).AlignItems(ui.Center).Children(func() {
				if s.phase == translateLoading {
					ui.Spinner(c).Size(t.SizeIconSmall, t.SizeIconSmall).Label(text("TranslateBusy"))
					ui.Text(c, text("TranslateBusy")).FontSize(t.FontSizeSmall).
						TextColor(ui.Hex(t.ColorTextSecondary)).SingleLine()
				} else {
					ui.Text(c, text("TranslateResult")).FontSize(t.FontSizeSmall).
						TextColor(ui.Hex(t.ColorTextDisabled)).SingleLine()
				}
				ui.Row(c).Grow(1).FillHeight()
				if hasOutput {
					useLabel := text("TranslateUseResult")
					useBtn := ui.ButtonBase(c.Key("translate-use-result")).Size(t.SizeIconButton, t.SizeIconButton).
						Shrink(0).Radius(t.RadiusControl).FocusRing(true).Label(useLabel).Tooltip(useLabel).
						OnClick(a.useTranslateResultAsSource)
					if useBtn.Hovered() {
						useBtn.Background(ui.Hex(t.ColorControlHover))
					}
					useBtn.Children(func() {
						ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
							ui.Icon(c, icon("file-input")).Size(t.SizeIconSmall, t.SizeIconSmall).
								TextColor(ui.Hex(t.ColorTextSecondary))
						})
					})
				}
				a.translateCopyButton(c, t, locale, s)
			})
		}
		ui.Scroll(c.Key("translate-result-scroll")).FillWidth().Grow(1).MinHeight(0).
			AlignItems(ui.Start).Justify(ui.Start).Children(func() {
			ui.Column(c).FillWidth().AlignItems(ui.Start).Justify(ui.Start).Children(func() {
				a.translateResultContent(c, t, locale, s)
			})
		})
	})
}

func (a *application) translateResultHeightForState(t tokenValues, s *translateState) float32 {
	if s.phase == translateEmpty {
		return 44
	}
	return min(a.translateResultHeight(t, s), t.SizeTranslateMaxHeight-translateNonResultHeight(t, s))
}

// translateDictionaryBlock draws the local definition below the translation.
// The header row is the fold button; expanded, the plain text is split into
// readable lines and scrolls inside a bounded preview area.
func (a *application) translateDictionaryBlock(c *ui.Context, t tokenValues, locale string, s *translateState) {
	text := func(key string) string { return a.text(locale, key) }
	label := text("TranslateDictionary")
	glyph, tooltip := "chevron-down", text("TranslateDictionaryCollapse")
	if !s.dictionaryExpanded {
		glyph, tooltip = "chevron-right", text("TranslateDictionaryExpand")
	}
	ui.Column(c.Key("translate-dictionary")).FillWidth().Shrink(0).
		Height(dictionaryBlockHeight(t, s.dictionaryExpanded)).Children(func() {
		header := ui.ButtonBase(c.Key("translate-dictionary-toggle")).FillWidth().
			Height(dictionaryHeaderHeight(t)).Justify(ui.Start).AlignItems(ui.Center).
			FocusRing(true).Label(label).Tooltip(tooltip).OnClick(a.toggleDictionary)
		header.Children(func() {
			ui.Row(c).Gap(t.Space4).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icon(glyph)).Size(t.SizeIconSmall, t.SizeIconSmall).
					TextColor(ui.Hex(t.ColorTextSecondary))
				ui.Text(c, label).FontSize(t.FontSizeSmall).LineHeight(t.LineHeightBody).
					TextColor(ui.Hex(t.ColorTextSecondary)).SingleLine()
			})
		})
		if !s.dictionaryExpanded {
			return
		}
		ui.Scroll(c.Key("translate-dictionary-body")).FillWidth().
			Height(dictionaryBodyHeight(t)).AlignItems(ui.Start).Justify(ui.Start).Children(func() {
			ui.Column(c).FillWidth().AlignItems(ui.Start).Children(func() {
				for _, segment := range dictionarySegments(s.dictionary) {
					ui.Text(c, segment).FillWidth().FontSize(t.FontSizeSmall).
						LineHeight(t.LineHeightBody).TextColor(ui.Hex(t.ColorTextSecondary)).
						Selectable().Label(segment)
				}
			})
		})
	})
}

func (a *application) translateResultContent(c *ui.Context, t tokenValues, locale string, s *translateState) {
	text := func(key string) string { return a.text(locale, key) }
	switch s.phase {
	case translateEmpty:
		ui.Text(c, text("TranslateEmpty")).FontSize(t.FontSizeSmall).
			TextColor(ui.Hex(t.ColorTextDisabled)).SingleLine()
	case translateLoading:
		// Busy spinner and label are shown in the result card header.
	case translateStreaming, translateDone:
		ui.Row(c).FillWidth().Gap(t.Space4).AlignItems(ui.Start).Children(func() {
			ui.Text(c, s.output).Grow(1).MinWidth(0).FontSize(t.FontSizeBody).
				LineHeight(t.LineHeightBody).TextColor(ui.Hex(t.ColorText)).Selectable()
			if s.phase == translateStreaming {
				ui.Box(c).Size(t.Space4, t.FontSizeBody*t.LineHeightBody).Shrink(0).
					Background(ui.Hex(t.ColorTextSecondary))
			}
		})
	case translateFailed:
		key := s.errorKey
		if key == "" {
			key = "TranslateServerError"
		}
		ui.Column(c).FillWidth().Gap(t.Space8).Children(func() {
			ui.Row(c).FillWidth().Gap(t.Space8).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icon("triangle-alert")).Size(t.SizeIcon, t.SizeIcon).TextColor(ui.Hex(t.ColorTextSecondary))
				ui.Text(c, text(key)).FontSize(t.FontSizeBody).TextColor(ui.Hex(t.ColorText)).SingleLine()
			})
			a.translateTextButton(c, t, "translate-retry", text("TranslateRetry"), a.submitTranslate)
		})
	case translateNotConfigured:
		ui.Column(c).FillWidth().Gap(t.Space8).Children(func() {
			ui.Text(c, text("TranslateNotConfigured")).FontSize(t.FontSizeBody).
				TextColor(ui.Hex(t.ColorText)).SingleLine()
			a.translateTextButton(c, t, "translate-open-settings", text("TranslateOpenSettings"), a.openTranslateSettings)
		})
	}
}

func (a *application) translateTextButton(c *ui.Context, t tokenValues, key, label string, run func()) {
	button := ui.ButtonBase(c.Key(key)).Height(t.SizeSegmentHeight).PaddingX(t.Space8).
		Radius(t.RadiusControl).FocusRing(true).Label(label).Tooltip(label).OnClick(run)
	button.Children(func() {
		ui.Text(c, label).FontSize(t.FontSizeSmall).TextColor(ui.Hex(t.ColorText)).SingleLine()
	})
}

func (a *application) translateCopyButton(c *ui.Context, t tokenValues, locale string, s *translateState) {
	text := func(key string) string { return a.text(locale, key) }
	usable := (s.phase == translateStreaming || s.phase == translateDone) && strings.TrimSpace(s.output) != ""
	now := c.Now()
	copied := !s.copiedUntil.IsZero() && now.Before(s.copiedUntil)
	if copied {
		c.After(s.copiedUntil.Sub(now))
	}
	glyph, label := "copy", text("TranslateCopy")
	if copied {
		glyph, label = "check", text("TranslateCopied")
	}
	button := ui.ButtonBase(c.Key("translate-copy")).Size(t.SizeIconButton, t.SizeIconButton).
		Shrink(0).Radius(t.RadiusControl).FocusRing(true).Label(label).Tooltip(label)
	if usable {
		button = button.OnClick(a.copyTranslateResult)
		if button.Hovered() {
			button.Background(ui.Hex(t.ColorControlHover))
		}
	} else {
		button = button.Disabled(true).Opacity(t.OpacityDisabled)
	}
	button.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, icon(glyph)).Size(t.SizeIconSmall, t.SizeIconSmall).TextColor(ui.Hex(t.ColorTextSecondary))
		})
	})
}

// translateSpeakButton reads the source text. While speaking it becomes a
// loader and a second click stops the utterance; a failed engine explains
// itself with the failure tooltip, never with an alert box.
func (a *application) translateSpeakButton(c *ui.Context, t tokenValues, locale string, s *translateState) {
	text := func(key string) string { return a.text(locale, key) }
	glyph, label := "volume-2", text("TranslateSpeak")
	switch {
	case s.speaking:
		glyph, label = "loader-circle", text("TranslateSpeakStop")
	case s.speakFailed:
		label = text("TranslateSpeakFailed")
	}
	usable := strings.TrimSpace(s.input) != "" && s.phase != translateEmpty && s.phase != translateLoading
	button := ui.ButtonBase(c.Key("translate-speak")).Size(t.SizeIconButton, t.SizeIconButton).
		Shrink(0).Radius(t.RadiusControl).FocusRing(true).Label(label).Tooltip(label)
	if usable || s.speaking {
		button = button.OnClick(a.speakTranslateSource)
		if button.Hovered() {
			button.Background(ui.Hex(t.ColorControlHover))
		}
	} else {
		button = button.Disabled(true).Opacity(t.OpacityDisabled)
	}
	button.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, icon(glyph)).Size(t.SizeIconSmall, t.SizeIconSmall).
				TextColor(ui.Hex(t.ColorTextSecondary))
		})
	})
}

// translateCopyExpired drops a stale copy marker without needing a timer:
// the view asks for a frame while the marker is visible and clears it later.
func (a *application) translateCopyExpired(now time.Time) bool {
	s := a.translate
	if s == nil || s.copiedUntil.IsZero() {
		return false
	}
	return !now.Before(s.copiedUntil)
}
