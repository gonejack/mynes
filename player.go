package main

import (
	"fmt"
	"image"
	"io"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"github.com/fogleman/nes/nes"

	"mynes/internal/emulator"
)

const (
	audioRate = 48000
	// 89,341.5 PPU clocks per NTSC frame, three per CPU clock.
	framePeriod = time.Duration(893415 * int64(time.Second) / (30 * nes.CPUFrequency))
)

type player struct {
	window       *mygo.Window
	ctx          *ui.Context
	screen       ui.Element
	closed       bool
	pendingPath  string
	pendingDemo  bool
	machine      *emulator.Machine
	rom          *ui.Signal[*emulator.ROM]
	running      *ui.Signal[bool]
	fault        *ui.Signal[bool]
	opening      *ui.Signal[bool]
	fullScreen   *ui.Signal[bool]
	notice       *ui.Signal[string]
	volume       *ui.Signal[float64]
	volumeBefore float64
	bitmap       *ui.Bitmap
	buffers      [2]*image.RGBA
	bufferIndex  int
	pulseCancel  func()
	nextFrame    time.Time
	nextBattery  time.Time
	sound        *audio.Player
	audioSource  *liveAudio
}

func newPlayer() *player {
	rect := image.Rect(0, 0, emulator.Width, emulator.Height)
	buffers := [2]*image.RGBA{image.NewRGBA(rect), image.NewRGBA(rect)}
	return &player{
		rom:          ui.NewSignal[*emulator.ROM](nil),
		running:      ui.NewSignal(false),
		fault:        ui.NewSignal(false),
		opening:      ui.NewSignal(false),
		fullScreen:   ui.NewSignal(false),
		notice:       ui.NewSignal(""),
		volume:       ui.NewSignal(0.65),
		volumeBefore: 0.65,
		bitmap:       ui.NewBitmap(buffers[0]).Pixelated(),
		buffers:      buffers,
	}
}

func (a *player) pickROM() {
	if a.opening.Peek() || a.window == nil {
		return
	}
	a.opening.Set(true)
	window, ctx := a.window, a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      window,
			Title:       "打开 NES 卡带",
			ButtonLabel: "打开",
			Filters:     []mygo.FileFilter{{Name: "NES 卡带", Extensions: []string{"nes"}}},
		})
		ctx.Post(func() {
			if a.closed {
				return
			}
			a.opening.Set(false)
			switch {
			case err != nil:
				a.notice.Set(fmt.Sprintf("无法打开文件选择器：%v", err))
			case len(paths) != 0:
				a.openPath(paths[0])
			}
		})
	}()
}

func (a *player) openPath(path string) {
	if a.closed {
		return
	}
	if a.ctx == nil {
		a.pendingPath = path
		return
	}
	rom, err := emulator.LoadROM(path)
	if err != nil {
		a.notice.Set(fmt.Sprintf("载入失败：%v", err))
		return
	}
	a.insert(rom)
}

func (a *player) insert(rom *emulator.ROM) {
	a.notice.Set("")
	if a.machine != nil {
		if err := a.machine.SaveBattery(); err != nil {
			a.notice.Set(fmt.Sprintf("无法保存当前卡带：%v", err))
			return
		}
	}
	machine, err := emulator.NewMachine(rom)
	if err != nil {
		a.notice.Set(fmt.Sprintf("载入失败：%v", err))
		return
	}
	a.pause()
	a.machine = machine
	a.rom.Set(rom)
	a.fault.Set(false)
	a.publishFrame()
	a.resume()
}

func (a *player) restart() {
	if a.machine == nil {
		return
	}
	a.pause()
	if err := a.machine.Restart(); err != nil {
		a.notice.Set(fmt.Sprintf("重启失败：%v", err))
		return
	}
	a.fault.Set(false)
	a.notice.Set("")
	a.publishFrame()
	a.resume()
}

func (a *player) toggleRun() {
	if a.running.Peek() {
		a.pause()
		a.saveBattery()
		return
	}
	a.resume()
}

func (a *player) resume() {
	if a.machine == nil || a.running.Peek() || a.fault.Peek() || a.closed {
		return
	}
	source := &liveAudio{
		samples: make(chan float32, audioRate/15),
		stop:    make(chan struct{}),
	}
	a.audioSource = source
	a.machine.SetAudio(audioRate, source.samples)
	a.sound = audio.NewPlayer(source).SetVolume(a.volume.Peek())
	a.sound.Play()

	a.running.Set(true)
	a.screen.Focus()
	now := time.Now()
	a.nextFrame = now
	a.nextBattery = now.Add(5 * time.Second)
	a.pulse()
}

func (a *player) pause() {
	if a.pulseCancel != nil {
		a.pulseCancel()
		a.pulseCancel = nil
	}
	if a.sound != nil {
		a.machine.SetAudio(0, nil)
		close(a.audioSource.stop)
		a.sound.Close()
		a.sound = nil
		a.audioSource = nil
	}
	a.running.Set(false)
}

func (a *player) pulse() {
	a.pulseCancel = nil
	if !a.running.Peek() {
		return
	}
	now := time.Now()
	if now.Before(a.nextFrame) {
		a.pulseCancel = a.ctx.After(a.nextFrame.Sub(now), a.pulse)
		return
	}
	due := int(now.Sub(a.nextFrame)/framePeriod) + 1
	frames := min(due, 3)
	a.nextFrame = a.nextFrame.Add(time.Duration(due) * framePeriod)

	var buttons [8]bool
	for _, key := range a.ctx.KeysDown() {
		if button, ok := controllerKeys[key]; ok {
			buttons[button] = true
		}
	}
	if err := a.machine.Advance(frames, buttons); err != nil {
		a.pause()
		a.fault.Set(true)
		a.notice.Set(err.Error())
		return
	}
	a.publishFrame()
	if !now.Before(a.nextBattery) {
		a.nextBattery = now.Add(5 * time.Second)
		a.saveBattery()
	}
	a.pulseCancel = a.ctx.After(max(0, time.Until(a.nextFrame)), a.pulse)
}

func (a *player) publishFrame() {
	a.bufferIndex = 1 - a.bufferIndex
	buf := a.buffers[a.bufferIndex]
	copy(buf.Pix, a.machine.Frame().Pix)
	a.bitmap.Update(buf)
}

func (a *player) saveBattery() {
	if a.machine != nil {
		if err := a.machine.SaveBattery(); err != nil {
			a.notice.Set(fmt.Sprintf("卡带存档失败：%v", err))
		}
	}
}

func (a *player) toggleMute() {
	if v := a.volume.Peek(); v > 0 {
		a.volumeBefore = v
		a.volume.Set(0)
		return
	}
	a.volume.Set(a.volumeBefore)
}

func (a *player) setFullScreen(full bool) {
	if a.window == nil {
		return
	}
	a.window.SetFullScreen(full)
}

func (a *player) close() {
	if a.closed {
		return
	}
	a.closed = true
	a.pause()
	if a.machine != nil {
		if err := a.machine.SaveBattery(); err != nil {
			log.Printf("卡带存档失败：%v", err)
		}
	}
}

var controllerKeys = map[ui.Key]int{
	ui.KeyZ:         nes.ButtonA,
	ui.KeyX:         nes.ButtonB,
	ui.KeyBackspace: nes.ButtonSelect,
	ui.KeyEnter:     nes.ButtonStart,
	ui.KeyUp:        nes.ButtonUp,
	ui.KeyDown:      nes.ButtonDown,
	ui.KeyLeft:      nes.ButtonLeft,
	ui.KeyRight:     nes.ButtonRight,
}

type liveAudio struct {
	samples chan float32
	stop    chan struct{}
}

func (*liveAudio) SampleRate() int { return audioRate }
func (*liveAudio) Channels() int   { return 1 }
func (*liveAudio) Len() int64      { return -1 }

func (*liveAudio) SetPosition(frame int64) error {
	if frame != 0 {
		return fmt.Errorf("实时音频无法跳转")
	}
	return nil
}

func (d *liveAudio) Read(buf []float32) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	select {
	case <-d.stop:
		return 0, io.EOF
	case buf[0] = <-d.samples:
	}
	for i := 1; i < len(buf); i++ {
		select {
		case <-d.stop:
			return i, io.EOF
		case buf[i] = <-d.samples:
		default:
			return i, nil
		}
	}
	return len(buf), nil
}
