package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mynes/internal/emulator"
)

const (
	// The NTSC pixel width is 8/7 of its height. Fit all 256×240 active pixels.
	ntscPictureAspect = float32(emulator.Width) * 8 / (7 * emulator.Height)
	televisionRim     = 7
	televisionSideMin = 48
)

var (
	televisionCabinet = style.Of(
		style.Radius(tileRadius-tileInset), style.Padding(8),
		style.BorderWidth(1), style.BorderColor(raisedEdge),
		ui.GradientFill(ui.LinearGradient{
			From: raisedFrom.Mix(outline, 0.22), To: raisedTo.Mix(outline, 0.85), Angle: 180,
		}),
		style.Shadow(controlContact, controlAmbient, panelRim),
	)
	televisionBezel = style.Of(
		style.Radius(13), style.Padding(televisionRim-1),
		style.BorderWidth(1), style.BorderColor(substrate),
		ui.GradientFill(ui.LinearGradient{
			From: playerWell.Mix(paper, 0.17), To: playerWell, Angle: 180,
		}),
		style.Shadow(controlContact, controlAmbient, style.BoxShadow{Y: 1, Color: paper.Alpha(0.22), Inset: true}),
	)
	speakerSlot = style.LightDark(style.Hex("#8e857a"), playerWell)
)

func fitNESPicture(width, height float32) ui.Size {
	height = max(0, min(height, width/ntscPictureAspect))
	return ui.Size{Width: height * ntscPictureAspect, Height: height}
}

type televisionLayout struct {
	bezel, speaker, controls ui.Element
	framed                   bool
}

func (*televisionLayout) ContentSize() (width, height float32) { return 0, 0 }

func (l *televisionLayout) Place(width, height float32) {
	var rim, side float32
	if l.framed {
		rim, side = televisionRim, televisionSideMin
	}
	picture := fitNESPicture(width-2*(rim+side), height-2*rim)
	w, h := picture.Width+2*rim, picture.Height+2*rim
	left, top := (width-w)/2, (height-h)/2
	l.bezel.Place(left, top, w, h)
	if l.framed {
		l.speaker.Place(0, 0, left, height)
		l.controls.Place(left+w, 0, left, height)
	}
}

func (a *player) televisionDisplay(full bool) {
	layout := &televisionLayout{framed: !full}
	ui.Box().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Placer(layout).Children(func() {
		if !full {
			layout.speaker = ui.Box().Draw(drawTelevisionSpeaker)
		}
		layout.bezel = ui.Box()
		if !full {
			layout.bezel.Style(televisionBezel)
		}
		layout.bezel.Children(a.televisionPicture)
		if !full {
			layout.controls = a.televisionControls()
		}
	})
}

func (a *player) televisionPicture() {
	ui.Box().Style(
		style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip),
		style.Background(canvas), style.Align(style.Center), style.Justify(style.Center),
	).Children(func() {
		ui.Show(func() bool { return a.rom.Get() != nil }, func() {
			ui.Image(a.bitmap).Fit(ui.FillBox).
				Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(substrate)).
				Label("NES 视频输出").OnClick(func() { a.screen.Focus() })
			ui.Show(func() bool { return !a.running.Get() && !a.fault.Get() }, func() {
				ui.Box().Style(
					style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Left(0), style.Right(0),
					style.Background(ink.Alpha(0.55)), style.Align(style.Center), style.Justify(style.Center),
				).Children(func() {
					button("继续游戏", glyphPlay, raisedButton, true, a.resume)
				})
			})
		}, a.emptyScreen)
	})
}

func (a *player) televisionControls() ui.Element {
	return ui.Column().Style(
		style.Align(style.Center), style.Justify(style.Center), style.Gap(14),
	).Children(func() {
		ui.Box().Style(
			recessedWell, style.Width(16), style.Height(16), style.Radius(8),
			style.Align(style.Center), style.Justify(style.Center),
		).Children(func() {
			ui.Box().Style(
				style.Width(8), style.Height(8), style.Radius(4),
				style.Background(func() style.Color {
					switch {
					case a.running.Get():
						return green
					case a.fault.Get():
						return red
					default:
						return speakerSlot
					}
				}),
				style.Shadow(style.BoxShadow{Y: 1, Color: paper.Alpha(0.28), Inset: true}),
			)
		})
		ui.Box().Style(
			recessedWell, style.Width(46), style.Height(46), style.Radius(23),
			style.Align(style.Center), style.Justify(style.Center),
		).Children(func() {
			ui.Show(func() bool { return a.volume.Get() > 0 }, func() {
				button("静音", glyphVolume, raisedButton, false, a.toggleMute)
			}, func() {
				button("取消静音", glyphMute, raisedButton, false, a.toggleMute)
			})
		})
		ui.Box().Style(style.Width(style.Fill), style.Height(84)).Draw(drawTelevisionSpeaker)
	})
}

func drawTelevisionSpeaker(p *ui.Painter, r ui.Rect) {
	const pitch = 9
	width := min(68, r.W-10)
	count := min(18, int((r.H-18)/pitch))
	if width < 14 || count < 1 {
		return
	}
	height := float32(count*pitch + 12)
	center := r.Center()
	grille := ui.Rect{X: center.X - width/2, Y: center.Y - height/2, W: width, H: height}
	p.Fill(grille, wellFace, 10)
	p.InsetShadow(grille, 10, 0, 1, 2, 0, wellShadow)
	for i := range count {
		slot := ui.Rect{X: grille.X + 6, Y: grille.Y + 9 + float32(i*pitch), W: width - 12, H: 3}
		highlight := slot
		highlight.Y++
		p.Fill(highlight, panelHighlight, 1.5)
		p.Fill(slot, speakerSlot, 1.5)
	}
}
