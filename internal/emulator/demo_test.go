package emulator

import (
	"image"
	"testing"

	"github.com/fogleman/nes/nes"
)

func TestDemoRendersMovesAndGeneratesAudio(t *testing.T) {
	m, err := NewMachine(DemoROM())
	if err != nil {
		t.Fatal(err)
	}
	var buttons [8]bool
	if err := m.Advance(8, buttons); err != nil {
		t.Fatal(err)
	}
	x0 := roverLeft(m.Frame())
	if x0 < 0 {
		t.Fatal("demo rover was not rendered")
	}

	samples := make(chan float32, 12000)
	m.SetAudio(48000, samples)
	buttons[nes.ButtonRight] = true
	buttons[nes.ButtonA] = true
	if err := m.Advance(12, buttons); err != nil {
		t.Fatal(err)
	}
	if x1 := roverLeft(m.Frame()); x1 <= x0+5 {
		t.Fatalf("D-pad Right moved rover from x=%d to x=%d", x0, x1)
	}
	close(samples)
	for sample := range samples {
		if sample > 0.002 || sample < -0.002 {
			return
		}
	}
	t.Fatal("A button did not generate pulse samples")
}

func roverLeft(frame *image.RGBA) int {
	roverColor := nes.Palette[0x36]
	for x := 0; x < frame.Rect.Dx(); x++ {
		for y := 0; y < frame.Rect.Dy(); y++ {
			if frame.RGBAAt(x, y) == roverColor {
				return x
			}
		}
	}
	return -1
}
