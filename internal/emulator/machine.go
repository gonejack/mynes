package emulator

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"

	"github.com/fogleman/nes/nes"
)

const (
	Width  = 256
	Height = 240
)

type Machine struct {
	console  *nes.Console
	rom      *ROM
	savePath string
	saved    []byte
}

func NewMachine(rom *ROM) (*Machine, error) {
	m := &Machine{rom: rom}
	c, err := powerOn(rom)
	if err != nil {
		return nil, err
	}
	m.console = c
	if rom.battery {
		config, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		m.savePath = filepath.Join(config, "mynes", "saves", fmt.Sprintf("%x.sav", rom.hash))
		if err := m.loadBattery(); err != nil {
			return nil, fmt.Errorf("读取卡带存档失败：%w", err)
		}
		m.saved = bytes.Clone(c.Cartridge.SRAM)
	}
	return m, nil
}

func powerOn(rom *ROM) (*nes.Console, error) {
	mirror := byte(nes.MirrorHorizontal)
	if rom.vertical {
		mirror = nes.MirrorVertical
	}
	if rom.Mapper == 7 {
		mirror = nes.MirrorSingle0
	}
	chr := bytes.Clone(rom.chr)
	if len(chr) == 0 {
		chr = make([]byte, chrBankSize)
	}
	cart := nes.NewCartridge(bytes.Clone(rom.prg), chr, rom.Mapper, mirror, 0)
	if rom.battery {
		cart.Battery = 1
	}
	copy(cart.SRAM[0x1000:], rom.trainer)

	console := &nes.Console{
		Cartridge:   cart,
		Controller1: nes.NewController(),
		Controller2: nes.NewController(),
		RAM:         make([]byte, 0x800),
	}
	mapper, err := nes.NewMapper(console)
	if err != nil {
		return nil, err
	}
	console.Mapper = &cartridgeMapper{Mapper: mapper, rom: rom}
	console.CPU = nes.NewCPU(console)
	console.APU = nes.NewAPU(console)
	console.PPU = nes.NewPPU(console)
	return console, nil
}

// cartridgeMapper keeps writes to ROM and out-of-range bank selects on
// cartridges with fewer address lines consistent with the physical hardware.
type cartridgeMapper struct {
	nes.Mapper
	rom *ROM
}

func (m *cartridgeMapper) Write(address uint16, value byte) {
	if address < 0x2000 && len(m.rom.chr) != 0 {
		return
	}
	if address >= 0x8000 {
		switch m.rom.Mapper {
		case 0:
			return
		case 3:
			value = (value & 3) % byte(max(len(m.rom.chr)/chrBankSize, 1))
		case 7:
			value = (value & 0x10) | (value&7)%byte(len(m.rom.prg)/(2*prgBankSize))
		}
	}
	m.Mapper.Write(address, value)
}

func (m *Machine) Restart() error {
	console, err := powerOn(m.rom)
	if err != nil {
		return err
	}
	if m.rom.battery {
		copy(console.Cartridge.SRAM, m.console.Cartridge.SRAM)
	}
	m.console = console
	return nil
}

func (m *Machine) SetAudio(rate int, samples chan float32) {
	if rate != 0 {
		m.console.SetAudioSampleRate(float64(rate))
	}
	m.console.SetAudioChannel(samples)
}

func (m *Machine) Advance(frames int, buttons [8]bool) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("卡带运行异常：%v", value)
		}
	}()
	m.console.SetButtons1(buttons)
	for range frames {
		m.console.StepFrame()
	}
	return nil
}

func (m *Machine) Frame() *image.RGBA { return m.console.Buffer() }

func (m *Machine) loadBattery() error {
	f, err := os.Open(m.savePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	sram := m.console.Cartridge.SRAM
	data, err := io.ReadAll(io.LimitReader(f, int64(len(sram)+1)))
	if err != nil {
		return err
	}
	if len(data) != len(sram) {
		return fmt.Errorf("存档长度为 %d 字节，预期 %d 字节", len(data), len(sram))
	}
	copy(sram, data)
	return nil
}

func (m *Machine) SaveBattery() error {
	sram := m.console.Cartridge.SRAM
	if m.savePath == "" || bytes.Equal(sram, m.saved) {
		return nil
	}
	dir := filepath.Dir(m.savePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(sram)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), m.savePath); err != nil {
		return err
	}
	copy(m.saved, sram)
	return nil
}
