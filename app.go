package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Interval struct {
	cancel context.CancelFunc
}

type App struct {
	ctx            context.Context
	filePath       string
	lastOffset     int64
	mu             sync.Mutex
	lastSecond     int
	initTimeOffset float64

	fileWatcher *Interval
}

type TapeInitData struct {
	InitTimeOffset float64  `json:"initTimeOffset"`
	InitLines      []string `json:"initLines"`
}

// type TapePoint struct {
// 	Time              float64 `json:"time"`
// 	Speed             float64 `json:"speed"`
// 	Acceleration      float64 `json:"acceleration"`
// 	BrakePressure     float64 `json:"brakePressure"`
// 	MainPressure      float64 `json:"mainPressure"`
// 	TractionAmp       float64 `json:"tractionAmp"`
// 	ReverserDirection int8    `json:"reverserDirection"`
// 	ControllerState   int8    `json:"controllerState"`
// }

func extractSecond(timestamp string) (int, error) {
	parts := strings.Split(timestamp, ".")
	return strconv.Atoi(parts[0])
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) SelectFile() (string, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Wybierz plik z danymi z taśmy (folder TTSK/TrainDriver2/Tapes)",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Plik DAT (*.dat)",
				Pattern:     "*.dat",
			},
		},
	})

	if a.fileWatcher != nil {
		a.fileWatcher.cancel()
	}

	if err != nil {
		return "", err
	}

	if file == "" {
		return "", nil
	}

	a.filePath = file
	a.lastOffset = 0

	return file, nil
}

func (a *App) scanFile(file *os.File) []string {
	var lines []string

	scanner := bufio.NewScanner(file)

	if scanner.Err() != nil {
		println("Scanner error:", scanner.Err().Error())
		return lines
	}

	newLines := []string{}

	for scanner.Scan() {
		line := scanner.Text()
		newLines = append(newLines, line)
	}

	for i, line := range newLines {
		fields := strings.Split(line, "\t")

		if len(fields) != 21 || i == len(newLines)-1 {
			continue
		}

		timeValue, err := strconv.ParseFloat(fields[0], 64)

		if err != nil {
			continue
		}

		second := int(timeValue)

		if a.lastSecond == -1 {
			a.initTimeOffset = timeValue
		}

		if second > a.lastSecond {
			lines = append(lines, line)
			a.lastSecond = second
		}
	}

	return lines
}

func (a *App) SetupReader() (*TapeInitData, error) {
	initData := &TapeInitData{
		InitTimeOffset: 0,
		InitLines:      make([]string, 0),
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	file, err := os.Open(a.filePath)
	if err != nil {
		return initData, err
	}
	defer file.Close()

	a.lastSecond = -1

	initData.InitLines = a.scanFile(file)
	initData.InitTimeOffset = a.initTimeOffset

	offset, _ := file.Seek(0, io.SeekEnd)

	a.lastOffset = offset
	a.fileWatcher = nil

	a.StartWatching()

	return initData, nil
}

func (a *App) StartWatching() {
	if a.fileWatcher != nil {
		fmt.Println("Cancelling last ticker...")
		a.fileWatcher.cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	ticker := time.NewTicker(1 * time.Second)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				a.readNewLines()
				fmt.Println("Tick:", time.Now())
			case <-ctx.Done():
				fmt.Println("Stopping timer")
				return
			}
		}
	}()

	a.fileWatcher = &Interval{cancel: cancel}
}

func (a *App) readNewLines() {
	a.mu.Lock()
	defer a.mu.Unlock()

	file, err := os.Open(a.filePath)
	if err != nil {
		return
	}
	defer file.Close()

	file.Seek(a.lastOffset, 0)

	newLines := a.scanFile(file)

	offset, _ := file.Seek(0, io.SeekCurrent)
	a.lastOffset = offset

	if len(newLines) > 0 {
		runtime.EventsEmit(a.ctx, "tape_update", newLines)
	}
}

func (a *App) StopWatching() {
	a.fileWatcher.cancel()
}
