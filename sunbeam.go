package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sunbeam tokens for the MyGo v1 style API.
// Source: https://github.com/AstraFoundry/design/blob/f51f43945ca31cfc706ac87940386c571ce91795/packages/web/tokens/sunbeam.json
const (
	tileRadius = 28
	tileInset  = 8
	pillHeight = 40
	pillRadius = pillHeight / 2
	fontSans   = "IBM Plex Sans"
	fontMono   = "JetBrains Mono"
)

var (
	ink        = style.Hex("#14110f")
	paper      = style.Hex("#faf8f5")
	yellow     = style.Hex("#ffcc00")
	red        = style.Hex("#e03f1f")
	green      = style.Hex("#1f9e5e")
	substrate  = style.Hex("#0a0907")
	playerWell = style.Hex("#161410")

	background = style.LightDark(paper, style.Hex("#090706"))
	foreground = style.LightDark(ink, paper)
	muted      = style.LightDark(style.Hex("#6c6660"), style.Hex("#c0b9af"))
	outline    = style.LightDark(style.Hex("#dfdad3"), style.Hex("#322d29"))
	canvas     = style.LightDark(style.Hex("#f5f3ef"), style.Hex("#110f0d"))
	canvasDot  = style.LightDark(style.Hex("#cec8c0"), style.Hex("#38322e"))

	raisedFrom      = style.LightDark(style.Hex("#ffffff"), style.Hex("#4d4a47"))
	raisedTo        = style.LightDark(style.Hex("#f4f3f1"), style.Hex("#3e3c3a"))
	raisedHover     = raisedTo.Mix(raisedFrom, 0.5)
	raisedPressed   = style.LightDark(style.Hex("#f0efed"), style.Hex("#393735"))
	raisedEdge      = style.LightDark(style.Hex("#14120e14"), style.Hex("#0000006b"))
	raisedHighlight = style.LightDark(style.Hex("#fffffff2"), style.Hex("#ffffff26"))
	raisedContact   = style.LightDark(style.Hex("#14120e0a"), style.Hex("#00000033"))
	raisedAmbient   = style.LightDark(style.Hex("#14120e14"), style.Hex("#00000073"))

	primaryFrom      = style.Hex("#ffd633")
	primaryTo        = style.Hex("#fac000")
	primaryEdge      = style.LightDark(style.Hex("#6e460029"), style.Hex("#00000059"))
	primaryHighlight = style.LightDark(style.Hex("#ffffff80"), style.Hex("#ffffff66"))

	panelFrom      = style.LightDark(style.Hex("#faf9f8"), style.Hex("#3b3938"))
	panelTo        = style.LightDark(style.Hex("#f5f5f3"), style.Hex("#363433"))
	panelEdge      = style.LightDark(style.Hex("#14120e12"), style.Hex("#00000066"))
	panelHighlight = style.LightDark(style.Hex("#ffffffcc"), style.Hex("#ffffff1f"))
	panelContact   = style.LightDark(style.Hex("#14120e0f"), style.Hex("#0000004d"))
	panelAmbient   = style.LightDark(style.Hex("#14120e29"), style.Hex("#00000080"))
	panelLift      = style.LightDark(style.Hex("#14120e24"), style.Hex("#00000073"))

	wellFace   = style.LightDark(style.Hex("#14120e0e"), style.Hex("#ffffff0f"))
	wellShadow = style.LightDark(style.Hex("#14120e0f"), style.Hex("#00000040"))

	sunbeamLight = sunbeamTheme(false)
	sunbeamDark  = sunbeamTheme(true)

	controlContact = style.BoxShadow{Y: 1, Blur: 1, Color: raisedContact}
	controlAmbient = style.BoxShadow{Y: 2, Blur: 6, Spread: -1, Color: raisedAmbient}
	panelRim       = style.BoxShadow{Y: 1, Color: panelHighlight, Inset: true}
	wellInset      = style.BoxShadow{Y: 1, Blur: 2, Color: wellShadow, Inset: true}

	raisedFace = style.Of(
		style.BorderWidth(1), style.BorderColor(raisedEdge),
		ui.GradientFill(ui.LinearGradient{From: raisedFrom, To: raisedTo, Angle: 180}),
		style.Shadow(controlContact, controlAmbient, style.BoxShadow{Y: 1, Color: raisedHighlight, Inset: true}),
	)
	pressedFace = style.Of(
		ui.GradientFill(ui.LinearGradient{From: raisedPressed, To: raisedPressed}),
		style.Shadow(controlContact),
	)
	recessedWell = style.Of(style.Background(wellFace), style.Shadow(wellInset))

	card = style.Of(
		style.Radius(tileRadius), style.BorderWidth(1), style.BorderColor(panelEdge),
		ui.GradientFill(ui.LinearGradient{From: panelFrom, To: panelTo, Angle: 180}),
		style.Shadow(
			style.BoxShadow{Y: 1, Blur: 2, Color: panelContact},
			style.BoxShadow{Y: 4, Blur: 12, Spread: -3, Color: panelAmbient},
			panelRim,
		),
	)
	playerPanel = style.Of(
		card,
		style.Shadow(
			style.BoxShadow{Y: 1, Blur: 2, Color: panelContact},
			style.BoxShadow{Y: 12, Blur: 32, Spread: -8, Color: panelAmbient},
			style.BoxShadow{Y: 32, Blur: 64, Spread: -16, Color: panelLift},
			panelRim,
		),
	)
)

func sunbeamTheme(dark bool) *ui.Theme {
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
	}
	t.Background = t.Resolve(background)
	t.Surface = t.Resolve(raisedTo)
	t.SurfaceHover = t.Resolve(raisedHover)
	t.SurfacePressed = t.Resolve(raisedPressed)
	t.Border = t.Resolve(outline)
	t.Text = t.Resolve(foreground)
	t.TextMuted = t.Resolve(muted)
	t.Accent = yellow
	t.AccentHover = primaryFrom
	t.AccentPressed = primaryTo
	t.AccentText = ink
	t.InactiveAccent = style.Color{}
	t.Danger = red
	t.Success = green
	t.Selection = style.Hex("#ffda47")
	t.Focus = yellow
	t.Radius = 10
	t.Font = fontSans
	return t
}

type buttonFace int

const (
	raisedButton buttonFace = iota
	primaryButton
)

func button(label string, mark glyph, face buttonFace, withLabel bool, onClick func()) ui.Element {
	el := ui.ButtonBase().Label(label).Style(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
		style.Height(pillHeight), style.MinWidth(pillHeight), style.Gap(8),
		style.Radius(pillRadius), style.Cursor(style.CursorPointer), style.NoShrink(true),
	).OnClick(onClick)
	tone := foreground
	switch face {
	case primaryButton:
		tone = ink
		el.Style(
			style.BorderWidth(1), style.BorderColor(primaryEdge),
			ui.GradientFill(ui.LinearGradient{From: primaryFrom, To: primaryTo, Angle: 180}),
			style.Shadow(controlContact, controlAmbient, style.BoxShadow{Y: 1, Color: primaryHighlight, Inset: true}),
			style.Hover(ui.GradientFill(ui.LinearGradient{From: primaryFrom, To: primaryTo.Mix(primaryFrom, 0.5), Angle: 180})),
			style.Pressed(
				ui.GradientFill(ui.LinearGradient{From: primaryTo, To: primaryTo}),
				style.Shadow(controlContact),
			),
		)
	case raisedButton:
		el.Style(
			raisedFace,
			style.Hover(ui.GradientFill(ui.LinearGradient{From: raisedFrom, To: raisedHover, Angle: 180})),
			style.Pressed(pressedFace),
		)
	}
	if withLabel {
		el.Style(style.PaddingX(16))
	} else {
		el.Style(style.Width(pillHeight)).Tooltip(label)
	}
	return el.Children(func() {
		icon(mark, 18, tone)
		if withLabel {
			caption(label, 14, tone).Style(style.FontWeight(style.Medium))
		}
	})
}
