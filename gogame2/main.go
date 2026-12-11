package main

//import "fmt"
import (
	"log"

	"github.com/gdamore/tcell/v2"
)

func main() {
	//fmt.Println("HalloWelt")
	screen, err := tcell.NewScreen()
	if err != nil {
		log.Fatal(err)
	}
	defer screen.Fini()

	err = screen.Init()
	if err != nil {
		log.Fatal(err)
	}
	// game init section
	player := NewSprite('♥', 90, 10)

	//game loop
	running := true
	for running {
		//draw

		screen.Clear()

		//screen.SetContent(50, 10, '♥', nil, tcell.StyleDefault)
		player.Draw(screen)

		screen.Show()

		//update
		//getting the event
		ev := screen.PollEvent()
		// checking event type
		switch ev := ev.(type) {
		case *tcell.EventKey:
			// check event key
			switch ev.Rune() {
			case 'q':
				running = false
			case 'i':
				player.Y -= 1
			case 'k':
				player.Y += 1
			case 'j':
				player.X -= 1
			case 'l':
				player.X += 1
			}
		}
	}
}
