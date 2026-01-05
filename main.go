package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenWidth  = 640
	screenHeight = 480
	paddleWidth  = 100
	paddleHeight = 20
	paddleSpeed  = 8
	ballSize     = 15
	ballSpeed    = 5
	blockWidth   = 60
	blockHeight  = 20
	blockRows    = 4
	blockCols    = 10
	blockPadding = 5
	stateMenu    = iota
	statePlaying
	stateGameOver
)

// Структура для блока
type Block struct {
	x, y  float64
	alive bool
}

// Game хранит состояние всей игры
type Game struct {
	paddleX   float64
	paddleY   float64
	ballX     float64
	ballY     float64
	ballDX    float64
	ballDY    float64
	blocks    []Block
	score     int
	lives     int
	gameState int
}

// Создание блоков
func NewBlocks() []Block {
	var blocks []Block
	totalWidth := float64(blockCols*blockWidth + (blockCols-1)*blockPadding)
	startX := (float64(screenWidth) - totalWidth) / 2
	startY := 50.0

	for row := 0; row < blockRows; row++ {
		for col := 0; col < blockCols; col++ {
			x := startX + float64(col*(blockWidth+blockPadding))
			y := startY + float64(row*(blockHeight+blockPadding))
			blocks = append(blocks, Block{x: x, y: y, alive: true})
		}
	}
	return blocks
}

// Update обрабатывает логику игры
func (g *Game) Update() error {
	switch g.gameState {
	case stateMenu:
		if ebiten.IsKeyPressed(ebiten.KeySpace) {
			g.gameState = statePlaying
		}

	case statePlaying:
		// Движение платформы
		if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
			g.paddleX -= paddleSpeed
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
			g.paddleX += paddleSpeed
		}

		// Ограничение движения платформы
		if g.paddleX < 0 {
			g.paddleX = 0
		}
		if g.paddleX > screenWidth-paddleWidth {
			g.paddleX = screenWidth - paddleWidth
		}

		// Движение мяча
		g.ballX += ballSpeed * g.ballDX
		g.ballY += ballSpeed * g.ballDY

		// Отскок от стен
		if g.ballX <= 0 || g.ballX >= screenWidth-ballSize {
			g.ballDX *= -1
		}
		if g.ballY <= 0 {
			g.ballDY *= -1
		}

		// Проверка падения мяча
		if g.ballY > screenHeight {
			g.lives--
			if g.lives <= 0 {
				g.gameState = stateGameOver
			} else {
				g.ballX = screenWidth / 2
				g.ballY = screenHeight / 2
				g.ballDX = 1
				g.ballDY = 1
			}
		}

		// Столкновение с платформой
		if g.ballY+ballSize >= g.paddleY &&
			g.ballY <= g.paddleY+paddleHeight &&
			g.ballX+ballSize >= g.paddleX &&
			g.ballX <= g.paddleX+paddleWidth {

			g.ballDY = -1
			paddleCenter := g.paddleX + paddleWidth/2
			ballCenter := g.ballX + ballSize/2
			diff := ballCenter - paddleCenter
			normalizedDiff := diff / (paddleWidth / 2)
			g.ballDX = normalizedDiff * 1.5
		}

		// Столкновение с блоками
		for i := range g.blocks {
			block := &g.blocks[i]

			if !block.alive {
				continue
			}

			if g.ballX+ballSize >= block.x &&
				g.ballX <= block.x+blockWidth &&
				g.ballY+ballSize >= block.y &&
				g.ballY <= block.y+blockHeight {

				block.alive = false
				g.score += 10
				g.ballDY *= -1
				break
			}
		}

		// Проверка победы
		allDestroyed := true
		for _, block := range g.blocks {
			if block.alive {
				allDestroyed = false
				break
			}
		}
		if allDestroyed {
			g.blocks = NewBlocks()
			g.score += 100
		}

	case stateGameOver:
		if ebiten.IsKeyPressed(ebiten.KeyR) {
			g.paddleX = screenWidth/2 - paddleWidth/2
			g.paddleY = screenHeight - 40
			g.ballX = screenWidth / 2
			g.ballY = screenHeight / 2
			g.ballDX = 1
			g.ballDY = 1
			g.blocks = NewBlocks()
			g.score = 0
			g.lives = 3
			g.gameState = statePlaying
		}
	}

	return nil
}

// Draw рисует кадр игры
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{15, 15, 30, 255})

	if g.gameState == statePlaying {
		// Блоки
		for _, block := range g.blocks {
			if block.alive {
				row := int((block.y - 50) / float64(blockHeight+blockPadding))
				colors := []color.RGBA{
					{255, 100, 100, 255},
					{255, 200, 100, 255},
					{100, 255, 100, 255},
					{100, 200, 255, 255},
				}
				colorIdx := row % len(colors)
				ebitenutil.DrawRect(screen, block.x, block.y, blockWidth, blockHeight, colors[colorIdx])
			}
		}

		// Платформа
		ebitenutil.DrawRect(screen, g.paddleX, g.paddleY, paddleWidth, paddleHeight, color.RGBA{100, 200, 255, 255})

		// Мяч
		ebitenutil.DrawRect(screen, g.ballX, g.ballY, ballSize, ballSize, color.RGBA{255, 255, 100, 255})
	}

	// Текст
	switch g.gameState {
	case stateMenu:
		ebitenutil.DebugPrintAt(screen, "ОТБИВАЕМ ШАРИК!", screenWidth/2-60, screenHeight/2-40)
		ebitenutil.DebugPrintAt(screen, "Управление: стрелки или A/D", screenWidth/2-100, screenHeight/2-20)
		ebitenutil.DebugPrintAt(screen, "Нажмите ПРОБЕЛ для начала", screenWidth/2-100, screenHeight/2)

	case statePlaying:
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Счет: %d", g.score), 10, 10)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Жизни: %d", g.lives), screenWidth-80, 10)

	case stateGameOver:
		ebitenutil.DebugPrintAt(screen, "ИГРА ОКОНЧЕНА!", screenWidth/2-60, screenHeight/2-20)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Ваш счет: %d", g.score), screenWidth/2-50, screenHeight/2)
		ebitenutil.DebugPrintAt(screen, "Нажмите R для рестарта", screenWidth/2-80, screenHeight/2+20)
	}
}

// Layout задает логический размер экрана
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	game := &Game{
		paddleX:   screenWidth/2 - paddleWidth/2,
		paddleY:   screenHeight - 40,
		ballX:     screenWidth / 2,
		ballY:     screenHeight / 2,
		ballDX:    1,
		ballDY:    1,
		blocks:    NewBlocks(),
		score:     0,
		lives:     3,
		gameState: stateMenu,
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Игра")
	if err := ebiten.RunGame(game); err != nil {
		panic(err)
	}
}
