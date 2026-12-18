package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type glyph uint8

const (
	glyphPad glyph = iota
	glyphCartridge
	glyphFolder
	glyphScreen
	glyphPlay
	glyphPause
	glyphReset
	glyphVolume
	glyphMute
	glyphFullscreen
	glyphExit
	glyphClose
)

func icon(mark glyph, size float32, color style.Color) {
	ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		u := min(r.W, r.H) / 24
		x, y := r.X+(r.W-u*24)/2, r.Y+(r.H-u*24)/2
		rect := func(a, b, w, h float32) ui.Rect {
			return ui.Rect{X: x + a*u, Y: y + b*u, W: w * u, H: h * u}
		}
		line := func(a, b, c, d float32) {
			p.Line(x+a*u, y+b*u, x+c*u, y+d*u, 1.65*u, color)
		}
		box := func(a, b, w, h, corner float32) {
			p.Border(rect(a, b, w, h), color, 1.65*u, corner*u)
		}
		fill := func(a, b, w, h, corner float32) {
			p.Fill(rect(a, b, w, h), color, corner*u)
		}
		switch mark {
		case glyphPad:
			box(1.5, 5.5, 21, 13, 5)
			line(5, 12, 11, 12)
			line(8, 9, 8, 15)
			fill(14, 12.5, 2.7, 2.7, 1.35)
			fill(17.4, 9.2, 2.7, 2.7, 1.35)
		case glyphCartridge:
			box(4, 2.5, 16, 19, 2.5)
			box(7.5, 5.5, 9, 7.5, 1.4)
			line(8, 17.6, 16, 17.6)
			line(9, 9.3, 15, 9.3)
		case glyphFolder:
			var path ui.Path
			path.MoveTo(x+2.5*u, y+18.8*u).LineTo(x+2.5*u, y+5.5*u).
				LineTo(x+9.5*u, y+5.5*u).LineTo(x+12*u, y+8*u).LineTo(x+21.5*u, y+8*u).
				LineTo(x+21.5*u, y+18.8*u).Close()
			p.StrokePath(&path, 1.65*u, color)
		case glyphScreen:
			box(2.5, 4, 19, 13, 2.5)
			line(12, 17, 12, 21)
			line(7, 21, 17, 21)
		case glyphPlay:
			var path ui.Path
			path.MoveTo(x+8*u, y+4.5*u).LineTo(x+19*u, y+12*u).LineTo(x+8*u, y+19.5*u).Close()
			p.FillPath(&path, color)
		case glyphPause:
			fill(7, 5, 3.4, 14, 1.1)
			fill(13.6, 5, 3.4, 14, 1.1)
		case glyphReset:
			var path ui.Path
			path.MoveTo(x+4*u, y+10*u).
				QuadTo(x+9*u, y-1*u, x+18*u, y+5*u).
				QuadTo(x+26*u, y+13*u, x+17*u, y+20*u).
				QuadTo(x+11*u, y+23*u, x+6*u, y+17*u)
			p.StrokePath(&path, 1.65*u, color)
			line(3, 5, 4, 11)
			line(4, 11, 10, 10)
		case glyphVolume, glyphMute:
			var path ui.Path
			path.MoveTo(x+2*u, y+9*u).LineTo(x+6*u, y+9*u).LineTo(x+11*u, y+5*u).
				LineTo(x+11*u, y+19*u).LineTo(x+6*u, y+15*u).LineTo(x+2*u, y+15*u).Close()
			p.StrokePath(&path, 1.65*u, color)
			if mark == glyphMute {
				line(15, 9, 21, 15)
				line(21, 9, 15, 15)
			} else {
				var wave ui.Path
				wave.MoveTo(x+14.5*u, y+8.5*u).QuadTo(x+19*u, y+12*u, x+14.5*u, y+15.5*u)
				wave.MoveTo(x+17.5*u, y+5*u).QuadTo(x+25*u, y+12*u, x+17.5*u, y+19*u)
				p.StrokePath(&wave, 1.5*u, color)
			}
		case glyphFullscreen, glyphExit:
			for _, corner := range [][2]float32{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
				dx, dy := corner[0], corner[1]
				px, py, offset := 12-8*dx, 12-8*dy, float32(5)
				if mark == glyphExit {
					px, py, offset = 12-3*dx, 12-3*dy, -5
				}
				line(px, py, px+offset*dx, py)
				line(px, py, px, py+offset*dy)
			}
		case glyphClose:
			line(6, 6, 18, 18)
			line(18, 6, 6, 18)
		}
	})
}

func drawStandby(p *ui.Painter, r ui.Rect) {
	p.FillGradient(r, ui.LinearGradient{
		From: style.Hex("#141327"), To: style.Hex("#0c0e18"), Angle: 143,
	}, 13)
	grid := style.RGBA(157, 134, 224, 0.095)
	for x := r.X + 16; x < r.X+r.W; x += 24 {
		p.Line(x, r.Y, x, r.Y+r.H, 1, grid)
	}
	for y := r.Y + 16; y < r.Y+r.H; y += 24 {
		p.Line(r.X, y, r.X+r.W, y, 1, grid)
	}
	p.FillGradient(r, ui.LinearGradient{
		From: style.RGBA(107, 65, 193, 0.16), To: style.RGBA(17, 15, 29, 0),
	}, 13)

	corner := style.RGBA(187, 170, 255, 0.52)
	for _, dir := range [][2]float32{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		dx, dy := dir[0], dir[1]
		x := r.X + r.W/2 - (r.W/2-21)*dx
		y := r.Y + r.H/2 - (r.H/2-21)*dy
		p.Line(x, y, x+15*dx, y, 1.2, corner)
		p.Line(x, y, x, y+15*dy, 1.2, corner)
	}
}
