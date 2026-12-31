package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A synthetic plain-text definition with the shape the local dictionary
// returns (head, phonetics, parts of speech, senses, origin). No screenshot
// or assertion depends on the wording of an installed dictionary.
const dictionaryScreenshotDefinition = "serendipity ser·en·dip·i·ty | ˌserənˈdipədē | noun 1 an unexpected but fortunate discovery: a fortunate stroke of serendipity. • a series of small discoveries made by chance. 2 the faculty of making such discoveries. ORIGIN coined in the eighteenth century, after a tale of three princes."

// renderTranslateSettingsScreenshot advances past the theme transition, so a
// dark capture is fully dark before it is saved.
func renderTranslateSettingsScreenshot(a *application, locale string, dark bool) *ui.Tester {
	tester := ui.NewTester(a.view, 720, settingsWindowHeight)
	tester.SetScale(2)
	tester.SetLocale(locale)
	tester.SetDark(dark)
	tester.Frame()
	tester.Advance(700 * time.Millisecond)
	tester.Frame()
	return tester
}

// renderTranslatePanelScreenshot advances virtual time past the theme colour
// transition before the captured frame, so a dark capture is fully dark.
func renderTranslatePanelScreenshot(a *application, locale string, dark bool) *ui.Tester {
	tk := tokens(dark, locale)
	width := int(tk.SizeTranslateWidth)
	height := int(a.translateHeight(tk, a.translate))
	tester := ui.NewTester(a.translateView, width, height)
	tester.SetScale(2)
	tester.SetLocale(locale)
	tester.SetDark(dark)
	tester.Frame()
	tester.Advance(700 * time.Millisecond)
	tester.Frame()
	return tester
}

func saveTranslateEvidence(t *testing.T, dir, name string, img *image.RGBA) {
	t.Helper()
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTranslateToolScreenshots(t *testing.T) {
	dir := os.Getenv("CUBBIX_TRANSLATE_TOOL_EVIDENCE")
	if dir == "" {
		t.Skip("tool window evidence not requested")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"zh-CN", "en"} {
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			for _, state := range []string{"empty", "sentence", "long", "word", "failed", "pinned"} {
				a := translateTestApp(t)
				s := a.ensureTranslateState()
				s.input, s.output, s.phase = "Good tools make everyday work simpler.", "好工具让日常工作更简单。", translateDone
				width, height := 480, 360
				switch state {
				case "empty":
					s.input, s.output, s.phase = "", "", translateEmpty
				case "long":
					width, height = 480, 620
					s.input = strings.Join([]string{
						"Good desktop tools stay out of the way until you need them, and when you open them for a long passage they should make full use of the space you give them.",
						"Instead of trapping long source paragraphs inside a tiny four-line input box or capping the translated output at a fixed pixel height while leaving empty whitespace below, both panels should breathe naturally inside the window.",
						"Actions like reading the source aloud, clearing the input, retranslating, copying the translation, or feeding the translation back into the source field belong right next to the text they act on.",
					}, "\n\n")
					s.output = strings.Join([]string{
						"优秀的桌面工具平时安静隐身，当你需要翻译大段文字并拉高窗口时，它应当充分利用每一寸可用空间。",
						"它不该把长篇原文困在狭小的四行输入框里，也不该把译文截断在固定高度的小框中、任由窗口下半部分大片留白，而应让原文与译文卡片在窗口内自然舒展。",
						"朗读原文、清空输入、重新翻译、复制译文或将译文填回原文核对，这些高频动作都应就近放在对应内容旁，顺手直观。",
					}, "\n\n")
				case "word":
					s.input, s.output, s.dictionary = "serendipity", "机缘巧合；意外发现美好事物的运气", dictionaryScreenshotDefinition
				case "failed":
					s.output, s.phase, s.errorKey = "", translateFailed, "TranslateNetworkError"
				case "pinned":
					s.pinned = true
				}
				tester := ui.NewTester(a.translateView, width, height)
				tester.SetScale(2)
				tester.SetLocale(locale)
				tester.SetDark(dark)
				tester.Frame()
				tester.Advance(700 * time.Millisecond)
				tester.Frame()
				saveTranslateEvidence(t, dir, "translate-tool-"+state+"-"+locale+"-"+mode, tester.Image())
			}
		}
	}
}

// renderSelectionSettingsScreenshot advances well past the theme transition
// so a dark capture is fully dark before it is saved.
func renderSelectionSettingsScreenshot(a *application, locale string, dark bool) *ui.Tester {
	tester := ui.NewTester(a.view, 720, settingsWindowHeight)
	tester.SetScale(2)
	tester.SetLocale(locale)
	tester.SetDark(dark)
	tester.Frame()
	tester.Advance(700 * time.Millisecond)
	tester.Frame()
	return tester
}

// TestTranslateSelectionScreenshots captures the accessibility hint and the
// selection row in both languages and both themes. It is in-memory only: no
// window, no AX call, no permission prompt and no system window is opened.
// CUBBIX_TRANSLATE_SELECTION_EVIDENCE names a directory outside the repo.
func TestTranslateSelectionScreenshots(t *testing.T) {
	dir := os.Getenv("CUBBIX_TRANSLATE_SELECTION_EVIDENCE")
	if dir == "" {
		t.Skip("selection evidence not requested")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"zh-CN", "en"} {
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			suffix := locale + "-" + mode
			panel := translateTestApp(t)
			s := panel.ensureTranslateState()
			s.denied = true
			s.phase = translateEmpty
			saveTranslateEvidence(t, dir, "translate-selection-denied-"+suffix,
				renderTranslatePanelScreenshot(panel, locale, dark).Image())
			for _, trusted := range []bool{false, true} {
				state := "unauthorized"
				if trusted {
					state = "authorized"
				}
				settings := selectionTestApp(t, nil)
				settings.page = settingsTranslate
				settings.translateSelectionTrusted = trusted
				settings.translateKeySaved = true
				tester := renderSelectionSettingsScreenshot(settings, locale, dark)
				saveTranslateEvidence(t, dir, "translate-selection-settings-"+state+"-"+suffix, tester.Image())
				tester.Scroll(650, 350, 0, 1000)
				tester.Advance(700 * time.Millisecond)
				tester.Frame()
				saveTranslateEvidence(t, dir, "translate-selection-settings-scrolled-"+state+"-"+suffix, tester.Image())
			}
		}
	}
}

// TestTranslateScreenshots renders the floating panel and its settings page
// in both languages and both themes. It is an in-memory ui.Tester render: no
// window is created, nothing is activated and no shortcut is registered.
// CUBBIX_TRANSLATE_EVIDENCE names an output directory outside the repository;
// without it the test does nothing.
func TestTranslateScreenshots(t *testing.T) {
	dir := os.Getenv("CUBBIX_TRANSLATE_EVIDENCE")
	if dir == "" {
		t.Skip("translation evidence not requested")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"zh-CN", "en"} {
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			suffix := locale + "-" + mode
			// Settings page with a saved key and a fetched model list.
			a := translateTestApp(t)
			a.page = settingsTranslate
			a.translateKeySaved = true
			a.translateModelList = []string{"group/one", "provider/two"}
			tt := renderTranslateSettingsScreenshot(a, locale, dark)
			saveTranslateEvidence(t, dir, fmt.Sprintf("translate-settings-%s", suffix), tt.Image())
			// The connection test is a worded button, with its result beside
			// it. Captured separately so the result is visible too.
			c := translateTestApp(t)
			c.page = settingsTranslate
			c.translateKeySaved = true
			c.config.TranslateBaseURL, c.config.TranslateModel = "https://example.test/v1", "group/one"
			c.translateBaseURLDraft, c.translateModelDraft = "https://example.test/v1", "group/one"
			c.translateTestKey = "TranslateTestOK"
			c.translateTestUntil = time.Now().Add(time.Minute)
			tested := renderTranslateSettingsScreenshot(c, locale, dark)
			saveTranslateEvidence(t, dir, fmt.Sprintf("translate-settings-tested-%s", suffix), tested.Image())
			// The floating panel in its finished state.
			b := translateTestApp(t)
			s := b.ensureTranslateState()
			s.input = "Hello, world"
			s.output = "你好，世界"
			if locale == "en" {
				s.output = "Hello, world — translated"
			}
			s.phase = translateDone
			saveTranslateEvidence(t, dir, fmt.Sprintf("translate-panel-%s", suffix),
				renderTranslatePanelScreenshot(b, locale, dark).Image())
		}
	}
}

// TestTranslateDictionaryScreenshots captures the three word states in both
// languages and both themes. CUBBIX_TRANSLATE_DICT_EVIDENCE points at a
// directory outside the repository; without it the test does nothing.
func TestTranslateDictionaryScreenshots(t *testing.T) {
	dir := os.Getenv("CUBBIX_TRANSLATE_DICT_EVIDENCE")
	if dir == "" {
		t.Skip("dictionary evidence not requested")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"zh-CN", "en"} {
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			suffix := locale + "-" + mode
			for _, state := range []struct {
				name     string
				failed   bool
				expanded bool
			}{
				{"expanded", false, true},
				{"collapsed", false, false},
				{"failed", true, true},
				{"capped", false, true},
			} {
				a := translateTestApp(t)
				s := a.ensureTranslateState()
				s.input = "serendipity"
				s.dictionary = dictionaryScreenshotDefinition
				s.dictionaryExpanded = state.expanded
				if state.failed {
					s.phase, s.errorKey, s.output = translateFailed, "TranslateNetworkError", ""
				} else {
					s.phase = translateDone
					s.output = "机缘巧合；意外发现美好事物的运气"
					if locale == "en" {
						s.output = "a fortunate discovery made by chance"
					}
				}
				if state.name == "capped" {
					s.output = strings.Repeat(s.output+"\n", 100)
				}
				name := fmt.Sprintf("translate-word-%s-%s", state.name, suffix)
				tester := renderTranslatePanelScreenshot(a, locale, dark)
				saveTranslateEvidence(t, dir, name, tester.Image())
				if state.name == "capped" {
					header, ok := tester.Find(a.text(locale, "TranslateDictionary"))
					if !ok {
						t.Fatal("dictionary header missing")
					}
					tester.Scroll(header.X+header.W/2, header.Y+header.H+8, 0, 10000)
					tester.Frame()
					saveTranslateEvidence(t, dir, fmt.Sprintf("translate-word-capped-scrolled-%s", suffix), tester.Image())
				}
			}
		}
	}
}
