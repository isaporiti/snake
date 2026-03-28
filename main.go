package main

import (
	"image/color"
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/exp/rand"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth         = 200
	screenHeight        = 300
	cellLength          = 10
	tickRateInitial     = 20
	maxCells            = 600
	cols            int = screenWidth / cellLength
	rows            int = screenHeight / cellLength
)

var rng = rand.New(rand.NewSource(uint64(time.Now().UnixNano())))

func main() {
	ebiten.SetWindowTitle("Snake")
	ebiten.SetWindowSize(screenWidth, screenHeight)
	newGame := game{}
	InitGame(screenWidth, screenHeight, &newGame)
	if err := ebiten.RunGame(&newGame); err != nil {
		log.Fatal(err)
	}
}

type game struct {
	Width  int
	Height int

	Score         int
	HighScore     int
	ScoreText     string
	HighScoreText string

	Snake Snake
	Food  Cell

	Ticks    int
	TickRate int
}

func InitGame(width, height int, game *game) {
	game.Width = width
	game.Height = height
	game.Snake = NewSnake()
	game.TickRate = tickRateInitial
	game.SpawnFood()
	game.updateScoreText()
}

func (g *game) Layout(_ int, _ int) (screenWidth int, screenHeight int) {
	return g.Width, g.Height
}

func (g *game) Draw(screen *ebiten.Image) {
	g.Snake.Draw(screen)
	g.Food.Draw(screen)
	text.Draw(
		screen,
		g.ScoreText,
		basicfont.Face7x13, 10, 20, colorWhite,
	)
	text.Draw(
		screen,
		g.HighScoreText,
		basicfont.Face7x13, 10, 40, colorWhite,
	)
}

func (g *game) Update() error {
	g.Ticks++
	g.HandleInput()
	if g.Ticks >= g.TickRate {
		g.Ticks = 0
		g.Snake.Move(g.Width, g.Height)
		g.CheckEat()
		g.CheckGameOver()
	}
	return nil
}

func (g *game) CheckEat() {
	if g.Snake.Head().Equals(g.Food) {
		g.Snake.Grow()
		g.Score++
		g.updateScoreText()
		g.SpawnFood()
		g.TickRate = max(5, g.TickRate-1)
	}
}

func (g *game) updateScoreText() {
	g.ScoreText = "Score: " + strconv.Itoa(g.Score)
	g.HighScoreText = "High Score: " + strconv.Itoa(g.HighScore)
}

func (g *game) CheckGameOver() {
	head := g.Snake.Head()
	if slices.ContainsFunc(g.Snake.Cells[1:], head.Equals) {
		if g.Score > g.HighScore {
			g.HighScore = g.Score
		}
		g.Score = 0
		g.updateScoreText()
		g.TickRate = tickRateInitial
		g.Snake = NewSnake()
		g.SpawnFood()
	}
}

func (g *game) SpawnFood() {
	food := Cell{Type: CellTypeFood}
	for {
		food.X = rng.Intn(cols) * cellLength
		food.Y = rng.Intn(rows) * cellLength
		available := true
		for _, cell := range g.Snake.Cells {
			if cell.Equals(food) {
				available = false
				break
			}
		}
		if available {
			break
		}
	}
	g.Food = food
}

type Snake struct {
	Cells     [maxCells]Cell
	Len       int
	Direction Direction
}

func (s *Snake) Grow() {
	tail := s.Cells[s.Len-1]
	s.Len++
	newTail := s.Cells[s.Len-1]
	newTail.Type = CellTypeSnake
	newTail.X = tail.X
	newTail.Y = tail.Y
	s.Cells[s.Len-1] = newTail
}

func NewSnake() Snake {
	s := Snake{
		Direction: DirectionRight,
		Len:       3,
	}
	for i := range s.Len {
		s.Cells[i] = Cell{X: 100 - i*cellLength, Y: 100, Type: CellTypeSnake}
	}
	return s
}

func (s *Snake) Head() Cell {
	return s.Cells[0]
}

func (s *Snake) Move(width, height int) {
	head := s.Head()
	newHead := Cell{Type: CellTypeSnake}
	switch s.Direction {
	case DirectionUp:
		newHead.X = head.X
		newHead.Y = head.Y - cellLength
	case DirectionDown:
		newHead.X = head.X
		newHead.Y = head.Y + cellLength
	case DirectionLeft:
		newHead.X = head.X - cellLength
		newHead.Y = head.Y
	case DirectionRight:
		newHead.X = head.X + cellLength
		newHead.Y = head.Y
	}

	// wrap around
	if newHead.X < 0 {
		newHead.X = width - cellLength
	} else if newHead.X >= width {
		newHead.X = 0
	}
	if newHead.Y < 0 {
		newHead.Y = height - cellLength
	} else if newHead.Y >= height {
		newHead.Y = 0
	}

	copy(s.Cells[1:s.Len], s.Cells[0:s.Len-1])
	s.Cells[0] = newHead
}

func (s *Snake) Draw(screen *ebiten.Image) {
	for _, cell := range s.Cells {
		cell.Draw(screen)
	}
}

func (g *game) HandleInput() {
	direction := g.Snake.Direction
	switch {
	case ebiten.IsKeyPressed(ebiten.KeyArrowUp) && direction != DirectionDown:
		direction = DirectionUp
	case ebiten.IsKeyPressed(ebiten.KeyArrowRight) && direction != DirectionLeft:
		direction = DirectionRight
	case ebiten.IsKeyPressed(ebiten.KeyArrowLeft) && direction != DirectionRight:
		direction = DirectionLeft
	case ebiten.IsKeyPressed(ebiten.KeyArrowDown) && direction != DirectionUp:
		direction = DirectionDown
	}
	g.Snake.Direction = direction
}

type Cell struct {
	X    int
	Y    int
	Type CellType
}

type CellType int

const (
	CellTypeEmpty CellType = iota
	CellTypeSnake
	CellTypeFood
)

var (
	colorWhite = color.RGBA{255, 255, 255, 255}
	colorBlack = color.RGBA{0, 0, 0, 255}
	colorGreen = color.RGBA{34, 139, 34, 255}
)

func (c Cell) Color() color.RGBA {
	switch c.Type {
	case CellTypeSnake:
		return colorGreen

	case CellTypeFood:
		return colorWhite

	case CellTypeEmpty:
		fallthrough

	default:
		return colorBlack
	}
}

func (c Cell) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(
		screen,
		float32(c.X),
		float32(c.Y),
		float32(cellLength),
		float32(cellLength),
		c.Color(),
		false,
	)
}

func (c Cell) Equals(other Cell) bool {
	return c.X == other.X && c.Y == other.Y
}

type Direction int

const (
	DirectionUp Direction = iota
	DirectionDown
	DirectionLeft
	DirectionRight
)
