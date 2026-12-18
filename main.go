package main

import (
	"flag"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	demo := flag.Bool("demo", false, "启动内置演示")
	flag.Parse()

	app := newPlayer()
	app.pendingDemo = *demo
	app.pendingPath = flag.Arg(0)

	mygo.App.SetName("MyNES")
	mygo.App.OnOpenFile(app.openPath)
	mygo.App.OnQuit(app.close)
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeDark)
		app.window = mygo.NewWindow(mygo.WindowOptions{
			Title:           "MyNES",
			Width:           1120,
			Height:          728,
			MinWidth:        840,
			MinHeight:       610,
			BackgroundColor: "#10121b",
			Content:         ui.View(app.view),
		})
		app.window.OnClosed(app.close)
		app.window.OnEnterFullScreen(func() { app.fullScreen.Set(true) })
		app.window.OnLeaveFullScreen(func() { app.fullScreen.Set(false) })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
