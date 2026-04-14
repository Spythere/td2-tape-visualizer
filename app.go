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

	"github.com/fsnotify/fsnotify"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx            context.Context
	filePath       string
	lastOffset     int64
	mu             sync.Mutex
	watcher        *fsnotify.Watcher
	lastSecond     int
	initTimeOffset float64
}

type TapePoint struct {
	Time         float64 `json:"time"`
	Speed        float64 `json:"speed"`
	Acceleration float64 `json:"acceleration"`
}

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

func (a *App) scanFile(file *os.File) []TapePoint {
	var points []TapePoint

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, "\t")


		if len(fields) != 21 {
			continue
		}

		timeValue, err := strconv.ParseFloat(fields[0], 64)

		if err != nil {
			continue
		}

		second := int(timeValue)

		
		
		// Only for first line to get initial second offset
		if a.lastSecond == -1 {
			a.initTimeOffset = timeValue
		}
		
		if second > a.lastSecond {
			speed, err := strconv.ParseFloat(fields[1], 64)
			acceleration, err2 := strconv.ParseFloat(fields[2], 64)
			
			if err == nil && err2 == nil {
				points = append(points, TapePoint{
					Time:         timeValue - a.initTimeOffset,
					Speed:        speed,
					Acceleration: acceleration,
				})
				
				fmt.Println(timeValue - a.initTimeOffset, speed)

				a.lastSecond = second
			}
		}
	}

	return points
}

func (a *App) ReadIntialTapeValues() ([]TapePoint, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	file, err := os.Open(a.filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	a.lastSecond = -1

	points := a.scanFile(file)

	offset, _ := file.Seek(0, io.SeekEnd)
	a.lastOffset = offset

	fmt.Printf("Offset: %d", a.lastOffset)

	return points, nil
}

func (a *App) StartWatching() error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	a.watcher = watcher

	err = watcher.Add(a.filePath)
	if err != nil {
		return err
	}

	go func() {
		for {
			select {
			case event := <-watcher.Events:
				if event.Op&fsnotify.Write == fsnotify.Write {
					a.readNewLines()
				}
			case err := <-watcher.Errors:
				println("Watcher error:", err.Error())
			}
		}
	}()

	return nil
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

	newPoints := a.scanFile(file)

	offset, _ := file.Seek(0, io.SeekCurrent)
	a.lastOffset = offset

	if len(newPoints) > 0 {
		fmt.Println(newPoints)
		runtime.EventsEmit(a.ctx, "speed_update", newPoints)
	}
}

func (a *App) StopWatching() {
	if a.watcher != nil {
		a.watcher.Close()
	}
}
