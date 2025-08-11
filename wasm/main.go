package main

import (
	"syscall/js"
)

const (
	playerWidth     = 80
	playerHeight    = 30
	invaderWidth    = 40
	invaderHeight   = 20
	invaderSpacingX = 20 // Horizontal space between invaders
	invaderSpacingY = 15 // Vertical space between invaders
	invaderStartX   = 50 // Starting x-position for the first invader
	invaderStartY   = 50 // Starting y-position for the first invader
)

type Keys struct {
	left, right, shoot bool
}

type Player struct {
	x, y, velocity float64
	width, height  int
	k              *Keys
}

type Invader struct {
	x, y, velocity float64
	width, height  int
}

type Game struct {
	player                    *Player
	invaders                  []*Invader
	invaderMoveDirection      int
	window                    js.Value
	canvas                    js.Value
	canvasCtx                 js.Value
	canvasWidth, canvasHeight float64
}

func (g *Game) drawPlayer() {
	// important, remember to clear the canvas before drawing again!!!
	g.canvasCtx.Call("clearRect", 0, 0, g.canvasWidth, g.canvasHeight)
	g.canvasCtx.Set("fillStyle", "green")
	g.canvasCtx.Call("fillRect", g.player.x, g.player.y, g.player.width, g.player.height)
}

func (g *Game) drawInvaders() {
	for _, i := range g.invaders {
		g.canvasCtx.Set("fillStyle", "red")
		g.canvasCtx.Call("fillRect", i.x, i.y, i.width, i.height)
	}
}

func (g *Game) draw() {
	g.drawPlayer()
	g.drawInvaders()
}

func (g *Game) update() {
	if g.player.k.left {
		g.player.x = max(0, g.player.x-g.player.velocity)
	}
	if g.player.k.right {
		g.player.x = min(g.canvasWidth-float64(g.player.width), g.player.x+g.player.velocity)
	}

	shouldReverseDirection := false
	for _, i := range g.invaders {
		nextX := i.x + i.velocity*float64(g.invaderMoveDirection)

		if (g.invaderMoveDirection == 1 && nextX+float64(i.width) >= g.canvasWidth) || (g.invaderMoveDirection == -1 && nextX < 0) {
			shouldReverseDirection = true
			break
		}
	}

	if shouldReverseDirection {
		g.invaderMoveDirection *= -1
	}

	for _, i := range g.invaders {
		i.x = i.x + i.velocity*float64(g.invaderMoveDirection)
	}

}

func (g *Game) animate(this js.Value, args []js.Value) interface{} {
	go func() {
		g.update()
		g.draw()
		js.Global().Call("requestAnimationFrame", js.FuncOf(g.animate))
	}()
	return nil
}

func main() {
	c := make(chan struct{})
	window := js.Global()
	document := window.Get("document")
	canvas := document.Call("querySelector", "canvas")
	windowWidth := window.Get("innerWidth")
	windowHeight := window.Get("innerHeight")

	canvasContext := canvas.Call("getContext", "2d")

	canvas.Set("width", windowWidth)
	canvas.Set("height", windowHeight)
	canvasWidth := canvas.Get("width").Float()
	canvasHeight := canvas.Get("height").Float()

	p := &Player{canvasWidth/2 - float64(playerWidth), canvasHeight - float64(playerHeight), 10, playerWidth, playerHeight, &Keys{}}

	g := &Game{
		player:               p,
		window:               window,
		canvas:               canvas,
		canvasCtx:            canvasContext,
		canvasWidth:          canvasWidth,
		canvasHeight:         canvasHeight,
		invaderMoveDirection: 1,
	}

	for row := 0; row < 5; row++ {
		for col := 0; col < 10; col++ {
			x := float64(col*(invaderWidth+invaderSpacingX)) + invaderStartX
			y := float64(row*(invaderHeight+invaderSpacingY)) + invaderStartY
			g.invaders = append(g.invaders, &Invader{x, y, 5, invaderWidth, invaderHeight})
		}
	}

	js.Global().Call("addEventListener", "keydown", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		e := args[0]
		//js.Global().Get("console").Call("log", "Event object:", e)

		key := e.Get("key").String()
		switch {
		case key == "a" || key == "ArrowLeft":
			p.k.left = true
		case key == "d" || key == "ArrowRight":
			p.k.right = true
		}
		return nil
	}))

	js.Global().Call("addEventListener", "keyup", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		e := args[0]
		key := e.Get("key").String()
		switch {
		case key == "a" || key == "ArrowLeft":
			p.k.left = false
		case key == "d" || key == "ArrowRight":
			p.k.right = false
		}
		return nil
	}))

	js.Global().Call("requestAnimationFrame", js.FuncOf(g.animate))

	<-c
}
