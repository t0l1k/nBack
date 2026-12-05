package result

import (
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/t0l1k/eui"
	"github.com/t0l1k/eui/colors"
)

type dailyBars struct {
	*eui.View
	levels      []int
	xLabels     []string
	labels      []*eui.Text
	maxLevel    int
	graphLeft   int
	graphTop    int
	graphWidth  int
	graphHeight int
}

func newDailyBars(levels []int, xLabels []string) *dailyBars {
	chart := &dailyBars{
		View:     eui.NewView(),
		levels:   append([]int(nil), levels...),
		xLabels:  append([]string(nil), xLabels...),
		maxLevel: 1,
	}
	chart.Visible(true)
	for _, level := range chart.levels {
		if level > chart.maxLevel {
			chart.maxLevel = level
		}
	}
	for _, label := range chart.xLabels {
		if label != "" {
			chart.addLabel(label)
		}
	}
	chart.addLabel("0")
	if chart.maxLevel > 1 {
		chart.addLabel(chart.maxLevelText())
	}
	return chart
}

func (c *dailyBars) addLabel(value string) {
	label := eui.NewText(value)
	label.Bg(colors.Gray)
	label.Fg(colors.White)
	c.Add(label)
	c.labels = append(c.labels, label)
}

func (c *dailyBars) maxLevelText() string {
	return strconv.Itoa(c.maxLevel)
}

func (c *dailyBars) Resize(rect []int) {
	c.View.Resize(rect)
	x, y := c.GetRect().Pos()
	w, h := c.GetRect().Size()
	margin := max(8, min(w/25, h/8))
	c.graphLeft = x + margin*2
	c.graphTop = y + margin
	c.graphWidth = max(1, w-margin*3)
	c.graphHeight = max(1, h-margin*3)
	bottom := c.graphTop + c.graphHeight
	slotWidth := float64(c.graphWidth) / float64(max(1, len(c.levels)))

	labelIndex := 0
	for i, value := range c.xLabels {
		if value == "" {
			continue
		}
		labelWidth := max(10, int(slotWidth*2))
		labelX := c.graphLeft + int(float64(i)*slotWidth+slotWidth/2) - labelWidth/2
		c.labels[labelIndex].Resize([]int{labelX, bottom + 1, labelWidth, margin})
		labelIndex++
	}
	c.labels[labelIndex].Resize([]int{x, bottom - margin/2, margin * 2, margin})
	labelIndex++
	if c.maxLevel > 1 {
		c.labels[labelIndex].Resize([]int{x, c.graphTop - margin/2, margin * 2, margin})
	}
}

func (c *dailyBars) Draw(surface *ebiten.Image) {
	if !c.IsVisible() {
		return
	}
	rect := c.GetRect()
	x, y := rect.Pos()
	w, h := rect.Size()
	vector.FillRect(surface, float32(x), float32(y), float32(w), float32(h), colors.Gray, false)

	left := c.graphLeft
	top := c.graphTop
	right := left + c.graphWidth
	bottom := top + c.graphHeight
	vector.StrokeLine(surface, float32(left), float32(bottom), float32(right), float32(bottom), 1, colors.Silver, false)
	vector.StrokeLine(surface, float32(left), float32(top), float32(left), float32(bottom), 1, colors.Silver, false)
	for tick := 1; tick <= 3; tick++ {
		gridY := bottom - c.graphHeight*tick/4
		vector.StrokeLine(surface, float32(left), float32(gridY), float32(right), float32(gridY), 1, colors.Silver, false)
	}

	slotWidth := float64(c.graphWidth) / float64(max(1, len(c.levels)))
	for i, level := range c.levels {
		if level <= 0 {
			continue
		}
		barWidth := max(1, int(slotWidth*0.72))
		barHeight := int(math.Round(float64(c.graphHeight) * float64(level) / float64(c.maxLevel)))
		barX := left + int(float64(i)*slotWidth) + (int(slotWidth)-barWidth)/2
		barY := bottom - barHeight
		vector.FillRect(surface, float32(barX), float32(barY), float32(barWidth), float32(barHeight), colors.YellowGreen, false)
	}
	for _, label := range c.labels {
		label.Draw(surface)
	}
}

var _ eui.Drawabler = (*dailyBars)(nil)
