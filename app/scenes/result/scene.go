package result

import (
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/t0l1k/eui"
	"github.com/t0l1k/nBack/app"
	"github.com/t0l1k/nBack/app/data"
	"github.com/t0l1k/nBack/app/db"
)

type resultPeriod int

const (
	monthPeriod resultPeriod = iota
	weekPeriod
	dayPeriod
)

var russianMonths = [...]string{
	"январь", "февраль", "март", "апрель", "май", "июнь",
	"июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь",
}

type SceneResults struct {
	eui.SceneBase
	topbar                             *eui.TopBar
	content                            *eui.View
	profiles                           *eui.ListView
	monthButton, weekButton, dayButton *eui.Button
	previousButton, nextButton         *eui.Button
	periodLabel                        *eui.Text
	periodPlot                         *dailyBars
	dayGames                           *eui.ListView
	daySessionPlot                     *eui.Plot
	profileNames                       []string
	selectedProfile                    string
	period                             resultPeriod
	monthCursor, weekCursor            time.Time
	dayCursor                          time.Time
	profileLoadError                   error
}

func NewSceneResults() *SceneResults {
	s := &SceneResults{}
	s.topbar = eui.NewTopBar("Итоги", nil)
	s.topbar.SetTitleCoverArea(0.68)
	s.topbar.SetUseStopwatch()
	s.topbar.SetShowStoppwatch(true)
	s.content = eui.NewView()
	s.Add(s.topbar)
	s.Add(s.content)
	s.newContentControls()
	return s
}

func (s *SceneResults) newContentControls() {
	s.profiles = eui.NewListView()
	s.monthButton = eui.NewButton("Месяц", func(*eui.Button) {
		s.period = monthPeriod
		s.refresh()
	})
	s.weekButton = eui.NewButton("Неделя", func(*eui.Button) {
		s.period = weekPeriod
		s.refresh()
	})
	s.dayButton = eui.NewButton("День", func(*eui.Button) {
		s.period = dayPeriod
		s.refresh()
	})
	s.previousButton = eui.NewButton("<", func(*eui.Button) {
		s.movePeriod(-1)
	})
	s.nextButton = eui.NewButton(">", func(*eui.Button) {
		s.movePeriod(1)
	})
	s.periodLabel = eui.NewText("")
	s.dayGames = eui.NewListView()
	s.content.Add(s.profiles)
	s.content.Add(s.monthButton)
	s.content.Add(s.weekButton)
	s.content.Add(s.dayButton)
	s.content.Add(s.previousButton)
	s.content.Add(s.periodLabel)
	s.content.Add(s.nextButton)
}

func (s *SceneResults) Entered() {
	now := time.Now()
	today := data.TrainingDayStart(now)
	if s.monthCursor.IsZero() {
		s.monthCursor = calendarDayStart(today.Year(), today.Month(), 1, today.Location())
	}
	if s.weekCursor.IsZero() {
		s.weekCursor = weekStart(today)
	}
	if s.dayCursor.IsZero() {
		s.dayCursor = today
	}
	names, err := db.GetDb().GetProfileNames()
	if err != nil {
		log.Printf("load result profile names: %v", err)
		s.profileLoadError = err
	} else {
		s.profileLoadError = nil
	}
	names = append(names, data.DefalutGameProfiles().GetProfilesName()...)
	s.profileNames = sortedUnique(names)
	if s.selectedProfile == "" || !contains(s.profileNames, s.selectedProfile) {
		if len(s.profileNames) > 0 {
			s.selectedProfile = s.profileNames[0]
		}
	}
	s.refresh()
	s.Resize()
}

func (s *SceneResults) movePeriod(direction int) {
	switch s.period {
	case monthPeriod:
		s.monthCursor = s.monthCursor.AddDate(0, direction, 0)
	case weekPeriod:
		s.weekCursor = s.weekCursor.AddDate(0, 0, direction*7)
	case dayPeriod:
		s.dayCursor = s.dayCursor.AddDate(0, 0, direction)
	}
	s.refresh()
}

func (s *SceneResults) refresh() {
	s.content.ResetContainerBase()
	s.periodPlot = nil
	s.daySessionPlot = nil
	s.newContentControls()

	theme := eui.GetUi().GetTheme()
	s.profiles.SetupListViewButtons(
		s.profileNames,
		20,
		1,
		theme.Get(eui.ButtonBg),
		theme.Get(eui.ButtonFg),
		func(button *eui.Button) {
			s.selectedProfile = button.GetText()
			s.refresh()
		},
	)
	s.topbar.SetTitle("Итоги: " + s.selectedProfile)

	activeColor := theme.Get(app.ColorCorrect)
	inactiveColor := theme.Get(eui.ButtonBg)
	for _, item := range s.profiles.GetContainer() {
		button := item.(*eui.Button)
		button.Bg(inactiveColor)
		if button.GetText() == s.selectedProfile {
			button.Bg(activeColor)
		}
	}
	for period, button := range map[resultPeriod]*eui.Button{
		monthPeriod: s.monthButton,
		weekPeriod:  s.weekButton,
		dayPeriod:   s.dayButton,
	} {
		button.Bg(inactiveColor)
		if period == s.period {
			button.Bg(activeColor)
		}
	}

	if s.selectedProfile == "" {
		s.periodLabel.SetText("Профили не найдены")
		s.Resize()
		return
	}
	if s.profileLoadError != nil {
		s.periodLabel.SetText("Ошибка загрузки профилей: " + s.profileLoadError.Error())
	} else {
		s.periodLabel.SetText("")
	}

	switch s.period {
	case monthPeriod:
		s.showMonth()
	case weekPeriod:
		s.showWeek()
	case dayPeriod:
		s.showDay()
	}
	if s.periodPlot != nil {
		s.content.Add(s.periodPlot)
	}
	if s.period == dayPeriod {
		s.content.Add(s.dayGames)
		if s.daySessionPlot != nil {
			s.content.Add(s.daySessionPlot)
		}
	}
	s.Resize()
}

func (s *SceneResults) showMonth() {
	start := calendarDayStart(s.monthCursor.Year(), s.monthCursor.Month(), 1, s.monthCursor.Location())
	end := start.AddDate(0, 1, 0)
	games, err := db.GetDb().GetTrainingGamesForProfile(s.selectedProfile, start, end)
	if err != nil {
		log.Printf("load monthly history for %q: %v", s.selectedProfile, err)
		s.periodLabel.SetText("Ошибка загрузки месяца: " + err.Error())
		return
	}
	days := daysInMonth(start)
	maxima := data.DailyMaximumLevels(games, start, days)
	s.periodLabel.SetText(fmt.Sprintf("%s %d · %d игр", russianMonths[int(start.Month())-1], start.Year(), len(games)))
	s.periodPlot = newDailyBars(maxima, monthDayLabels(days))
}

func (s *SceneResults) showWeek() {
	start := weekStart(s.weekCursor)
	end := start.AddDate(0, 0, 7)
	games, err := db.GetDb().GetTrainingGamesForProfile(s.selectedProfile, start, end)
	if err != nil {
		log.Printf("load weekly history for %q: %v", s.selectedProfile, err)
		s.periodLabel.SetText("Ошибка загрузки недели: " + err.Error())
		return
	}
	maxima := data.DailyMaximumLevels(games, start, 7)
	s.periodLabel.SetText(fmt.Sprintf("Неделя %s — %s · %d игр", start.Format("02.01"), end.AddDate(0, 0, -1).Format("02.01"), len(games)))
	s.periodPlot = newDailyBars(maxima, []string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"})
}

func (s *SceneResults) showDay() {
	start := data.TrainingDayStart(s.dayCursor)
	end := start.AddDate(0, 0, 1)
	games, err := db.GetDb().GetTrainingGamesForProfile(s.selectedProfile, start, end)
	if err != nil {
		log.Printf("load daily history for %q: %v", s.selectedProfile, err)
		s.periodLabel.SetText("Ошибка загрузки дня: " + err.Error())
		return
	}
	s.periodLabel.SetText(fmt.Sprintf("%s · %d игр", start.Format("02.01.2006"), len(games)))
	lines := make([]string, 0, len(games)+1)
	lines = append(lines, fmt.Sprintf("Игры профиля «%s»", s.selectedProfile))
	for _, game := range games {
		lines = append(lines, fmt.Sprintf("%s %s · ур.%d · %d%% · %d очк.",
			game.StartedAt.Format("15:04"), game.Mode, game.Level, game.Percent, game.Score))
	}
	if len(games) == 0 {
		lines = append(lines, "Завершённых игр нет")
	}
	s.dayGames.SetupListViewText(lines, 16, 1, eui.GetUi().GetTheme().Get(eui.ButtonBg), eui.GetUi().GetTheme().Get(eui.ButtonFg))

	session := data.CurrentTrainingSession(games)
	levels := make([]int, len(session))
	for i, game := range session {
		levels[i] = game.Level
	}
	s.daySessionPlot = makeLevelPlot(levels, fmt.Sprintf("Последняя серия · %d игр", len(session)), "Игра серии")
}

func (s *SceneResults) Update(dt int) {
	for _, child := range s.GetContainer() {
		child.Update(dt)
	}
}

func (s *SceneResults) Draw(surface *ebiten.Image) {
	for _, child := range s.GetContainer() {
		child.Draw(surface)
	}
}

func (s *SceneResults) Resize() {
	w, h := eui.GetUi().Size()
	topHeight := max(18, h/15)
	leftWidth := min(max(120, w/3), max(1, w/2))
	rightWidth := w - leftWidth
	toolbarHeight := max(20, h/12)
	buttonWidth := max(42, rightWidth/8)
	navWidth := max(20, rightWidth/16)
	labelWidth := max(1, rightWidth-buttonWidth*3-navWidth*2)
	toolbarX := leftWidth
	toolbarY := topHeight

	s.topbar.Resize([]int{0, 0, w, topHeight})
	s.profiles.Resize([]int{0, topHeight, leftWidth, h - topHeight})
	s.monthButton.Resize([]int{toolbarX, toolbarY, buttonWidth, toolbarHeight})
	s.weekButton.Resize([]int{toolbarX + buttonWidth, toolbarY, buttonWidth, toolbarHeight})
	s.dayButton.Resize([]int{toolbarX + buttonWidth*2, toolbarY, buttonWidth, toolbarHeight})
	s.previousButton.Resize([]int{toolbarX + buttonWidth*3, toolbarY, navWidth, toolbarHeight})
	s.periodLabel.Resize([]int{toolbarX + buttonWidth*3 + navWidth, toolbarY, labelWidth, toolbarHeight})
	s.nextButton.Resize([]int{w - navWidth, toolbarY, navWidth, toolbarHeight})

	contentY := topHeight + toolbarHeight
	contentHeight := h - contentY
	if s.periodPlot != nil {
		s.periodPlot.Resize([]int{leftWidth, contentY, rightWidth, contentHeight})
	}
	if s.dayGames.GetContainer() != nil {
		halfContent := rightWidth / 2
		s.dayGames.Resize([]int{leftWidth, contentY, halfContent, contentHeight})
	}
	if s.daySessionPlot != nil {
		halfContent := rightWidth / 2
		s.daySessionPlot.Resize([]int{leftWidth + halfContent, contentY, rightWidth - halfContent, contentHeight})
	}
}

func makeLevelPlot(levels []int, title, xTitle string) *eui.Plot {
	xValues := make([]int, len(levels))
	maxLevel := 1
	for i, level := range levels {
		xValues[i] = i + 1
		if level > maxLevel {
			maxLevel = level
		}
	}
	if len(xValues) == 0 {
		xValues = []int{1}
		levels = []int{0}
	}
	yValues := make([]int, maxLevel)
	for i := range yValues {
		yValues[i] = i + 1
	}
	return eui.NewPlot(xValues, yValues, levels, title, xTitle, "Макс. уровень")
}

func calendarDayStart(year int, month time.Month, day int, location *time.Location) time.Time {
	return time.Date(year, month, day, data.GameDayStartHour, 0, 0, 0, location)
}

func weekStart(day time.Time) time.Time {
	day = data.TrainingDayStart(day)
	offset := (int(day.Weekday()) + 6) % 7
	return day.AddDate(0, 0, -offset)
}

func daysInMonth(monthStart time.Time) int {
	return monthStart.AddDate(0, 1, -1).Day()
}

func monthDayLabels(days int) []string {
	labels := make([]string, days)
	for day := 1; day <= days; day++ {
		if day == 1 || day%5 == 0 {
			labels[day-1] = fmt.Sprint(day)
		}
	}
	return labels
}

func sortedUnique(values []string) []string {
	sort.Strings(values)
	result := values[:0]
	for _, value := range values {
		if len(result) == 0 || result[len(result)-1] != value {
			result = append(result, value)
		}
	}
	return result
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
