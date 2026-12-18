# MyNES

MyNES 是用 Go 编写的 NES 桌面模拟器。界面以 [MyGo 原生 UI](https://mygo.run/docs/ui) 绘制，采用 [Sunbeam](https://github.com/AstraFoundry/design) 主题，随系统切换浅色和深色。CPU、PPU 和 APU 使用 [fogleman/nes](https://github.com/fogleman/nes) 的 Go 核心。播放器提供清晰的像素缩放、音量调节、全屏和卡带信息。

## 启动

需要 Go 1.27.3 或更新版本。

```sh
CGO_ENABLED=0 go run -tags mygo_nowebview .
```

点击「打开 ROM」选择 `.nes` 文件，或把文件拖到游戏画面。点击「试玩内置演示」可直接运行原创 ROM「轨道漫游」。方向键移动，按住 Z 会播放测试音。

```sh
CGO_ENABLED=0 go run -tags mygo_nowebview . -demo
CGO_ENABLED=0 go run -tags mygo_nowebview . /path/to/game.nes
CGO_ENABLED=0 go build -tags mygo_nowebview -o mynes .
```

## 按键

| 功能 | 按键 |
| --- | --- |
| 方向 | ↑ ↓ ← → |
| A / B | Z / X |
| Start / Select | Enter / Backspace |
| 播放 / 暂停 | Space |
| 打开卡带 | ⌘O / Ctrl+O |
| 重启卡带 | ⌘R / Ctrl+R |
| 进入或退出全屏 | F11 |
| 退出全屏 | Esc |

## 卡带兼容性

支持 NTSC iNES 1.0 卡带，覆盖 Mapper 0（NROM）、1（MMC1）、2（UxROM）、3（CNROM）、4（MMC3）及 7（AxROM）的常规配置。电池卡带的 SRAM 会按 ROM 内容保存到系统用户配置目录下的 `mynes/saves`。

```sh
CGO_ENABLED=0 go test -tags mygo_nowebview ./...
```
