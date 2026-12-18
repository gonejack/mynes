package main

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mynes/internal/emulator"
)

func (a *player) view() {
	if a.ctx == nil {
		a.ctx = ui.Current()
		a.ctx.SetThemes(sunbeamLight, sunbeamDark)
		a.ctx.After(0, func() {
			switch {
			case a.pendingPath != "":
				a.openPath(a.pendingPath)
			case a.pendingDemo:
				a.insert(emulator.DemoROM())
			}
			a.pendingPath = ""
			a.pendingDemo = false
		})
	}

	ui.Column().Style(
		style.Width(style.Fill), style.Height(style.Fill), style.Background(background),
		style.TextColor(foreground), style.Font(fontSans),
	).Children(func() {
		ui.Shortcut(ui.Cmd, ui.KeyO, a.pickROM)
		ui.Shortcut(ui.Cmd, ui.KeyR, a.restart)
		ui.Shortcut(0, ui.KeySpace, func() {
			if !a.ctx.ShortcutRepeated() {
				a.toggleRun()
			}
		})
		ui.Shortcut(0, ui.KeyF11, func() {
			if !a.ctx.ShortcutRepeated() {
				a.setFullScreen(!a.fullScreen.Peek())
			}
		})
		ui.Shortcut(0, ui.KeyEscape, func() {
			if a.fullScreen.Peek() {
				a.setFullScreen(false)
			}
		})
		ui.Effect(func() {
			volume := a.volume.Get()
			if a.sound != nil {
				a.sound.SetVolume(volume)
			}
		})
		ui.Show(a.fullScreen, func() { a.gameScreen(true) }, a.workspace)
	})
}
func (a *player) workspace() {
	titleBar := a.ctx.TitleBar()
	ui.Box().DragWindow().Style(
		style.Width(style.Fill), style.NoShrink(true),
		style.Height(func() style.Length {
			bar := titleBar.Get()
			return style.Length(max(windowControlsHeight, bar.Height, bar.Bottom))
		}),
	)
	a.header()
	ui.Column().Style(
		style.Grow(1), style.MinHeight(0), style.Padding(8, windowPadding, 12), style.Gap(16),
	).Children(func() {
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Gap(20), style.Align(style.Stretch)).Children(func() {
			a.playerCard()
			a.sidebar()
		})
		ui.Show(func() bool { return a.notice.Get() != "" }, a.errorBanner)
		ui.Row().Style(style.Height(24)).Children(func() {
			caption("256 × 240  /  NTSC", 12, muted).Style(style.Font(fontMono))
			ui.Spacer()
			caption("打开卡带  "+ui.ShortcutText(ui.Cmd, ui.KeyO)+"    ·    重启  "+ui.ShortcutText(ui.Cmd, ui.KeyR), 12, muted)
		})
	})
}
func (a *player) header() {
	ui.Row().Style(
		style.Height(56), style.PaddingX(windowPadding), style.Gap(12), style.NoShrink(true),
	).Children(func() {
		ui.Box().Style(
			raisedFace,
			style.Width(44), style.Height(44), style.Radius(14),
			style.Align(style.Center), style.Justify(style.Center),
		).Children(func() { icon(glyphPad, 25, foreground) })
		ui.Column().Style(style.Gap(2)).Children(func() {
			caption("MyNES", 28, foreground).Style(style.Font("Fraunces, Iowan Old Style, serif"), style.LetterSpacing(-0.56))
			caption("NES 模拟器", 12, muted)
		})
		ui.Spacer()
		button("打开 ROM", glyphFolder, primaryButton, true, a.pickROM).Disabled(a.opening)
	})
}
func (a *player) playerCard() {
	ui.Column().Style(
		playerPanel, style.Grow(1), style.MinWidth(0), style.Padding(tileInset), style.Gap(8),
	).Children(func() {
		ui.Row().Style(style.Height(40), style.PaddingX(12), style.Gap(8), style.NoShrink(true)).Children(func() {
			icon(glyphScreen, 18, muted)
			caption("游戏画面", 14, foreground).Style(style.FontWeight(style.Medium))
			ui.Spacer()
			a.status()
		})
		a.gameScreen(false)
		a.toolbar()
	})
}
func (a *player) status() {
	ui.Dynamic(func() {
		label, dot := "待机", muted
		switch {
		case a.fault.Get():
			label, dot = "运行异常", red
		case a.running.Get():
			label, dot = "运行中", green
		case a.rom.Get() != nil:
			label = "已暂停"
		}
		ui.Row().Style(raisedFace, style.Height(26), style.PaddingX(10), style.Gap(6), style.Radius(13)).Children(func() {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dot))
			caption(label, 12, foreground)
		})
	})
}
func (a *player) gameScreen(full bool) {
	screen := ui.Box().Style(
		style.Grow(1), style.MinHeight(0), style.MinWidth(0), style.Width(style.Fill),
		style.Overflow(style.Clip),
	)
	if full {
		screen.Style(style.Background(substrate))
	} else {
		screen.Style(televisionCabinet)
	}
	screen.Ref(&a.screen).Focusable().FocusRingOffset(-2).Label("游戏画面").OnFileDrop(func(paths []string) {
		if len(paths) == 1 {
			a.openPath(paths[0])
		} else if len(paths) > 1 {
			a.notice.Set("请一次拖入一张 NES 卡带")
		}
	}).OnKey(func(event ui.KeyEvent) bool {
		_, gameKey := controllerKeys[event.Key]
		return event.Mods == 0 && gameKey && a.running.Peek()
	}).Children(func() {
		a.televisionDisplay(full)
		if full {
			ui.Themed(sunbeamDark).Style(style.Position(style.Absolute), style.Top(16), style.Right(16)).Children(func() {
				button("退出全屏", glyphExit, raisedButton, false, func() { a.setFullScreen(false) })
			})
		}
	})
}
func (a *player) emptyScreen() {
	ui.Box().Style(
		style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0),
	).Draw(drawStandby)
	ui.Column().Style(
		card, style.Radius(24),
		style.Align(style.Center), style.Gap(8), style.Padding(24),
	).Children(func() {
		ui.Box().Style(
			raisedFace, style.Width(56), style.Height(56), style.Radius(18),
			style.Align(style.Center), style.Justify(style.Center), style.MarginBottom(4),
		).Children(func() {
			icon(glyphCartridge, 32, foreground)
		})
		caption("插入卡带，开始游戏", 24, foreground).Style(style.FontWeight(style.Medium))
		caption("选择或拖入 .nes 文件", 14, muted)
		button("试玩内置演示", glyphPlay, raisedButton, true, func() { a.insert(emulator.DemoROM()) }).Style(style.MarginTop(8))
	})
}
func (a *player) toolbar() {
	noGame := func() bool { return a.rom.Get() == nil }
	ui.Row().Style(style.Height(pillHeight), style.Gap(8), style.NoShrink(true)).Children(func() {
		ui.Show(a.running, func() {
			button("暂停", glyphPause, raisedButton, false, a.toggleRun)
		}, func() {
			button("播放", glyphPlay, raisedButton, false, a.toggleRun).Disabled(func() bool { return noGame() || a.fault.Get() })
		})
		button("重启游戏", glyphReset, raisedButton, false, a.restart).Disabled(noGame)
		ui.Spacer()
		var slider ui.Element
		ui.SliderBase(a.volume, 0, 1).Label("音量").
			Style(style.Width(96), style.Height(pillHeight), style.Radius(pillRadius), style.Cursor(style.CursorPointer)).
			Ref(&slider).Draw(func(p *ui.Painter, r ui.Rect) {
			left, width := r.X+8, r.W-16
			y := r.Y + r.H/2
			value := float32(a.volume.Peek())
			track := ui.Rect{X: left, Y: y - 3, W: width, H: 6}
			p.Fill(track, wellFace, 3)
			p.Fill(ui.Rect{X: track.X, Y: track.Y, W: track.W * value, H: track.H}, muted, 3)
			p.InsetShadow(track, 3, 0, 1, 2, 0, wellShadow)

			thumb := ui.Rect{X: left + width*value - 8, Y: y - 8, W: 16, H: 16}
			p.Shadow(thumb, 8, 0, 1, 1, 0, raisedContact)
			p.Shadow(thumb, 8, 0, 2, 6, -1, raisedAmbient)
			p.FillGradient(thumb, ui.LinearGradient{From: raisedFrom, To: raisedTo, Angle: 180}, 8)
			p.Border(thumb, raisedEdge, 1, 8)
			p.InsetShadow(thumb, 8, 0, 1, 0, 0, raisedHighlight)
		})
		ui.Effect(func() {
			a.volume.Get()
			slider.Repaint()
		})
		button("全屏（F11）", glyphFullscreen, raisedButton, false, func() { a.setFullScreen(true) }).Disabled(noGame)
	})
}
func (a *player) sidebar() {
	ui.ScrollView().Style(style.Width(272), style.NoShrink(true), style.MinHeight(0), style.Gap(12)).Children(func() {
		ui.Column().Style(card, style.Padding(16), style.Gap(12)).Children(func() {
			cardTitle("当前卡带", glyphCartridge)
			ui.Row().Style(
				recessedWell, style.Radius(12), style.Height(64), style.Padding(8), style.Gap(10),
			).Children(func() {
				ui.Box().Style(
					raisedFace, style.Width(40), style.Height(40), style.Radius(pillRadius),
					style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
				).Children(func() { icon(glyphCartridge, 22, muted) })
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(5)).Children(func() {
					caption(func() string {
						if rom := a.rom.Get(); rom != nil {
							return rom.Name
						}
						return "尚未载入"
					}, 14, foreground).Style(style.FontWeight(style.Medium), style.SingleLine(true)).TooltipTruncated()
					caption(func() string {
						if rom := a.rom.Get(); rom != nil && rom.Path == "" {
							return "内置演示"
						}
						return "NES ROM"
					}, 12, muted)
				})
			})
			metaRow("格式", func() string {
				if a.rom.Get() != nil {
					return "iNES 1.0"
				}
				return "—"
			})
			metaRow("Mapper", func() string {
				if rom := a.rom.Get(); rom != nil {
					return fmt.Sprint(rom.Mapper)
				}
				return "—"
			})
			metaRow("卡带容量", func() string {
				if rom := a.rom.Get(); rom != nil {
					return fmt.Sprintf("%d KiB", rom.Size/1024)
				}
				return "—"
			})
		})
		ui.Column().Style(card, style.Padding(16), style.Gap(8)).Children(func() {
			cardTitle("键盘手柄", glyphPad)
			a.keyRow("方向", []string{"↑", "↓", "←", "→"}, ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight)
			a.keyRow("A", []string{"Z"}, ui.KeyZ)
			a.keyRow("B", []string{"X"}, ui.KeyX)
			a.keyRow("START", []string{"Enter"}, ui.KeyEnter)
			a.keyRow("SELECT", []string{"Backspace"}, ui.KeyBackspace)
			ui.Box().Style(style.Height(1), style.Background(outline), style.MarginTop(2))
			a.keyRow("播放 / 暂停", []string{"Space"}, ui.KeySpace)
		})
	})
}
func (a *player) keyRow(name string, caps []string, keys ...ui.Key) {
	ui.Row().Style(style.Height(26), style.Gap(4)).Children(func() {
		caption(name, 13, muted)
		ui.Spacer()
		for i, label := range caps {
			ui.Box().Style(
				style.Height(22), style.MinWidth(22), style.PaddingX(6), style.Radius(6),
				style.Dynamic(func() style.Attr {
					if a.ctx.KeyDown(keys[i]) {
						return style.Of(raisedFace, pressedFace)
					}
					return raisedFace
				}),
				style.Align(style.Center), style.Justify(style.Center),
			).Children(func() { caption(label, 12, foreground).Style(style.FontWeight(style.Medium)) })
		}
	})
}
func (a *player) errorBanner() {
	ui.Row().Style(
		card, style.Radius(16), style.Gap(10), style.Padding(6, 10),
	).Children(func() {
		ui.Box().Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(red))
		caption(a.notice, 13, foreground).Style(style.Grow(1), style.MinWidth(0), style.MaxLines(2)).TooltipTruncated()
		button("关闭提示", glyphClose, raisedButton, false, func() { a.notice.Set("") })
	})
}

func cardTitle(text string, mark glyph) {
	ui.Row().Style(style.Height(28), style.Gap(8)).Children(func() {
		icon(mark, 18, muted)
		caption(text, 16, foreground).Style(style.FontWeight(style.Medium))
	})
}
func metaRow(label string, value func() string) {
	ui.Row().Style(style.Height(17)).Children(func() {
		caption(label, 13, muted)
		ui.Spacer()
		caption(value, 13, foreground).Style(style.Font(fontMono))
	})
}
func caption[V ui.StringValue](text V, size float32, color style.Color) ui.Element {
	return ui.Text(text).Style(style.FontSize(size), style.TextColor(color))
}
