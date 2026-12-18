package main

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mynes/internal/emulator"
)

var (
	background = style.Hex("#10121b")
	surface    = style.Hex("#181b29")
	inset      = style.Hex("#121521")
	raised     = style.Hex("#222536")
	hover      = style.Hex("#2d3046")
	outline    = style.Hex("#2d3043")
	foreground = style.Hex("#edf0fc")
	muted      = style.Hex("#a4aac4")
	subtle     = style.Hex("#858ba7")
	accent     = style.Hex("#bbaaff")
	accentDark = style.Hex("#22183b")
	mint       = style.Hex("#8be6c9")
	amber      = style.Hex("#f4c791")
	danger     = style.Hex("#f4a3b0")

	card = style.Of(
		style.Background(surface), style.Radius(21),
		style.BorderWidth(1), style.BorderColor(outline),
	)
	iconBox = style.Of(
		style.Width(31), style.Height(31), style.Radius(9),
		style.Background(raised), style.Align(style.Center), style.Justify(style.Center),
		style.NoShrink(true),
	)
)

func (a *player) view() {
	if a.ctx == nil {
		a.ctx = ui.Current()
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

	ui.Themed(ui.DarkTheme()).Style(
		style.Width(style.Fill), style.Height(style.Fill), style.Background(background),
		style.TextColor(foreground), style.Font("Inter"),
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
	ui.Column().Style(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Padding(17, 24, 12), style.Gap(16),
	).Children(func() {
		a.header()
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Gap(16), style.Align(style.Stretch)).Children(func() {
			a.playerCard()
			a.sidebar()
		})
		ui.Show(func() bool { return a.notice.Get() != "" }, a.errorBanner)
		ui.Row().Style(style.Height(21)).Children(func() {
			caption("256 × 240  /  NTSC", 11, subtle).Style(style.Font("IBM Plex Mono"))
			ui.Spacer()
			caption("打开卡带  "+ui.ShortcutText(ui.Cmd, ui.KeyO)+"    ·    重启  "+ui.ShortcutText(ui.Cmd, ui.KeyR), 11, subtle)
		})
	})
}

func (a *player) header() {
	ui.Row().Style(style.Height(56), style.Gap(12), style.NoShrink(true)).Children(func() {
		ui.Box().Style(
			style.Width(44), style.Height(44), style.Radius(14),
			style.Align(style.Center), style.Justify(style.Center), style.Background(accent),
		).Children(func() { icon(glyphPad, 25, accentDark) })
		ui.Column().Style(style.Gap(3)).Children(func() {
			caption("MyNES", 23, foreground).Style(style.FontWeight(style.Bold), style.LetterSpacing(-0.8))
			caption("NES 模拟器", 11, muted)
		})
		ui.Spacer()
		button("打开 ROM", glyphFolder, true, true, a.pickROM).Disabled(a.opening)
	})
}

func (a *player) playerCard() {
	ui.Column().Style(
		card, style.Grow(1), style.MinWidth(0), style.Padding(15), style.Gap(12),
	).Children(func() {
		ui.Row().Style(style.Height(32), style.Gap(9), style.NoShrink(true)).Children(func() {
			ui.Box().Style(iconBox).Children(func() { icon(glyphScreen, 16, accent) })
			caption("游戏画面", 14, foreground).Style(style.FontWeight(style.Semibold))
			ui.Spacer()
			a.status()
		})
		a.gameScreen(false)
		a.toolbar()
	})
}

func (a *player) status() {
	ui.Dynamic(func() {
		label, tone, fill := "待机", muted, raised
		switch {
		case a.fault.Get():
			label, tone, fill = "运行异常", danger, style.Hex("#332430")
		case a.running.Get():
			label, tone, fill = "运行中", mint, style.Hex("#18312f")
		case a.rom.Get() != nil:
			label, tone, fill = "已暂停", amber, style.Hex("#382d29")
		}
		ui.Row().Style(style.Height(25), style.PaddingX(10), style.Gap(6), style.Radius(13), style.Background(fill)).Children(func() {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(tone))
			caption(label, 11, tone).Style(style.FontWeight(style.Medium))
		})
	})
}

func (a *player) gameScreen(full bool) {
	screen := ui.Box().Style(
		style.Grow(1), style.MinHeight(0), style.MinWidth(0), style.Width(style.Fill),
		style.Background(style.Hex("#090a12")), style.Overflow(style.Clip),
		style.Align(style.Center), style.Justify(style.Center),
	)
	if !full {
		screen.Style(style.Radius(14), style.BorderWidth(1), style.BorderColor(style.Hex("#28273d")))
	}
	screen.Ref(&a.screen).Focusable().Label("游戏画面").OnFileDrop(func(paths []string) {
		if len(paths) == 1 {
			a.openPath(paths[0])
		} else if len(paths) > 1 {
			a.notice.Set("请一次拖入一张 NES 卡带")
		}
	}).OnKey(func(event ui.KeyEvent) bool {
		_, gameKey := controllerKeys[event.Key]
		return event.Mods == 0 && gameKey && a.running.Peek()
	}).Children(func() {
		ui.Show(func() bool { return a.rom.Get() != nil }, func() {
			ui.Image(a.bitmap).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(style.Fill)).
				Label("NES 视频输出").OnClick(func() { a.screen.Focus() })
			ui.Show(func() bool { return !a.running.Get() && !a.fault.Get() }, func() {
				ui.Box().Style(
					style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Left(0), style.Right(0),
					style.Background(style.RGBA(9, 10, 18, 0.48)), style.Align(style.Center), style.Justify(style.Center),
				).Children(func() {
					button("继续游戏", glyphPlay, true, true, a.resume)
				})
			})
		}, a.emptyScreen)

		if full {
			ui.Box().Style(style.Position(style.Absolute), style.Top(18), style.Right(18)).Children(func() {
				button("退出全屏", glyphExit, false, false, func() { a.setFullScreen(false) })
			})
		}
	})
}

func (a *player) emptyScreen() {
	ui.Box().Style(
		style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0),
	).Draw(drawStandby)
	ui.Column().Style(style.Align(style.Center), style.Gap(12), style.Padding(16)).Children(func() {
		ui.Box().Style(
			style.Width(76), style.Height(70), style.Radius(21), style.Background(style.Hex("#2d254a")),
			style.BorderWidth(1), style.BorderColor(style.Hex("#5e4d87")),
			style.Align(style.Center), style.Justify(style.Center), style.MarginBottom(4),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 28, Color: style.RGBA(130, 89, 225, 0.25)}),
		).Children(func() { icon(glyphCartridge, 40, accent) })
		caption("插入卡带，开始游戏", 25, foreground).Style(style.FontWeight(style.Semibold))
		caption("选择或拖入 .nes 文件", 13, muted)
		button("试玩内置演示", glyphPlay, false, true, func() { a.insert(emulator.DemoROM()) }).
			Style(style.MarginTop(5))
	})
}

func (a *player) toolbar() {
	noGame := func() bool { return a.rom.Get() == nil }
	ui.Row().Style(style.Height(39), style.Gap(8), style.NoShrink(true)).Children(func() {
		ui.Show(a.running, func() {
			button("暂停", glyphPause, true, false, a.toggleRun)
		}, func() {
			button("播放", glyphPlay, true, false, a.toggleRun).
				Disabled(func() bool { return noGame() || a.fault.Get() })
		})
		button("重启游戏", glyphReset, false, false, a.restart).Disabled(noGame)
		ui.Spacer()
		ui.Show(func() bool { return a.volume.Get() > 0 }, func() {
			button("静音", glyphVolume, false, false, a.toggleMute)
		}, func() {
			button("取消静音", glyphMute, false, false, a.toggleMute)
		})
		var slider ui.Element
		ui.SliderBase(a.volume, 0, 1).Label("音量").
			Style(style.Width(88), style.Height(30), style.Cursor(style.CursorPointer)).
			Ref(&slider).Draw(func(p *ui.Painter, r ui.Rect) {
			left, width := r.X+6, r.W-12
			y := r.Y + r.H/2
			value := float32(a.volume.Peek())
			p.Fill(ui.Rect{X: left, Y: y - 2, W: width, H: 4}, outline, 2)
			p.Fill(ui.Rect{X: left, Y: y - 2, W: width * value, H: 4}, accent, 2)
			p.Fill(ui.Rect{X: left + width*value - 5, Y: y - 5, W: 10, H: 10}, accent, 5)
		})
		ui.Effect(func() {
			a.volume.Get()
			slider.Repaint()
		})
		ui.Box().Style(style.Width(1), style.Height(20), style.Background(outline), style.MarginX(3))
		button("全屏（F11）", glyphFullscreen, false, false, func() { a.setFullScreen(true) }).Disabled(noGame)
	})
}

func (a *player) sidebar() {
	ui.ScrollView().Style(style.Width(277), style.NoShrink(true), style.MinHeight(0), style.Gap(13)).Children(func() {
		ui.Column().Style(card, style.Padding(15), style.Gap(12)).Children(func() {
			cardTitle("当前卡带", glyphCartridge)
			ui.Row().Style(
				style.Background(inset), style.BorderWidth(1), style.BorderColor(outline),
				style.Radius(14), style.Height(67), style.Padding(10), style.Gap(10),
			).Children(func() {
				ui.Box().Style(
					style.Width(39), style.Height(39), style.Radius(11), style.Background(style.Hex("#2c2545")),
					style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
				).Children(func() { icon(glyphCartridge, 22, accent) })
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(5)).Children(func() {
					caption(func() string {
						if rom := a.rom.Get(); rom != nil {
							return rom.Name
						}
						return "尚未载入"
					}, 14, foreground).Style(style.FontWeight(style.Semibold), style.SingleLine(true)).TooltipTruncated()
					caption(func() string {
						if rom := a.rom.Get(); rom != nil && rom.Path == "" {
							return "内置演示"
						}
						return "NES ROM"
					}, 11, subtle)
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

		ui.Column().Style(card, style.Padding(15), style.Gap(10)).Children(func() {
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
		caption(name, 12, muted)
		ui.Spacer()
		for i, label := range caps {
			ui.Box().Style(
				style.Height(25), style.MinWidth(26), style.PaddingX(7), style.Radius(6),
				style.BorderWidth(1), style.BorderColor(outline),
				style.Background(func() style.Color {
					if a.ctx.KeyDown(keys[i]) {
						return style.Hex("#443663")
					}
					return raised
				}),
				style.Align(style.Center), style.Justify(style.Center),
			).Children(func() { caption(label, 11, foreground).Style(style.FontWeight(style.Medium)) })
		}
	})
}

func (a *player) errorBanner() {
	ui.Row().Style(
		style.Radius(11), style.BorderWidth(1), style.BorderColor(style.Hex("#5c3444")),
		style.Background(style.Hex("#2b1d29")), style.Gap(10), style.Padding(6, 10),
	).Children(func() {
		caption(a.notice, 12, danger).Style(style.Grow(1), style.MinWidth(0), style.MaxLines(2)).TooltipTruncated()
		button("关闭提示", glyphClose, false, false, func() { a.notice.Set("") })
	})
}

func cardTitle(text string, mark glyph) {
	ui.Row().Style(style.Height(31), style.Gap(9)).Children(func() {
		ui.Box().Style(iconBox).Children(func() { icon(mark, 16, accent) })
		caption(text, 14, foreground).Style(style.FontWeight(style.Semibold))
	})
}

func metaRow(label string, value func() string) {
	ui.Row().Style(style.Height(14)).Children(func() {
		caption(label, 12, muted)
		ui.Spacer()
		caption(value, 12, foreground).Style(style.Font("IBM Plex Mono"))
	})
}

func caption[V ui.StringValue](text V, size float32, color style.Color) ui.Element {
	return ui.Text(text).Style(style.FontSize(size), style.TextColor(color))
}

func button(label string, mark glyph, primary, withLabel bool, onClick func()) ui.Element {
	fill, tone, highlighted, edge := raised, foreground, hover, outline
	if primary {
		fill, tone, highlighted, edge = accent, accentDark, style.Hex("#d0c2ff"), accent
	}
	el := ui.ButtonBase().Label(label).Style(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
		style.Height(37), style.MinWidth(39), style.PaddingX(10), style.Gap(8),
		style.Radius(10), style.Background(fill), style.BorderWidth(1), style.BorderColor(edge),
		style.Cursor(style.CursorPointer), style.NoShrink(true),
		style.Hover(style.Background(highlighted)),
		style.FocusVisible(style.BorderColor(mint)), style.Disabled(style.Opacity(0.38)),
	).OnClick(onClick)
	if !withLabel {
		el.Tooltip(label)
	}
	el.Children(func() {
		icon(mark, 17, tone)
		if withLabel {
			caption(label, 13, tone).Style(style.FontWeight(style.Semibold))
		}
	})
	return el
}
