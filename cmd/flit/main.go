package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Flit",
			Width:     1100,
			Height:    720,
			MinWidth:  780,
			MinHeight: 520,
			Content: ui.View(func(c *ui.Context) {
				ui.Text(c, "Flit 工程骨架")
			}),
		})
		window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
