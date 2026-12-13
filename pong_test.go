package main

import (
	"testing"

	"charm.land/lipgloss/v2"
)

// readyGame is a match table with the serve wait skipped, so the ball moves now.
func readyGame() game {
	var g game = newGame(40, 15, 1, true)
	g.wait = 0
	return g
}

func TestWallBounce(t *testing.T) {
	var g game = readyGame()
	g.ballX, g.ballY = 20, 0.2
	g.velX, g.velY = 0.1, -0.5 // heading up into the top wall

	g = g.step()
	if (g.velY <= 0) || (g.ballY < 0) {
		t.Errorf("ball should bounce down off the top wall, got y=%v vy=%v", g.ballY, g.velY)
	}
}

func TestPaddleBounce(t *testing.T) {
	var g game = readyGame()
	g.leftY = 5
	g.ballX, g.ballY = 1.3, 6 // just in front of the left paddle, level with it
	g.velX, g.velY = -0.6, 0

	g = g.step()
	if g.velX <= 0 {
		t.Errorf("ball should bounce right off the left paddle, got vx=%v", g.velX)
	}
	if g.scoreR != 0 {
		t.Errorf("a hit is not a point, got right score %d", g.scoreR)
	}
}

func TestMissScores(t *testing.T) {
	var g game = readyGame()
	g.leftY = 0                // paddle at the top
	g.ballX, g.ballY = 1.3, 13 // ball near the bottom: a miss
	g.velX, g.velY = -0.6, 0

	for i := 0; i < 5; i++ {
		g = g.step()
	}
	if g.scoreR != 1 {
		t.Errorf("a miss on the left should give the right a point, got %d : %d", g.scoreL, g.scoreR)
	}
}

func TestSameSeedSameRally(t *testing.T) {
	var a game = newGame(50, 15, 42, false)
	var b game = newGame(50, 15, 42, false)
	for i := 0; i < 2000; i++ {
		a = a.step()
		b = b.step()
	}
	if a.view() != b.view() {
		t.Error("two games with the same seed should play exactly the same rally")
	}
}

func TestBallStaysOnTable(t *testing.T) {
	var g game = newGame(50, 15, 7, false)
	for i := 0; i < 20000; i++ {
		g = g.step()
		if (g.ballY < 0) || (g.ballY > float64(g.h-1)) {
			t.Fatalf("tick %d: ball left the table vertically, y=%v", i, g.ballY)
		}
	}
}

func TestDemoScoresAndResets(t *testing.T) {
	var g game = newGame(50, 15, 3, false)
	var points int = 0
	var last int = 0
	for i := 0; i < 50000; i++ {
		g = g.step()
		if g.scoreL+g.scoreR != last {
			points++
			last = g.scoreL + g.scoreR
		}
		if (g.scoreL > winScore) || (g.scoreR > winScore) {
			t.Fatalf("demo score went past %d: %d : %d", winScore, g.scoreL, g.scoreR)
		}
	}
	if points == 0 {
		t.Error("the computer paddles should miss sometimes, but nobody ever scored")
	}
}

func TestMatchEndsAt11(t *testing.T) {
	var g game = newGame(40, 12, 5, true) // the human never moves, so they lose
	for i := 0; (i < 100000) && !g.over; i++ {
		g = g.step()
	}
	if (!g.over) || (g.scoreR != winScore) {
		t.Errorf("match should end with the computer on %d, got %d : %d over=%v", winScore, g.scoreL, g.scoreR, g.over)
	}
}

func TestViewSize(t *testing.T) {
	var g game = newGame(50, 15, 1, false)
	var out string = g.view()
	if (lipgloss.Width(out) != 52) || (lipgloss.Height(out) != 18) {
		t.Errorf("want 52 x 18 (table + border + score line), got %d x %d",
			lipgloss.Width(out), lipgloss.Height(out))
	}
}

// A small and a big table take the same number of ticks to cross.
func TestSpeedScalesWithTable(t *testing.T) {
	var small game = newGame(40, 12, 1, false)
	var big game = newGame(120, 36, 1, false)
	var smallTicks float64 = float64(small.w) / small.startSpeed
	var bigTicks float64 = float64(big.w) / big.startSpeed
	if (smallTicks != bigTicks) {
		t.Errorf("crossing should take the same time: small %v ticks, big %v ticks", smallTicks, bigTicks)
	}
}
