package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context
	mu  sync.Mutex

	path     string
	data     libraryData
	loadErr  error
	sessions map[string]time.Time
	dirty    bool
	preview  artworkPreview
}

type GameView struct {
	Game
	StartedAt      *time.Time `json:"startedAt,omitempty"`
	DefaultArtwork string     `json:"defaultArtwork,omitempty"`
}

type Library struct {
	Games     []GameView `json:"games"`
	Windows   bool       `json:"windows"`
	WinePath  string     `json:"winePath"`
	FoundWine string     `json:"foundWine"`
}

// On Windows keep the taskbar entry accessible while play time is being
// recorded. Closing an already minimised launcher still allows a full exit.
func (a *App) beforeClose(ctx context.Context) bool {
	if !nativeWindows {
		return false
	}
	a.mu.Lock()
	playing := len(a.sessions) != 0
	a.mu.Unlock()
	if playing && !runtime.WindowIsMinimised(ctx) {
		runtime.WindowMinimise(ctx)
		return true
	}
	return false
}

type ImportResult struct {
	Added      int      `json:"added"`
	Duplicates int      `json:"duplicates"`
	Skipped    []string `json:"skipped"`
}

func newApp() *App {
	return &App{sessions: make(map[string]time.Time)}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	dir, err := os.UserConfigDir()
	if err == nil {
		a.path = filepath.Join(dir, "Galunch", "library.json")
		a.data, err = readLibrary(a.path)
	}
	if err != nil {
		a.loadErr = fmt.Errorf("读取游戏库失败：%w", err)
		return
	}
	for i, game := range a.data.Games {
		if blankCachedIcon(game.Icon) {
			a.data.Games[i].Icon = exeIcon(game.Path)
		}
	}
}

func (a *App) shutdown(context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for id := range a.sessions {
		a.recordSession(id, time.Now())
	}
	if a.dirty {
		if err := a.save(a.data); err != nil {
			log.Print(err)
		}
	}
}

func (a *App) save(next libraryData) error {
	if a.loadErr != nil {
		return a.loadErr
	}
	if err := writeLibrary(a.path, next); err != nil {
		return fmt.Errorf("保存游戏库失败：%w", err)
	}
	a.data = next
	a.dirty = false
	return nil
}

func (a *App) GetLibrary() (Library, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.loadErr != nil {
		return Library{}, a.loadErr
	}
	games := make([]GameView, 0, len(a.data.Games))
	for _, game := range a.data.Games {
		view := GameView{Game: game}
		view.DefaultArtwork = a.availableArtwork(game.ID + ".jpg")
		view.Artwork = a.availableArtwork(game.Artwork)
		if start, ok := a.sessions[game.ID]; ok {
			view.StartedAt = &start
		}
		games = append(games, view)
	}
	library := Library{Games: games, Windows: nativeWindows}
	if !nativeWindows {
		library.WinePath = a.data.WinePath
		library.FoundWine = findWine(a.data.WinePath)
	}
	return library, nil
}

func gameDialogOptions() runtime.OpenDialogOptions {
	return runtime.OpenDialogOptions{
		Title: "选择游戏的主程序",
		Filters: []runtime.FileFilter{
			{DisplayName: "Windows 可执行文件 (*.exe)", Pattern: "*.exe;*.EXE"},
		},
	}
}

func (a *App) PickGameExecutable(current string) (string, error) {
	options := gameDialogOptions()
	options.Title = "重新选择游戏的 EXE 文件"
	// The game folder itself may have moved. Start in its closest existing parent.
	for dir := filepath.Dir(expandPath(current)); filepath.IsAbs(dir) && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			options.DefaultDirectory = dir
			break
		}
	}
	return runtime.OpenFileDialog(a.ctx, options)
}

func (a *App) PickGames() (ImportResult, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, gameDialogOptions())
	if err != nil || len(paths) == 0 {
		return ImportResult{}, err
	}
	return a.importGames(paths)
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func resolveGamePath(path string) (string, os.FileInfo, error) {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return "", nil, errors.New("请选择 .exe 文件，或输入它的完整路径")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", nil, errors.New("无法访问该 EXE 文件，请确认路径或重新选择")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() {
		return "", nil, errors.New("请选择有效的 EXE 文件")
	}
	return resolved, info, nil
}

func (a *App) importGames(paths []string) (ImportResult, error) {
	var result ImportResult
	var selected []Game
	for _, selectedPath := range paths {
		path, _, err := resolveGamePath(selectedPath)
		if err != nil {
			result.Skipped = append(result.Skipped, filepath.Base(selectedPath))
			continue
		}
		name := strings.TrimSpace(strings.TrimSuffix(filepath.Base(selectedPath), filepath.Ext(selectedPath)))
		if name == "" {
			name = filepath.Base(selectedPath)
		}
		a.mu.Lock()
		duplicate := slices.ContainsFunc(a.data.Games, func(game Game) bool { return samePath(game.Path, path) })
		a.mu.Unlock()
		if duplicate {
			result.Duplicates++
			continue
		}
		selected = append(selected, Game{ID: rand.Text(), Name: name, Path: path, Icon: exeIcon(path)})
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	next := a.data
	next.Games = slices.Clone(next.Games)
	for _, game := range selected {
		if slices.ContainsFunc(next.Games, func(existing Game) bool { return samePath(existing.Path, game.Path) }) {
			result.Duplicates++
			continue
		}
		next.Games = append(next.Games, game)
		result.Added++
	}
	if result.Added > 0 {
		if err := a.save(next); err != nil {
			return ImportResult{}, err
		}
	}
	return result, nil
}

func (a *App) RenameGame(id, name string) error {
	return a.updateGame(id, name, "", nil)
}

func (a *App) GamePathAvailable(id string) bool {
	a.mu.Lock()
	i := a.gameIndex(id)
	if i < 0 {
		a.mu.Unlock()
		return false
	}
	path := a.data.Games[i].Path
	a.mu.Unlock()
	return regularFile(path)
}

func (a *App) EditGame(id, name, path, artwork string, x, y int) error {
	return a.updateGame(id, name, expandPath(path), &artworkChoice{artwork, x, y})
}

func (a *App) updateGame(id, name, path string, choice *artworkChoice) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 160 {
		return errors.New("请输入 1 到 160 个字符的游戏名称")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	i := a.gameIndex(id)
	if i == -1 {
		return errors.New("找不到该游戏")
	}
	next := a.data
	next.Games = slices.Clone(next.Games)
	next.Games[i].Name = name
	if choice == nil {
		return a.save(next)
	}
	// Allow name and artwork edits even when the original volume is offline.
	if path != next.Games[i].Path {
		resolved, info, err := resolveGamePath(path)
		if err != nil {
			return err
		}
		for _, other := range next.Games {
			if other.ID == id {
				continue
			}
			otherInfo, err := os.Stat(other.Path)
			if samePath(other.Path, resolved) || (err == nil && os.SameFile(info, otherInfo)) {
				return fmt.Errorf("这个 EXE 已关联到「%s」，请选择其他文件", other.Name)
			}
		}
		next.Games[i].Path = resolved
		next.Games[i].Icon = exeIcon(resolved)
	}
	return a.saveArtwork(next, i, *choice)
}

func (a *App) PickWine() (string, error) {
	if nativeWindows {
		return "", errors.New("Windows 直接运行 EXE，无需配置 Wine")
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                      "选择 Wine 可执行文件或启动脚本",
		TreatPackagesAsDirectories: true,
	})
}

func samePath(a, b string) bool {
	return a == b || (nativeWindows && strings.EqualFold(a, b))
}

func expandPath(path string) string {
	path = strings.TrimSpace(path)
	if nativeWindows {
		// Explorer's Copy as path surrounds the file name with quotes.
		path = strings.Trim(path, `"`)
	}
	if strings.HasPrefix(path, "~/") || (nativeWindows && strings.HasPrefix(path, `~\`)) {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, path[2:])
		}
	}
	return path
}

func (a *App) SetWinePath(path string) error {
	if nativeWindows {
		return errors.New("Windows 直接运行 EXE，无需配置 Wine")
	}
	path = expandPath(path)
	if path != "" && (!filepath.IsAbs(path) || !isExecutable(path)) {
		return errors.New("请选择有效的 Wine 可执行文件或启动脚本")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	next := a.data
	next.WinePath = path
	return a.save(next)
}

func gameCommand(path, winePath string) (*exec.Cmd, error) {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".exe") || !regularFile(path) {
		return nil, fmt.Errorf("无法打开关联的 EXE：%s", path)
	}
	var cmd *exec.Cmd
	if nativeWindows {
		// Use the absolute path directly so spaces and shell characters are literal.
		cmd = exec.Command(path)
	} else {
		wine := findWine(winePath)
		if wine == "" {
			return nil, errors.New("未找到 Wine，请在 Wine 设置中选择可执行文件")
		}
		cmd = exec.Command(wine, path)
		cmd.Env = append(cmd.Environ(), "PATH="+filepath.Dir(wine)+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	cmd.Dir = filepath.Dir(path)
	cmd.WaitDelay = 250 * time.Millisecond
	return cmd, nil
}

func (a *App) LaunchGame(id string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := a.gameIndex(id)
	if i == -1 {
		return "", errors.New("找不到该游戏")
	}
	if _, running := a.sessions[id]; running {
		return "", errors.New("该游戏正在运行")
	}
	game := a.data.Games[i]
	cmd, err := gameCommand(game.Path, a.data.WinePath)
	if err != nil {
		return "", err
	}
	output := &gameOutput{}
	cmd.Stderr = output
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("无法启动游戏：%w", err)
	}

	started := time.Now()
	a.sessions[id] = started
	a.data.Games[i].LastLaunched = &started
	a.dirty = true
	go a.waitForGame(id, cmd, output)
	if err := a.save(a.data); err != nil {
		// The process is already running. Keep its session available for the exit save.
		return err.Error(), nil
	}
	return "", nil
}

func (a *App) gameIndex(id string) int {
	return slices.IndexFunc(a.data.Games, func(game Game) bool { return game.ID == id })
}

func (a *App) recordSession(id string, ended time.Time) {
	started, running := a.sessions[id]
	if !running {
		return
	}
	delete(a.sessions, id)
	if i := a.gameIndex(id); i >= 0 {
		a.data.Games[i].PlaySeconds += int64(ended.Sub(started) / time.Second)
		a.dirty = true
	}
}

func (a *App) waitForGame(id string, cmd *exec.Cmd, output *gameOutput) {
	err := cmd.Wait()
	ended := time.Now()
	var message string
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		message = fmt.Sprintf("游戏进程退出：%s", err)
		if line := output.lastLine(); line != "" {
			message += " · " + line
		}
	}

	a.mu.Lock()
	if _, running := a.sessions[id]; !running {
		a.mu.Unlock()
		return
	}
	if i := a.gameIndex(id); i >= 0 && message != "" {
		message = a.data.Games[i].Name + " · " + message
	}
	a.recordSession(id, ended)
	if saveErr := a.save(a.data); saveErr != nil {
		message = strings.TrimSpace(message + " " + saveErr.Error())
	}
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "library:changed", message)
	}
}
