package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

var schoolNumbers = []int{
	250, 254, 261, 264, 269, 277, 282, 283, 284, 377, 378, 379, 381, 384,
	386, 387, 388, 389, 392, 393, 397, 481, 493, 501, 503, 504,
	506, 538, 539, 551, 585, 608, 654, 658, 162, 248, 223, 244, 221,
}

// Регэксп: число школ как отдельное число ( не внутри другого числа)
// Go - регэксп не поддерживает lookbehind, поэтому эмулируем через (?:^|[^0-9])
var schoolRegex = func() *regexp.Regexp {
	// сортируем по убыванию длины - на случай, если добавятся 4-знычный номера
	strs := make([]string, len(schoolNumbers))
	for i, n := range schoolNumbers {
		strs[i] = strconv.Itoa(n)
	}
	for i := 0; i < len(strs)-1; i++ {
		for j := i + 1; j < len(strs); j++ {
			if len(strs[i]) < len(strs[j]) {
				strs[i], strs[j] = strs[j], strs[i]
			}
		}
	}
	pattern := `(?:^|[^0-9])(` + strings.Join(strs, "|") + `)(?:[^0-9]|\z)`
	return regexp.MustCompile(pattern)
}()

// getFreeName возвращет свободное имя: name, name (2).ext, name (3).ext и т.д.
func getFreeName(dir, name string) string {
	if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(filepath.Join(dir, candidate)); os.IsNotExist(err) {
			return candidate
		}
	}
}

func processFolder(dir string, logf func(string)) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		logf(fmt.Sprintf("Ошибка чтения папки %s: %v", dir, err))
		return
	}

	renamed, skipped := 0, 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		idx := schoolRegex.FindStringSubmatchIndex(name)
		if idx == nil {
			skipped++
			continue
		}

		// группа 1 - сам номер школы
		start := idx[2]
		newName := name[start:]
		if newName == name {
			continue
		}
		target := getFreeName(dir, newName)
		if err := os.Rename(filepath.Join(dir, name), filepath.Join(dir, target)); err != nil {
			logf(fmt.Sprintf("Ошибка переименования %s -> %s: %v", name, target, err))
			continue
		}
		logf(fmt.Sprintf("Переименовано: %s -> %s", name, target))
		renamed++
	}

	logf(fmt.Sprintf("Папка %s: переименовано %d файлов, пропущено %d файлов", dir, renamed, skipped))
}

func main() {
	runtime.LockOSThread() // GUI должен работать в одном потоке
	var mw *walk.MainWindow
	var folderEdit *walk.LineEdit
	var logEdit *walk.TextEdit
	var runButton *walk.PushButton

	var logBuf strings.Builder
	logf := func(s string) {
		logBuf.WriteString(s + "\r\n")
		text := logBuf.String()
		mw.Synchronize(func() {
			logEdit.SetText(text)
		})
	}
	walk.NewVBoxLayout()
	err := MainWindow{
		AssignTo: &mw,
		Title:    "Переименование файлов",
		MinSize:  Size{Width: 760, Height: 520},
		Layout:   VBox{},
		Children: []Widget{
			Composite{
				Layout: HBox{},
				Children: []Widget{
					Label{Text: "Папка:"},
					LineEdit{AssignTo: &folderEdit, ReadOnly: false},
					PushButton{
						Text: "Выбрать...",
						OnClicked: func() {
							dlg := new(walk.FileDialog)
							dlg.Title = "Выберите папку"
							ok, err := dlg.ShowBrowseFolder(mw)
							if err != nil {
								walk.MsgBox(mw, "Ошибка", fmt.Sprintf("Ошибка открытия диалога: %v", err), walk.MsgBoxIconError)
								return
							}
							if ok {
								folderEdit.SetText(dlg.FilePath)
							}
						},
					},
					PushButton{
						AssignTo: &runButton,
						Text:     "Переименовать",
						OnClicked: func() {
							dir := folderEdit.Text()
							if dir == "" {
								walk.MsgBox(mw, "Ошибка", "Папка не выбрана", walk.MsgBoxIconError)
								return
							}
							logBuf.Reset()
							logEdit.SetText("")
							runButton.SetEnabled(false)
							go func() {
								defer mw.Synchronize(func() { runButton.SetEnabled(true) })
								processFolder(dir, logf)
							}()
						},
					},
				},
			},
			TextEdit{
				AssignTo: &logEdit,
				ReadOnly: true,
				VScroll:  true,
			},
		},
	}.Create()

	if err != nil {
		log.Fatal("Не удалось создать главное окно: ", err)
	}

	mw.Run()
}
