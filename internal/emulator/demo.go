package emulator

import (
	"encoding/binary"
	"fmt"
)

// DemoROM builds an original NROM diagnostic. The rover is a real NES
// sprite, driven by the controller register and drawn with OAM DMA.
func DemoROM() *ROM {
	data := make([]byte, headerSize+prgBankSize+chrBankSize)
	copy(data, "NES\x1a")
	data[4], data[5] = 1, 1
	prg := data[headerSize : headerSize+prgBankSize]
	chr := data[headerSize+prgBankSize:]
	drawDemo(chr, prg[0x800:0xC00])
	writeDemoProgram(prg)

	rom, err := parseROM(data)
	if err != nil {
		panic(err)
	}
	rom.Name = "轨道漫游"
	return rom
}

func drawDemo(chr, nameTable []byte) {
	rover := [16]string{
		"       ++       ",
		"      +##+      ",
		"      ####      ",
		"     ##oo##     ",
		"     #oooo#     ",
		"    ##oooo##    ",
		"   ###oooo###   ",
		"  +##########+  ",
		" +############+ ",
		"++++########++++",
		"   +########+   ",
		"    ++#++#++    ",
		"      o  o      ",
		"      +  +      ",
		"       ++       ",
		"                ",
	}
	for ty := range 2 {
		for tx := range 2 {
			tile := demoTile(func(x, y int) byte {
				switch rover[ty*8+y][tx*8+x] {
				case '+':
					return 1
				case '#':
					return 2
				case 'o':
					return 3
				default:
					return 0
				}
			})
			copy(chr[(1+ty*2+tx)*16:], tile[:])
		}
	}

	var sky [Height][Width]byte
	for _, star := range [][2]int{
		{11, 19}, {24, 61}, {31, 33}, {44, 99}, {55, 14}, {63, 59},
		{77, 24}, {89, 72}, {101, 12}, {109, 42}, {123, 88}, {131, 62},
		{150, 32}, {155, 111}, {169, 15}, {190, 22}, {213, 41}, {231, 71},
		{246, 31}, {232, 114}, {14, 111}, {65, 94}, {118, 116},
	} {
		x, y := star[0], star[1]
		sky[y][x] = 3
		if x%3 == 0 {
			sky[y-1][x], sky[y+1][x] = 2, 2
			sky[y][x-1], sky[y][x+1] = 2, 2
		}
	}

	for y := 30; y < 95; y++ {
		for x := 159; x < 224; x++ {
			dx, dy := x-191, y-62
			if dx*dx+dy*dy <= 30*30 {
				sky[y][x] = 3
				if y > 63 && y%7 < 2 {
					sky[y][x] = 2
				}
				if y > 80 && y%3 == 0 {
					sky[y][x] = 0
				}
			}
		}
	}

	for x := range Width {
		// Two stepped ridges, followed by a dark foreground.
		far := 171 - max(demoPeak(x, 45, 53, 61), demoPeak(x, 153, 87, 48), demoPeak(x, 242, 45, 43))
		near := 192 - max(demoPeak(x, 0, 66, 32), demoPeak(x, 104, 73, 60), demoPeak(x, 219, 66, 38))
		for y := far; y < Height; y++ {
			sky[y][x] = 1
			if y < far+4 || y >= near && y < near+4 {
				sky[y][x] = 2
			} else if y >= near && x%24 < 9 && y%11 == 0 {
				sky[y][x] = 2
			}
		}
		ground := 204 + (x/32)%3*4
		for y := ground; y < Height; y++ {
			sky[y][x] = 0
			if (y == ground || y == 225 || y == 232) && (x+y)%32 < 23 {
				sky[y][x] = 1
			}
		}
	}

	tiles := map[[16]byte]byte{{}: 0}
	next := 5
	for y := range 30 {
		for x := range 32 {
			tile := demoTile(func(tx, ty int) byte { return sky[y*8+ty][x*8+tx] })
			id, ok := tiles[tile]
			if !ok {
				if next >= 256 {
					panic("demo pattern table is full")
				}
				id = byte(next)
				next++
				copy(chr[int(id)*16:], tile[:])
				tiles[tile] = id
			}
			nameTable[y*32+x] = id
		}
	}
}

func demoPeak(x, center, width, height int) int {
	distance := max(x-center, center-x)
	return max(0, height-distance*height/width) / 4 * 4
}

func demoTile(pixel func(x, y int) byte) (tile [16]byte) {
	for y := range 8 {
		for x := range 8 {
			v := pixel(x, y)
			tile[y] |= (v & 1) << (7 - x)
			tile[y+8] |= (v >> 1) << (7 - x)
		}
	}
	return tile
}

func writeDemoProgram(prg []byte) {
	const origin = 0x8000
	const paletteAddress = 0x8400
	const nameTableAddress = 0x8800
	var program []byte
	marks := make(map[string]int)
	mark := func(name string) { marks[name] = len(program) }
	emit := func(code ...byte) { program = append(program, code...) }
	branchBack := func(op byte, label string) {
		offset := marks[label] - len(program) - 2
		if offset < -128 || offset > 127 {
			panic(fmt.Sprintf("demo branch to %s is out of range", label))
		}
		emit(op, byte(int8(offset)))
	}
	lda := func(value byte) { emit(0xA9, value) }
	sta := func(address uint16) { emit(0x8D, byte(address), byte(address>>8)) }
	set := func(address uint16, value byte) {
		lda(value)
		sta(address)
	}
	ppuAddress := func(address uint16) {
		set(0x2006, byte(address>>8))
		set(0x2006, byte(address))
	}

	emit(0x78, 0xD8, 0xA2, 0xFF, 0x9A, 0xE8) // SEI, CLD, LDX #$FF, TXS, INX
	for _, register := range []uint16{0x2000, 0x2001, 0x4010, 0x4015} {
		emit(0x8E, byte(register), byte(register>>8)) // STX
	}
	for _, label := range []string{"warmup1", "warmup2"} {
		mark(label)
		emit(0x2C, 0x02, 0x20)  // BIT PPUSTATUS
		branchBack(0x10, label) // BPL
	}

	ppuAddress(0x3F00)
	mark("palette")
	emit(0xBD, byte(paletteAddress&0xff), byte(paletteAddress>>8))
	sta(0x2007)
	emit(0xE8, 0xE0, 32) // INX, CPX #32
	branchBack(0xD0, "palette")

	ppuAddress(0x2000)
	emit(0xA2, 0) // LDX #0
	for page := range 4 {
		label := fmt.Sprintf("name%d", page)
		address := nameTableAddress + page*256
		mark(label)
		emit(0xBD, byte(address), byte(address>>8)) // LDA nametable page,X
		sta(0x2007)
		emit(0xE8)
		branchBack(0xD0, label)
	}

	lda(0xFF)
	mark("hideSprites")
	emit(0x9D, 0x00, 0x02, 0xE8) // STA $0200,X, INX
	branchBack(0xD0, "hideSprites")
	for i := range 4 {
		set(0x0201+uint16(i*4), byte(i+1))
		set(0x0202+uint16(i*4), 0)
	}
	set(0, 120) // Rover X and Y in zero page.
	set(1, 139)
	set(0x2005, 0)
	set(0x2005, 0)
	set(0x2001, 0x1E) // Background and sprites, including leftmost pixels.

	mark("frame")
	emit(0x2C, 0x02, 0x20)
	branchBack(0x10, "frame")
	set(0x4016, 1)
	set(0x4016, 0)
	emit(0xA2, 8) // Strobe and read all eight buttons, A in bit 7.
	mark("pad")
	emit(0xAD, 0x16, 0x40, 0x4A, 0x26, 2, 0xCA) // LDA $4016, LSR, ROL $02, DEX
	branchBack(0xD0, "pad")

	for _, dir := range [...]struct{ mask, pos, bound, op byte }{
		{8, 1, 1, 0xC6}, {4, 1, 222, 0xE6}, {2, 0, 1, 0xC6}, {1, 0, 240, 0xE6},
	} {
		emit(0xA5, 2, 0x29, dir.mask, 0xF0, 8) // LDA, AND, BEQ
		emit(0xA5, dir.pos, 0xC9, dir.bound, 0xF0, 2, dir.op, dir.pos)
	}

	set(0x4015, 0)
	emit(0xA5, 2, 0x29, 0x80, 0xF0, 20) // A fires the pulse channel.
	set(0x4015, 1)
	set(0x4000, 0xB7)
	set(0x4002, 0xFD)
	set(0x4003, 0)

	emit(0xA5, 1)
	sta(0x0200)
	sta(0x0204)
	emit(0x18, 0x69, 8)
	sta(0x0208)
	sta(0x020C)
	emit(0xA5, 0)
	sta(0x0203)
	sta(0x020B)
	emit(0x18, 0x69, 8)
	sta(0x0207)
	sta(0x020F)
	set(0x2003, 0)
	set(0x4014, 2)
	frame := origin + marks["frame"]
	emit(0x4C, byte(frame), byte(frame>>8))

	copy(prg, program)
	copy(prg[paletteAddress-origin:], []byte{
		0x0F, 0x02, 0x13, 0x2C, 0x0F, 0x02, 0x13, 0x2C,
		0x0F, 0x02, 0x13, 0x2C, 0x0F, 0x02, 0x13, 0x2C,
		0x0F, 0x24, 0x36, 0x2C, 0x0F, 0x24, 0x36, 0x2C,
		0x0F, 0x24, 0x36, 0x2C, 0x0F, 0x24, 0x36, 0x2C,
	})
	for _, vector := range []int{0x3FFA, 0x3FFC, 0x3FFE} {
		binary.LittleEndian.PutUint16(prg[vector:], origin)
	}
}
