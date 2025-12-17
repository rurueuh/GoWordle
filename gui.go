package main

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type Status int8

const (
	NONE Status = iota
	GREEN
	YELLOW
)

type clickableBox struct {
	widget.BaseWidget
	rect   *canvas.Rectangle
	text   *canvas.Text
	active Status
}

func newClickableBox() *clickableBox {
	box := &clickableBox{}
	box.ExtendBaseWidget(box)

	box.rect = canvas.NewRectangle(color.Gray{Y: 200})
	box.rect.StrokeColor = color.Black
	box.rect.StrokeWidth = 2
	box.rect.SetMinSize(fyne.NewSize(60, 60))

	box.text = canvas.NewText("", color.Black)
	box.text.TextSize = 32
	box.text.TextStyle = fyne.TextStyle{Bold: true}

	return box
}

func (b *clickableBox) CreateRenderer() fyne.WidgetRenderer {
	return &clickableBoxRenderer{box: b}
}

type clickableBoxRenderer struct {
	box *clickableBox
}

func (r *clickableBoxRenderer) MinSize() fyne.Size {
	return r.box.rect.MinSize()
}

func (r *clickableBoxRenderer) Layout(size fyne.Size) {
	r.box.rect.Resize(size)

	textSize := r.box.text.MinSize()
	r.box.text.Move(fyne.NewPos(
		(size.Width-textSize.Width)/2,
		(size.Height-textSize.Height)/2,
	))
}

func (r *clickableBoxRenderer) Refresh() {
	r.box.rect.Refresh()
	r.box.text.Refresh()
}

func (r *clickableBoxRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.box.rect, r.box.text}
}

func (r *clickableBoxRenderer) Destroy() {}

func (b *clickableBox) Tapped(_ *fyne.PointEvent) {
	if b.active == YELLOW {
		b.active = NONE
	} else {
		b.active++
	}
	switch b.active {
	case GREEN:
		b.rect.FillColor = color.RGBA{R: 100, G: 170, B: 100, A: 255}
	case YELLOW:
		b.rect.FillColor = color.RGBA{R: 230, G: 170, B: 0, A: 255}
	default:
		b.rect.FillColor = color.Gray{Y: 200}
	}
	b.Refresh()
}

func getGridPattern(boxes []*clickableBox) [][]int {
	pattern := make([][]int, 6)
	for r := range 6 {
		row := make([]int, 5)
		for c := range 5 {
			idx := r*5 + c
			row[c] = int(boxes[idx].active)
		}
		pattern[r] = row
	}
	return pattern
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Wordle Patter")
	myWindow.Resize(fyne.NewSize(400, 600))

	boxes := make([]*clickableBox, 30)
	gridContainer := container.New(layout.NewGridLayoutWithColumns(5))

	for i := 0; i < 30; i++ {
		box := newClickableBox()
		boxes[i] = box
		gridContainer.Add(box)
	}

	text := widget.NewTextGridFromString("Enter the wordle word day")
	textContent := container.NewVBox(text)

	input := widget.NewEntry()
	input.SetPlaceHolder("Enter Word of the day...")
	inputContent := container.NewVBox(input)

	var saveButton *widget.Button
	saveButton = widget.NewButton("Show Pattern", func() {
		if input.Text == "" {
			go func() {
				time.Sleep(3 * time.Second)
				go fyne.Do(func() {
					saveButton.SetText("Show Pattern")
				})
			}()
			saveButton.SetText("Please enter the word of the days")
			return
		}
		if len(input.Text) != 5 {
			go func() {
				time.Sleep(3 * time.Second)
				go fyne.Do(func() {
					saveButton.SetText("Show Pattern")
				})
			}()
			saveButton.SetText("Please enter only five character word day")
			return
		}
		currentPattern := getGridPattern(boxes)

		fmt.Printf("Pattern : %v\n", currentPattern)
		words := findWord(currentPattern, input.Text)

		for i := range 6 {
			if len(words[i]) == 0 {
				go func() {
					time.Sleep(3 * time.Second)
					go fyne.Do(func() {
						saveButton.SetText("Show Pattern")
					})
				}()
				saveButton.SetText("No Pattern found")
				return
			}
		}

		for i := range 6 {
			randomWord := rand.IntN(len(words[i]))
			boxes[0+i*5].text.Text = string(words[i][randomWord][0])
			boxes[0+i*5].text.Refresh()
			boxes[1+i*5].text.Text = string(words[i][randomWord][1])
			boxes[1+i*5].text.Refresh()
			boxes[2+i*5].text.Text = string(words[i][randomWord][2])
			boxes[2+i*5].text.Refresh()
			boxes[3+i*5].text.Text = string(words[i][randomWord][3])
			boxes[3+i*5].text.Refresh()
			boxes[4+i*5].text.Text = string(words[i][randomWord][4])
			boxes[4+i*5].text.Refresh()
		}
	})

	content := container.NewBorder(textContent, saveButton, nil, nil, container.NewCenter(gridContainer), inputContent)

	myWindow.SetContent(content)
	myWindow.ShowAndRun()
}
