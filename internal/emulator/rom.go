package emulator

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	headerSize  = 16
	prgBankSize = 16 * 1024
	chrBankSize = 8 * 1024
	trainerSize = 512
	maxROMSize  = headerSize + trainerSize + 255*(prgBankSize+chrBankSize)
)

// ROM holds the immutable data for a cartridge that can be powered on again.
type ROM struct {
	Name   string
	Path   string
	Mapper byte
	Size   int

	prg, chr, trainer []byte
	vertical, battery bool
	hash              [sha256.Size]byte
}

func LoadROM(path string) (*ROM, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxROMSize {
		return nil, fmt.Errorf("请选择一个有效的 .nes 文件")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxROMSize+1))
	if err != nil {
		return nil, err
	}
	rom, err := parseROM(data)
	if err != nil {
		return nil, err
	}
	rom.Path = path
	rom.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if rom.Name == "" {
		rom.Name = filepath.Base(path)
	}
	return rom, nil
}

func parseROM(data []byte) (*ROM, error) {
	if len(data) > maxROMSize || len(data) < headerSize || !bytes.Equal(data[:4], []byte("NES\x1a")) {
		return nil, fmt.Errorf("文件需要有效的 iNES 卡带头")
	}

	prgBanks, chrBanks := int(data[4]), int(data[5])
	flags6, flags7 := data[6], data[7]
	dirtyHeader := bytes.Equal(data[7:16], []byte("DiskDude!"))
	if dirtyHeader {
		flags7 = 0
	}
	if flags7&0x0c == 0x08 {
		return nil, fmt.Errorf("此版本支持 iNES 1.0 卡带，选择一个 iNES 1.0 ROM")
	}
	if flags7&3 != 0 || (!dirtyHeader && data[9]&1 != 0) {
		return nil, fmt.Errorf("此版本支持 NTSC 家用 NES 卡带")
	}
	if flags6&0x08 != 0 {
		return nil, fmt.Errorf("此卡带需要四屏显存")
	}

	mapper := flags7&0xf0 | flags6>>4
	if err := validateBanks(mapper, prgBanks, chrBanks); err != nil {
		return nil, err
	}
	pos := headerSize
	if flags6&0x04 != 0 {
		pos += trainerSize
	}
	prgEnd := pos + prgBanks*prgBankSize
	chrEnd := prgEnd + chrBanks*chrBankSize
	if len(data) < chrEnd {
		return nil, fmt.Errorf("ROM 数据不完整，需要 %d 字节，文件只有 %d 字节", chrEnd, len(data))
	}

	return &ROM{
		Mapper:   mapper,
		Size:     (prgBanks*prgBankSize + chrBanks*chrBankSize),
		prg:      data[pos:prgEnd],
		chr:      data[prgEnd:chrEnd],
		trainer:  data[headerSize:pos],
		vertical: flags6&1 != 0,
		battery:  flags6&2 != 0,
		hash:     sha256.Sum256(data[:chrEnd]),
	}, nil
}

func validateBanks(mapper byte, prg, chr int) error {
	var valid bool
	switch mapper {
	case 0: // NROM
		valid = prg >= 1 && prg <= 2 && chr <= 1
	case 1: // MMC1
		valid = prg >= 1 && prg <= 16 && chr <= 16
	case 2: // UxROM
		valid = prg >= 2 && chr <= 1
	case 3: // CNROM
		valid = prg >= 1 && prg <= 2 && chr <= 4
	case 4: // MMC3
		valid = prg >= 2 && prg <= 32 && chr <= 32
	case 7: // AxROM
		valid = prg >= 2 && prg <= 16 && prg%2 == 0 && chr == 0
	default:
		return fmt.Errorf("暂未支持 Mapper %d", mapper)
	}
	if !valid {
		return fmt.Errorf("Mapper %d 的 ROM bank 数不在支持范围内", mapper)
	}
	return nil
}
