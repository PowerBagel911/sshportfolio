package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"

	"charm.land/lipgloss/v2"
)

// Game rules and feel. Tune these by playing.
const winScore int = 11  // first to 11 wins
const serveWait int = 20 // ticks the ball waits in the middle before a serve
// Speeds are measured in TICKS (30ms each), not cells, so a small table and
// a big table feel equally fast: the ball always takes the same TIME to cross.
const startCross float64 = 50   // ticks to cross the table at the start of a rally (~1.5s)
const fastestCross float64 = 25 // ticks to cross at top speed, never faster (~0.75s)
const speedUp float64 = 1.05    // +5% speed on every paddle hit
const steepest float64 = 25     // ticks for the steepest shot to go from top to bottom
const cpuCross float64 = 25     // ticks a computer paddle needs to go from top to bottom
const cpuAimError float64 = 0.6 // aim error, as a share of paddle height
const humanEase float64 = 1.65  // match ball: crossing takes 1.65x longer (~40% slower than the demo)
const playerStep float64 = 10   // one key press moves your paddle 1/10 of the table height

// game is one ping pong table. The inside of the table is w columns by
// h rows; (0, 0) is the top-left cell.
type game struct {
	w int
	h int

	ballX float64 // ball position, in cells (decimals = between cells)
	ballY float64
	velX  float64 // how far the ball moves every tick
	velY  float64

	// Speeds in cells per tick, worked out from the table size in newGame.
	startSpeed float64 // horizontal speed at the start of a rally
	maxSpeed   float64 // horizontal speed limit
	maxAngle   float64 // vertical speed after an edge hit
	cpuSpeed   float64 // how fast a computer paddle can move

	paddleH int     // paddle height in rows
	leftY   float64 // top row of the left paddle
	rightY  float64 // top row of the right paddle
	aimL    float64 // the left computer's aim error for this return
	aimR    float64 // the right computer's aim error for this return

	scoreL int
	scoreR int
	wait   int  // ticks left before the next serve
	over   bool // a match ended (only used when a human plays)

	humanLeft bool       // true: the visitor controls the left paddle
	rng       *rand.Rand // seeded random numbers: same seed, same rally
}

// newGame sets up a table w x h with both paddles centred and a serve ready.
func newGame(w int, h int, seed uint64, humanLeft bool) game {
	// In a match, stretch every time by ease: the whole game slows down
	// together (ball sideways, ball up/down, and the computer paddle).
	var ease float64 = 1
	if humanLeft {
		ease = humanEase
	}

	var g game = game{
		w:       w,
		h:       h,
		paddleH: max(3, h/5),

		// cells per tick = distance ÷ ticks. Wider table → more cells per tick.
		startSpeed: float64(w) / (startCross * ease),
		maxSpeed:   float64(w) / (fastestCross * ease),
		maxAngle:   float64(h) / (steepest * ease),
		cpuSpeed:   float64(h) / (cpuCross * ease),
		humanLeft:  humanLeft,
		rng:        rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15)),
	}
	g.leftY = float64(g.h-g.paddleH) / 2
	g.rightY = g.leftY

	// First serve goes left or right at random.
	var dir float64 = 1
	if g.rng.IntN(2) == 0 {
		dir = -1
	}
	return g.serve(dir)
}

// serve puts the ball in the middle and aims it toward dir (-1 left, +1 right)
// at a random angle. The ball waits serveWait ticks before it moves.
func (g game) serve(dir float64) game {
	g.ballX = float64(g.w-1) / 2
	g.ballY = float64(g.h-1) / 2
	g.velX = g.startSpeed * dir
	g.velY = (g.rng.Float64()*2 - 1) * g.maxAngle * 0.6 // gentle random angle
	g.wait = serveWait
	g.aimL = g.newAim()
	g.aimR = g.newAim()
	return g
}

// newAim picks how far off a computer paddle will aim on the next return.
// Bigger misses than half the paddle mean the ball gets past.
func (g game) newAim() float64 {
	return (g.rng.Float64()*2 - 1) * cpuAimError * float64(g.paddleH)
}

// step moves everything forward by one tick and returns the new game.
func (g game) step() game {
	if g.over {
		return g
	}

	// 1. Computer paddles move (both in the demo, only the right one in a match).
	if !g.humanLeft {
		g.leftY = g.cpuMove(g.leftY, g.velX < 0, g.aimL)
	}
	g.rightY = g.cpuMove(g.rightY, g.velX > 0, g.aimR)

	// 2. Waiting to serve: the ball stays still.
	if g.wait > 0 {
		g.wait--
		return g
	}

	// 3. Move the ball.
	var prevX float64 = g.ballX
	g.ballX += g.velX
	g.ballY += g.velY

	// 4. Top and bottom walls: mirror the ball back inside and flip vy.
	var bottom float64 = float64(g.h - 1)
	if g.ballY < 0 {
		g.ballY = -g.ballY
		g.velY = -g.velY
	}
	if g.ballY > bottom {
		g.ballY = 2*bottom - g.ballY
		g.velY = -g.velY
	}

	// 5. Paddles. The left paddle's face is column 1, the right one's is w-2.
	//    We check whether the ball CROSSED that column during this tick, so a
	//    fast ball can't jump over a paddle between two frames.
	var leftFace float64 = 1
	var rightFace float64 = float64(g.w - 2)
	if (g.velX < 0) && (prevX > leftFace) && (g.ballX <= leftFace) && g.hits(g.leftY) {
		g = g.bounce(leftFace, g.leftY)
		g.aimR = g.newAim() // the right computer gets a fresh aim for this return
	}
	if (g.velX > 0) && (prevX < rightFace) && (g.ballX >= rightFace) && g.hits(g.rightY) {
		g = g.bounce(rightFace, g.rightY)
		g.aimL = g.newAim()
	}

	// 6. Ball left the table: a point for the other side, then serve toward
	//    the player who lost the point.
	if g.ballX < 0 {
		g.scoreR++
		g = g.serve(-1)
	} else if g.ballX > float64(g.w-1) {
		g.scoreL++
		g = g.serve(1)
	}

	// 7. Someone reached 11.
	if (g.scoreL >= winScore) || (g.scoreR >= winScore) {
		if g.humanLeft {
			g.over = true // a match: stop and show the result
		} else {
			g.scoreL = 0 // the demo: just start counting again
			g.scoreR = 0
		}
	}
	return g
}

// hits reports whether the ball's row is covered by a paddle whose top is paddleY.
func (g game) hits(paddleY float64) bool {
	var row float64 = math.Round(g.ballY)
	var top float64 = math.Round(paddleY)
	return (row >= top) && (row < top+float64(g.paddleH))
}

// bounce sends the ball back from a paddle face. Where it hit the paddle
// decides the angle: the centre sends it flat, the edges send it steep.
func (g game) bounce(face float64, paddleY float64) game {
	g.ballX = 2*face - g.ballX // mirror back in front of the paddle
	g.velX = -g.velX * speedUp
	if math.Abs(g.velX) > g.maxSpeed {
		g.velX = math.Copysign(g.maxSpeed, g.velX)
	}
	var centre float64 = paddleY + float64(g.paddleH-1)/2
	var offset float64 = (g.ballY - centre) / (float64(g.paddleH) / 2) // about -1 .. +1
	g.velY = offset * g.maxAngle
	return g
}

// cpuMove slides a computer paddle toward where it wants to be, at most
// g.cpuSpeed rows per tick. comingAtMe: the ball is heading toward this paddle.
func (g game) cpuMove(paddleY float64, comingAtMe bool, aim float64) float64 {
	var target float64 = float64(g.h-g.paddleH) / 2 // rest in the middle
	if comingAtMe {
		target = g.ballY + aim - float64(g.paddleH-1)/2
	}
	var diff float64 = target - paddleY
	if diff > g.cpuSpeed {
		diff = g.cpuSpeed
	}
	if diff < -g.cpuSpeed {
		diff = -g.cpuSpeed
	}
	return g.clampPaddle(paddleY + diff)
}

// movePlayer moves the visitor's (left) paddle. dir is -1 (up) or +1 (down);
// each press moves a tenth of the table height, at least 2 rows.
func (g game) movePlayer(dir int) game {
	if g.over {
		return g
	}
	var rows float64 = math.Max(2, math.Round(float64(g.h)/playerStep))
	g.leftY = g.clampPaddle(math.Round(g.leftY) + rows*float64(dir))
	return g
}

// clampPaddle keeps a paddle fully on the table.
func (g game) clampPaddle(y float64) float64 {
	return math.Max(0, math.Min(y, float64(g.h-g.paddleH)))
}

var netStyle lipgloss.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
var ballStyle lipgloss.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
var tableStyle lipgloss.Style = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("240"))

// view draws the score line and the table: h+3 rows, w+2 columns.
func (g game) view() string {
	var ballCol int = int(math.Round(g.ballX))
	var ballRow int = int(math.Round(g.ballY))
	var netCol int = g.w / 2
	var leftTop int = int(math.Round(g.leftY))
	var rightTop int = int(math.Round(g.rightY))

	var rows []string
	for y := 0; y < g.h; y++ {
		var b strings.Builder
		for x := 0; x < g.w; x++ {
			var onLeft bool = (x == 1) && (y >= leftTop) && (y < leftTop+g.paddleH)
			var onRight bool = (x == g.w-2) && (y >= rightTop) && (y < rightTop+g.paddleH)
			if (x == ballCol) && (y == ballRow) {
				b.WriteString(ballStyle.Render("●"))
			} else if onLeft || onRight {
				b.WriteString("┃") // box-drawing glyph: fits its cell, so no traces when it moves
			} else if x == netCol {
				b.WriteString(netStyle.Render("┊"))
			} else {
				b.WriteString(" ")
			}
		}
		rows = append(rows, b.String())
	}

	var table string = tableStyle.Render(strings.Join(rows, "\n"))
	var score string = lipgloss.PlaceHorizontal(g.w+2, lipgloss.Center,
		fmt.Sprintf("%d : %d", g.scoreL, g.scoreR))
	return lipgloss.JoinVertical(lipgloss.Left, score, table)
}
