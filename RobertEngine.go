package Robert

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ---------------------------------------------------------------------------
// Rect / Hitbox
// ---------------------------------------------------------------------------
type Rect struct {
	X, Y, W, H float64
}

func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }

// Drawable is the interface game objects must implement to be drawn.
type Drawable interface {
	Draw(screen *ebiten.Image, camX, camY float64)
	Y() float64
}

// HitboxProvider lets an object expose its own hitbox separately.
type HitboxProvider interface {
	Hitbox() Rect
}

// ---------------------------------------------------------------------------
// RobertEngine
// ---------------------------------------------------------------------------
type Engine struct {
	ResolutionW     int
	ResolutionH     int
	Screen          *ebiten.Image
	LCX, LCY        bool
	SCX, SCY        float64
	CameraMode      int
	UpdateRate      int
	FrameRate       int
	MaxFrameSkip    int
	UpdateMs        float64
	DrawMs          float64
	CamX            float64
	CamY            float64
	CurrentTileset  int
	Level           int
	FLTS            *ebiten.Image
	RPG             *ebiten.Image
	RPG2            *ebiten.Image
	MaxTPS          int
	LTFR            bool
	ConfirmFrames   int
	AllObjects      []Drawable
	DpadUpPad       ebiten.StandardGamepadButton
	DpadUpKey       ebiten.Key
	DpadDownPad     ebiten.StandardGamepadButton
	DpadDownKey     ebiten.Key
	DpadRightPad    ebiten.StandardGamepadButton
	DpadRightKey    ebiten.Key
	DpadLeftPad     ebiten.StandardGamepadButton
	DpadLeftKey     ebiten.Key
	ActionAPad      ebiten.StandardGamepadButton
	ActionAKey      ebiten.Key
	ActionBPad      ebiten.StandardGamepadButton
	ActionBKey      ebiten.Key
	ActionXPad      ebiten.StandardGamepadButton
	ActionXKey      ebiten.Key
	ActionYPad      ebiten.StandardGamepadButton
	ActionYKey      ebiten.Key
	ActionL1Pad     ebiten.StandardGamepadButton
	ActionL1Key     ebiten.Key
	ActionLTPad     ebiten.StandardGamepadButton
	ActionLTKey     ebiten.Key
	ActionR1Pad     ebiten.StandardGamepadButton
	ActionR1Key     ebiten.Key
	ActionRTPad     ebiten.StandardGamepadButton
	ActionRTKey     ebiten.Key
	ActionL3Pad     ebiten.StandardGamepadButton
	ActionL3Key     ebiten.Key
	ActionR3Pad     ebiten.StandardGamepadButton
	ActionR3Key     ebiten.Key
	ActionStartPad  ebiten.StandardGamepadButton
	ActionStartKey  ebiten.Key
	ActionSelectPad ebiten.StandardGamepadButton
	ActionSelectKey ebiten.Key
	Solids          []Rect
	DeathTriggers   []Rect
	Item1Placements []Rect
	EOLT            []Rect
	CpuAvg          float64
	CpuWorst        float64
	CpuMin          float64
	CpuFrames       int
	CpuInit         bool
	StatFrames      int
	FrameStart      time.Time
	TotalFrameMs    float64
	FrameInit       bool
	TBV             bool
	CTB             bool
}

func New_Game() *Engine {
	return &Engine{
		UpdateRate:    60,
		FrameRate:     0,
		MaxFrameSkip:  10,
		Level:         -1,
		ConfirmFrames: 0,
		MaxTPS:        monitorRefreshRate(),
		TBV:           false,
		CTB:           false,
	}
}

func (e *Engine) ChangeSprites(level, cts int) (*ebiten.Image, *ebiten.Image, *ebiten.Image) {
	if level == e.Level {
		return e.FLTS, e.RPG, e.RPG2
	}
	e.FLTS = e.LoadImageSafe("AF/LAF/FTS.png")
	e.RPG = e.LoadImageSafe("AF/LAF/RPG/TSLL" + fmt.Sprint(cts) + ".png")
	e.RPG2 = e.LoadImageSafe("AF/LAF/RPG/TSDL" + fmt.Sprint(cts) + ".png")
	e.Level = level
	return e.FLTS, e.RPG, e.RPG2
}

// ---------------------------------------------------------------------------
// Drawing text and text box with text
// ---------------------------------------------------------------------------
var (
	fontCache  = make(map[string]*text.GoTextFace)
	cacheMutex sync.Mutex
)

func getSystemFontDirs() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{
			filepath.Join(os.Getenv("WINDIR"), "Fonts"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts"),
		}
	case "darwin":
		return []string{
			"/Library/Fonts",
			"/System/Library/Fonts",
			filepath.Join(os.Getenv("HOME"), "Library", "Fonts"),
		}
	case "linux", "freebsd", "openbsd":
		return []string{
			"/usr/share/fonts",
			"/usr/local/share/fonts",
			filepath.Join(os.Getenv("HOME"), ".local", "share", "fonts"),
			filepath.Join(os.Getenv("HOME"), ".fonts"),
		}
	default:
		return []string{}
	}
}

func findFirstValidFont() (string, error) {
	dirs := getSystemFontDirs()
	extensions := []string{".ttf", ".otf", ".ttc"}

	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}

		var foundPath string
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			name := strings.ToLower(d.Name())
			for _, ext := range extensions {
				if strings.HasSuffix(name, ext) {
					foundPath = path
					return filepath.SkipAll
				}
			}
			return nil
		})

		if err == nil && foundPath != "" {
			return foundPath, nil
		}
	}
	return "", os.ErrNotExist
}

func (e *Engine) DrawText(screen *ebiten.Image, msg string, x, y, size int, clr color.Color, fontFileName string) {
	var face *text.GoTextFace
	var err error

	data, err := os.ReadFile(fontFileName)
	if err == nil {
		source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err == nil {
			face = &text.GoTextFace{Source: source, Size: float64(size)}
		}
	}

	if face == nil {
		log.Printf("Custom font '%s' failed (%v). Scanning system fonts...", fontFileName, err)

		systemFontPath, err := findFirstValidFont()
		if err != nil {
			log.Fatalf("Critical: No custom font found and no system fonts detected in standard directories.")
		}

		log.Printf("Using system fallback font: %s", systemFontPath)
		data, err = os.ReadFile(systemFontPath)
		if err != nil {
			log.Fatalf("Critical: Found a font file '%s' but failed to load it: %v", systemFontPath, err)
		}

		source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			log.Fatalf("Critical: Failed to parse font: %v", err)
		}
		face = &text.GoTextFace{Source: source, Size: float64(size)}
	}

	var opts text.DrawOptions
	opts.GeoM.Translate(float64(x), float64(y))
	opts.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, msg, face, &opts)
}

func (e *Engine) DrawWrappedText(screen *ebiten.Image, msg string, x, y, x2, y2, size int, clr color.Color, fontFileName string) {
	data, err := os.ReadFile(fontFileName)
	if err != nil {
		systemFontPath, _ := findFirstValidFont()
		data, _ = os.ReadFile(systemFontPath)
	}
	source, _ := text.NewGoTextFaceSource(bytes.NewReader(data))
	face := &text.GoTextFace{Source: source, Size: float64(size)}

	maxW := float64(x2-x) - 8
	lineHeight := size + 4

	words := strings.Fields(msg)
	var lines []string
	var current string

	for _, word := range words {
		candidate := word
		if current != "" {
			candidate = current + " " + word
		}
		w, _ := text.Measure(candidate, face, 0)
		if w <= maxW {
			current = candidate
		} else {
			if current != "" {
				lines = append(lines, current)
			}
			current = word
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	for i, line := range lines {
		e.DrawText(screen, line, x+4, y+4+i*lineHeight, size, clr, fontFileName)
	}
}

func (e *Engine) SimpleTextBox(screen *ebiten.Image, x, y, x2, y2 int, msg string) {
	if e.CTB || !e.TBV {
		return
	}
	ebitenutil.DrawRect(screen, float64(x), float64(y), float64(x2-x), float64(y2-y), color.RGBA{255, 255, 255, 255})
	ebitenutil.DrawRect(screen, float64(x+2), float64(y+2), float64((x2-x)-4), float64((y2-y)-4), color.RGBA{0, 0, 0, 255})
	e.DrawWrappedText(screen, msg, 3, 503, 1280, 720, 24, color.White, "fonts/PixelOperator8.ttf")
}

// ---------------------------------------------------------------------------
// Programmable Controller Support
// ---------------------------------------------------------------------------
var padButtons = map[string]ebiten.StandardGamepadButton{
	"up":     ebiten.StandardGamepadButtonLeftTop,
	"down":   ebiten.StandardGamepadButtonLeftBottom,
	"left":   ebiten.StandardGamepadButtonLeftLeft,
	"right":  ebiten.StandardGamepadButtonLeftRight,
	"a":      ebiten.StandardGamepadButtonRightBottom,
	"b":      ebiten.StandardGamepadButtonRightRight,
	"x":      ebiten.StandardGamepadButtonRightLeft,
	"y":      ebiten.StandardGamepadButtonRightTop,
	"l1":     ebiten.StandardGamepadButtonFrontTopLeft,
	"r1":     ebiten.StandardGamepadButtonFrontTopRight,
	"l2":     ebiten.StandardGamepadButtonFrontBottomLeft,
	"r2":     ebiten.StandardGamepadButtonFrontBottomRight,
	"l3":     ebiten.StandardGamepadButtonLeftStick,
	"r3":     ebiten.StandardGamepadButtonRightStick,
	"start":  ebiten.StandardGamepadButtonCenterRight,
	"select": ebiten.StandardGamepadButtonCenterLeft,
}

func (e *Engine) Controller_Rebind(D_Left, D_right, D_up, D_down, A, B, X, Y, L1, R1, LT, RT, L3, R3, Start, Select string) {
	e.DpadLeftPad = padButtons[D_Left]
	e.DpadRightPad = padButtons[D_right]
	e.DpadUpPad = padButtons[D_up]
	e.DpadDownPad = padButtons[D_down]
	e.ActionAPad = padButtons[A]
	e.ActionBPad = padButtons[B]
	e.ActionXPad = padButtons[X]
	e.ActionYPad = padButtons[Y]
	e.ActionL1Pad = padButtons[L1]
	e.ActionR1Pad = padButtons[R1]
	e.ActionLTPad = padButtons[LT]
	e.ActionRTPad = padButtons[RT]
	e.ActionL3Pad = padButtons[L3]
	e.ActionR3Pad = padButtons[R3]
	e.ActionSelectPad = padButtons[Select]
	e.ActionStartPad = padButtons[Start]
}

func (e *Engine) ControllerUsage() (dx, dy float64, A, B, X, Y, L1, R1, LT, RT, L3, R3, Start, Select bool) {
	ids := ebiten.GamepadIDs()
	if len(ids) == 0 {
		return
	}
	id := ids[0]
	if ebiten.IsStandardGamepadButtonPressed(id, e.DpadLeftPad) {
		dx = -1
	}
	if ebiten.IsStandardGamepadButtonPressed(id, e.DpadRightPad) {
		dx = 1
	}
	if ebiten.IsStandardGamepadButtonPressed(id, e.DpadUpPad) {
		dy = -1
	}
	if ebiten.IsStandardGamepadButtonPressed(id, e.DpadDownPad) {
		dy = 1
	}
	const threshold = 0.4
	if ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical) < -threshold {
		dy = -1
	}
	if ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical) > threshold {
		dy = 1
	}
	if ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal) < -threshold {
		dx = -1
	}
	if ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal) > threshold {
		dx = 1
	}
	A = ebiten.IsStandardGamepadButtonPressed(id, e.ActionAPad)
	B = ebiten.IsStandardGamepadButtonPressed(id, e.ActionBPad)
	X = ebiten.IsStandardGamepadButtonPressed(id, e.ActionXPad)
	Y = ebiten.IsStandardGamepadButtonPressed(id, e.ActionYPad)
	L1 = ebiten.IsStandardGamepadButtonPressed(id, e.ActionL1Pad)
	R1 = ebiten.IsStandardGamepadButtonPressed(id, e.ActionR1Pad)
	LT = ebiten.IsStandardGamepadButtonPressed(id, e.ActionLTPad)
	RT = ebiten.IsStandardGamepadButtonPressed(id, e.ActionRTPad)
	L3 = ebiten.IsStandardGamepadButtonPressed(id, e.ActionL3Pad)
	R3 = ebiten.IsStandardGamepadButtonPressed(id, e.ActionR3Pad)
	Start = ebiten.IsStandardGamepadButtonPressed(id, e.ActionStartPad)
	Select = ebiten.IsStandardGamepadButtonPressed(id, e.ActionSelectPad)
	return
}

// ---------------------------------------------------------------------------
// Programmable Keyboard Support
// ---------------------------------------------------------------------------
var keyButtons = map[string]ebiten.Key{
	"a":            ebiten.KeyA,
	"b":            ebiten.KeyB,
	"c":            ebiten.KeyC,
	"d":            ebiten.KeyD,
	"e":            ebiten.KeyE,
	"f":            ebiten.KeyF,
	"g":            ebiten.KeyG,
	"h":            ebiten.KeyH,
	"i":            ebiten.KeyI,
	"j":            ebiten.KeyJ,
	"k":            ebiten.KeyK,
	"l":            ebiten.KeyL,
	"m":            ebiten.KeyM,
	"n":            ebiten.KeyN,
	"o":            ebiten.KeyO,
	"p":            ebiten.KeyP,
	"q":            ebiten.KeyQ,
	"r":            ebiten.KeyR,
	"s":            ebiten.KeyS,
	"t":            ebiten.KeyT,
	"u":            ebiten.KeyU,
	"v":            ebiten.KeyV,
	"w":            ebiten.KeyW,
	"x":            ebiten.KeyX,
	"y":            ebiten.KeyY,
	"z":            ebiten.KeyZ,
	"0":            ebiten.KeyDigit0,
	"1":            ebiten.KeyDigit1,
	"2":            ebiten.KeyDigit2,
	"3":            ebiten.KeyDigit3,
	"4":            ebiten.KeyDigit4,
	"5":            ebiten.KeyDigit5,
	"6":            ebiten.KeyDigit6,
	"7":            ebiten.KeyDigit7,
	"8":            ebiten.KeyDigit8,
	"9":            ebiten.KeyDigit9,
	"up":           ebiten.KeyArrowUp,
	"down":         ebiten.KeyArrowDown,
	"left":         ebiten.KeyArrowLeft,
	"right":        ebiten.KeyArrowRight,
	"f1":           ebiten.KeyF1,
	"f2":           ebiten.KeyF2,
	"f3":           ebiten.KeyF3,
	"f4":           ebiten.KeyF4,
	"f5":           ebiten.KeyF5,
	"f6":           ebiten.KeyF6,
	"f7":           ebiten.KeyF7,
	"f8":           ebiten.KeyF8,
	"f9":           ebiten.KeyF9,
	"f10":          ebiten.KeyF10,
	"f11":          ebiten.KeyF11,
	"f12":          ebiten.KeyF12,
	"lshift":       ebiten.KeyShiftLeft,
	"rshift":       ebiten.KeyShiftRight,
	"lctrl":        ebiten.KeyControlLeft,
	"rctrl":        ebiten.KeyControlRight,
	"lalt":         ebiten.KeyAltLeft,
	"ralt":         ebiten.KeyAltRight,
	"space":        ebiten.KeySpace,
	"enter":        ebiten.KeyEnter,
	"escape":       ebiten.KeyEscape,
	"tab":          ebiten.KeyTab,
	"backspace":    ebiten.KeyBackspace,
	"delete":       ebiten.KeyDelete,
	"insert":       ebiten.KeyInsert,
	"home":         ebiten.KeyHome,
	"end":          ebiten.KeyEnd,
	"pageup":       ebiten.KeyPageUp,
	"pagedown":     ebiten.KeyPageDown,
	"comma":        ebiten.KeyComma,
	"period":       ebiten.KeyPeriod,
	"slash":        ebiten.KeySlash,
	"semicolon":    ebiten.KeySemicolon,
	"quote":        ebiten.KeyQuote,
	"bracketleft":  ebiten.KeyBracketLeft,
	"bracketright": ebiten.KeyBracketRight,
	"backslash":    ebiten.KeyBackslash,
	"minus":        ebiten.KeyMinus,
	"equal":        ebiten.KeyEqual,
	"backquote":    ebiten.KeyBackquote,
}

func (e *Engine) Keyboard_Rebind(D_Left, D_right, D_up, D_down, A, B, X, Y, L1, R1, LT, RT, L3, R3, Start, Select string) {
	e.DpadLeftKey = keyButtons[D_Left]
	e.DpadRightKey = keyButtons[D_right]
	e.DpadUpKey = keyButtons[D_up]
	e.DpadDownKey = keyButtons[D_down]
	e.ActionAKey = keyButtons[A]
	e.ActionBKey = keyButtons[B]
	e.ActionXKey = keyButtons[X]
	e.ActionYKey = keyButtons[Y]
	e.ActionL1Key = keyButtons[L1]
	e.ActionR1Key = keyButtons[R1]
	e.ActionLTKey = keyButtons[LT]
	e.ActionRTKey = keyButtons[RT]
	e.ActionL3Key = keyButtons[L3]
	e.ActionR3Key = keyButtons[R3]
	e.ActionSelectKey = keyButtons[Select]
	e.ActionStartKey = keyButtons[Start]
}

func (e *Engine) KeyboardUsage() (dx, dy float64, A, B, X, Y, L1, R1, LT, RT, L3, R3, Start, Select bool) {
	if ebiten.IsKeyPressed(e.DpadLeftKey) {
		dx = -1
	}
	if ebiten.IsKeyPressed(e.DpadRightKey) {
		dx = 1
	}
	if ebiten.IsKeyPressed(e.DpadUpKey) {
		dy = -1
	}
	if ebiten.IsKeyPressed(e.DpadDownKey) {
		dy = 1
	}
	A = ebiten.IsKeyPressed(e.ActionAKey)
	B = ebiten.IsKeyPressed(e.ActionBKey)
	X = ebiten.IsKeyPressed(e.ActionXKey)
	Y = ebiten.IsKeyPressed(e.ActionYKey)
	L1 = ebiten.IsKeyPressed(e.ActionL1Key)
	R1 = ebiten.IsKeyPressed(e.ActionR1Key)
	LT = ebiten.IsKeyPressed(e.ActionLTKey)
	RT = ebiten.IsKeyPressed(e.ActionRTKey)
	L3 = ebiten.IsKeyPressed(e.ActionL3Key)
	R3 = ebiten.IsKeyPressed(e.ActionR3Key)
	Start = ebiten.IsKeyPressed(e.ActionStartKey)
	Select = ebiten.IsKeyPressed(e.ActionSelectKey)
	return
}

// ---------------------------------------------------------------------------
// Resolution
// ---------------------------------------------------------------------------
func (e *Engine) Resolution(windowW, windowH, displayW, displayH int) float64 {
	e.ResolutionW = windowW
	e.ResolutionH = windowH
	scale := math.Min(float64(displayW)/float64(windowW), float64(displayH)/float64(windowH))
	return scale
}

// ---------------------------------------------------------------------------
// Camera
// ---------------------------------------------------------------------------
func (e *Engine) Camera(targetX, targetY, targetW, targetH float64) (float64, float64) {
	tpw := targetW / 2
	tph := targetH / 2
	var camX, camY float64
	if e.CameraMode == 0 {
		camX = e.ToInt(320 - targetX - tpw)
		camY = e.ToInt(180 - targetY - tph)
	}
	return camX, camY
}

func (e *Engine) GetVisibleRange(offsetX, offsetY, screenW, screenH float64) (left, right, top, bottom float64) {
	left = -offsetX
	right = screenW - offsetX
	top = -offsetY
	bottom = screenH - offsetY
	return
}

// ---------------------------------------------------------------------------
// Binary Pack / Unpack
// ---------------------------------------------------------------------------
func PackTable(data []float64) []byte {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.LittleEndian, int32(len(data)))
	for _, v := range data {
		binary.Write(buf, binary.LittleEndian, math.Float64bits(v))
	}
	return buf.Bytes()
}

func UnpackTable(content []byte, pos int) ([]float64, int, error) {
	if pos+4 > len(content) {
		return nil, 0, fmt.Errorf("not enough data for table count at offset %d", pos)
	}
	n := int(int32(binary.LittleEndian.Uint32(content[pos : pos+4])))
	pos += 4
	data := make([]float64, n)
	for i := 0; i < n; i++ {
		if pos+8 > len(content) {
			return nil, 0, fmt.Errorf("not enough data for table element %d", i)
		}
		data[i] = math.Float64frombits(binary.LittleEndian.Uint64(content[pos : pos+8]))
		pos += 8
	}
	return data, pos, nil
}

// ---------------------------------------------------------------------------
// Save / Load
// ---------------------------------------------------------------------------
func ensureDirectoryExists(path string) error {
	path = strings.ReplaceAll(path, "\\", "/")
	path = strings.TrimRight(path, "/")
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	return nil
}

type SaveData struct {
	Version     float64
	File_number float64
	Player      []float64
	World       []float64
	Inventory   []float64
	Flags       []float64
}

func (e *Engine) Save(data *SaveData, directory, filename string) error {
	if err := ensureDirectoryExists(directory); err != nil {
		return fmt.Errorf("error creating directory: %w", err)
	}
	buf := new(bytes.Buffer)
	buf.Write(PackTable([]float64{data.Version}))
	buf.Write(PackTable([]float64{data.File_number}))
	buf.Write(PackTable(data.Player))
	buf.Write(PackTable(data.World))
	buf.Write(PackTable(data.Inventory))
	buf.Write(PackTable(data.Flags))
	fullPath := filepath.Join(directory, filename)
	if err := os.WriteFile(fullPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("error writing file: %w", err)
	}
	return nil
}

func (e *Engine) Load(directory, filename string) (*SaveData, error) {
	fullPath := filepath.Join(directory, filename)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("%s not found: %s", filename, fullPath)
	}
	sd := &SaveData{}
	var pos int
	var err2 error
	ver, pos, err2 := UnpackTable(content, pos)
	if err2 != nil {
		return nil, err2
	}
	sd.Version = ver[0]
	sd.Player, pos, err2 = UnpackTable(content, pos)
	if err2 != nil {
		return nil, err2
	}
	sd.World, pos, err2 = UnpackTable(content, pos)
	if err2 != nil {
		return nil, err2
	}
	sd.Inventory, pos, err2 = UnpackTable(content, pos)
	if err2 != nil {
		return nil, err2
	}
	sd.Flags, _, err2 = UnpackTable(content, pos)
	if err2 != nil {
		return nil, err2
	}
	return sd, nil
}

// ---------------------------------------------------------------------------
// Y-Sorting
// ---------------------------------------------------------------------------
func (e *Engine) YSorting(loo []Drawable) {
	sort.Slice(loo, func(i, j int) bool {
		return loo[i].Y() < loo[j].Y()
	})
}

// ---------------------------------------------------------------------------
// Drawing
// ---------------------------------------------------------------------------
func (e *Engine) DrawObjects(loo []Drawable) {
	for _, obj := range loo {
		obj.Draw(e.Screen, e.CamX, e.CamY)
	}
}

func (e *Engine) DrawToBuffer(buffer *ebiten.Image, fn func(*ebiten.Image)) {
	fn(buffer)
	e.Screen.DrawImage(buffer, nil)
}

// ---------------------------------------------------------------------------
// Game Loop
// ---------------------------------------------------------------------------
func (e *Engine) FPS(frameRate int) {
	if e.MaxTPS > 0 && frameRate > e.MaxTPS {
		frameRate = e.MaxTPS
	}
	e.FrameRate = frameRate
	ebiten.SetTPS(frameRate)
}

func (e *Engine) TPSOptions() []int {
	var opts []int
	for _, r := range []int{30, 60, 90, 120, 144, 180, 240} {
		if r <= e.MaxTPS {
			opts = append(opts, r)
		}
	}
	return opts
}

// ---------------------------------------------------------------------------
// Utilities
// ---------------------------------------------------------------------------
func (e *Engine) ToInt(value float64) float64 {
	return math.Floor(value + 0.5)
}

// ---------------------------------------------------------------------------
// Rectangle Collision
// ---------------------------------------------------------------------------
type CollisionResult struct {
	Hit      bool
	X, Y     float64
	Reaction string
}

func (e *Engine) Rectangles(rects []Rect, hitbox *Rect) CollisionResult {
	var lastReaction string
	for i := 0; i < 4; i++ {
		hR := hitbox.Right()
		hB := hitbox.Bottom()
		found := false
		for _, rect := range rects {
			rR := rect.Right()
			rB := rect.Bottom()
			if hitbox.X < rR && hR > rect.X && hitbox.Y < rB && hB > rect.Y {
				overlapX := math.Min(hR-rect.X, rR-hitbox.X)
				overlapY := math.Min(hB-rect.Y, rB-hitbox.Y)
				if overlapX < overlapY {
					if hitbox.X < rect.X {
						hitbox.X -= overlapX
						lastReaction = "left"
					} else {
						hitbox.X += overlapX
						lastReaction = "right"
					}
				} else {
					if hitbox.Y < rect.Y {
						hitbox.Y -= overlapY
						lastReaction = "top"
					} else {
						hitbox.Y += overlapY
						lastReaction = "bottom"
					}
				}
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	return CollisionResult{lastReaction != "", 0, 0, lastReaction}
}

func (e *Engine) Overlap(rects []Rect, hitbox Rect) bool {
	hR := hitbox.Right()
	hB := hitbox.Bottom()
	for _, rect := range rects {
		rR := rect.Right()
		rB := rect.Bottom()
		if hitbox.X < rR && hR > rect.X && hitbox.Y < rB && hB > rect.Y {
			return true
		}
	}
	return false
}

type Interactable interface {
	GetID() string
	GetHB() Rect
}

func (e *Engine) FindOverlap(hitbox Rect) Interactable {
	hR := hitbox.Right()
	hB := hitbox.Bottom()
	for _, o := range e.AllObjects {
		ii, ok := o.(Interactable)
		if !ok {
			continue
		}
		hb := ii.GetHB()
		rR := hb.Right()
		rB := hb.Bottom()
		if hitbox.X < rR && hR > hb.X && hitbox.Y < rB && hB > hb.Y {
			return ii
		}
	}
	return nil
}

func (e *Engine) FindAllOverlaps(hitbox Rect) []Interactable {
	var results []Interactable
	hR := hitbox.Right()
	hB := hitbox.Bottom()
	for _, o := range e.AllObjects {
		ii, ok := o.(Interactable)
		if !ok {
			continue
		}
		r := ii.GetHB()
		rR := r.Right()
		rB := r.Bottom()
		if hitbox.X < rR && hR > r.X && hitbox.Y < rB && hB > r.Y {
			results = append(results, ii)
		}
	}
	return results
}

// ---------------------------------------------------------------------------
// Meta Text File Maker
// ---------------------------------------------------------------------------
var validDestinations = map[string]bool{
	"Desktop": true, "Music": true, "Pictures": true,
	"Videos": true, "Documents": true, "Evil_folder": true,
	"Good_folder": true,
}

func homeDir() string {
	if runtime.GOOS == "windows" {
		return os.Getenv("USERPROFILE")
	}
	return os.Getenv("HOME")
}

func resolveMessagePath(fn, destination string) (string, error) {
	tfn := fn + ".txt"
	if destination == "Game_folder" {
		return fn, nil
	}
	if validDestinations[destination] {
		base := filepath.Join(homeDir(), destination)
		if err := os.MkdirAll(base, 0o755); err != nil {
			return "", err
		}
		return filepath.Join(base, tfn), nil
	}
	return "", fmt.Errorf("invalid location: %s (use Desktop, Music, Pictures, Videos, Documents, Evil_folder, Good_folder, or Game_folder)", destination)
}

func (e *Engine) Message(fn, name string, sentences []string, destination string) error {
	ffp, err := resolveMessagePath(fn, destination)
	if err != nil {
		log.Println("Invalid Location:", err)
		return err
	}
	var buf bytes.Buffer
	buf.WriteString(name)
	for _, s := range sentences {
		buf.WriteString("\n" + s)
	}
	if err := os.WriteFile(ffp, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	openFile(ffp)
	return nil
}

func (e *Engine) MessageSilent(fn, name string, sentences []string, destination string) error {
	ffp, err := resolveMessagePath(fn, destination)
	if err != nil {
		log.Println("Invalid Location:", err)
		return err
	}
	var buf bytes.Buffer
	buf.WriteString(name)
	for _, s := range sentences {
		buf.WriteString("\n" + s)
	}
	if err := os.WriteFile(ffp, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	return nil
}

func openFile(path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("Could not open file: %s\nSaved to: %s", err, path)
	}
}

// ---------------------------------------------------------------------------
// Image Loading
// ---------------------------------------------------------------------------
func normalizePath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if len(p) >= 2 && p[1] == ':' {
		p = p[3:]
	}
	p = strings.TrimLeft(p, "/")
	return p
}

func (e *Engine) LoadImageSafe(imagePath string) *ebiten.Image {
	imagePath = normalizePath(imagePath)
	fallbackPath := "AF/LAF/MTTS.png"

	if _, err := os.Stat(imagePath); err == nil {
		img, _, err := ebitenutil.NewImageFromFile(imagePath)
		if err == nil {
			return img
		}
	}
	if _, err := os.Stat(fallbackPath); err == nil {
		img, _, err := ebitenutil.NewImageFromFile(fallbackPath)
		if err == nil {
			return img
		}
	}
	img := ebiten.NewImage(16, 16)
	img.Fill(color.RGBA{255, 0, 255, 255})
	log.Printf("Warning: Loaded emergency placeholder for %s", imagePath)
	return img
}

// ---------------------------------------------------------------------------
// Quad Cache
// ---------------------------------------------------------------------------
type QuadCache struct {
	Quads []image.Rectangle
}

func (e *Engine) InitQuadCache(img *ebiten.Image, tileSize int, cache *QuadCache) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	cols := w / tileSize
	rows := h / tileSize
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			cache.Quads = append(cache.Quads, image.Rect(
				x*tileSize, y*tileSize,
				(x+1)*tileSize, (y+1)*tileSize,
			))
		}
	}
}

// ---------------------------------------------------------------------------
// Table Equality
// ---------------------------------------------------------------------------
func (e *Engine) TablesEqual(t1, t2 []float64) bool {
	if len(t1) != len(t2) {
		return false
	}
	for i := range t1 {
		if t1[i] != t2[i] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// RAM / CPU / Object Counters
// ---------------------------------------------------------------------------
type memstats struct {
	Alloc uint64
}

func memUsage() (kb, mb, gb float64) {
	var m memstats
	if runtime.GOOS == "linux" {
		data, err := os.ReadFile("/proc/self/statm")
		if err == nil {
			var resident int64
			fmt.Sscanf(string(data), "%d %d", &m.Alloc, &resident)
			kb = float64(resident)
		}
	} else if runtime.GOOS == "windows" {
		kb = windowsMemUsage()
	}
	mb = kb / 1024
	gb = mb / 1024
	return
}

func windowsMemUsage() float64 {
	type memoryStatusEx struct {
		DwLength                uint32
		DwMemoryLoad            uint32
		UllTotalPhys            uint64
		UllAvailPhys            uint64
		UllTotalPage            uint64
		UllAvailPage            uint64
		UllTotalPageFile        uint64
		UllAvailPageFile        uint64
		UllTotalVirtual         uint64
		UllAvailVirtual         uint64
		UllAvailVirtualExtended uint64
		DwAvailablePageFile     uint32
	}
	var stat memoryStatusEx
	stat.DwLength = uint32(unsafe.Sizeof(stat))
	return 0
}

/*
This is meant to track whether the frames are being skipped, how much of the CPU the code is using,
and what state the code is pretty much in in terms of the budget.
*/
func (e *Engine) StatLog(fps int, tbl []Drawable) {
	e.StatFrames++
	if e.StatFrames < fps {
		return
	}
	e.StatFrames = 0
	kb, mb, gb := memUsage()
	switch {
	case gb >= 1:
		log.Printf("RAM: %.4f GB", gb)
	case mb >= 1:
		log.Printf("RAM: %.3f MB", mb)
	default:
		log.Printf("RAM: %.2f KB", kb)
	}
	budgetMs := 1000.0 / float64(fps)
	codeMs := e.UpdateMs + e.DrawMs
	overheadMs := e.TotalFrameMs - codeMs
	const alpha = 0.05
	if !e.CpuInit {
		e.CpuAvg = codeMs
		e.CpuMin = codeMs
		e.CpuInit = true
	} else {
		e.CpuAvg += alpha * (codeMs - e.CpuAvg)
		if codeMs < e.CpuMin {
			e.CpuMin = codeMs
		}
	}
	if codeMs > e.CpuWorst {
		e.CpuWorst = codeMs
	}
	codePct := (e.CpuAvg / budgetMs) * 100
	totalPct := (e.TotalFrameMs / budgetMs) * 100
	status := "GOOD"
	switch {
	case totalPct > 115:
		status = "FRAME DROPPED"
	case codePct >= 500:
		status = "At this point you must be trying to be unoptimized but that's okay I heard it's the cool thing to do"
	case codePct >= 400:
		status = "Okay this is getting ridiculous"
	case codePct >= 250:
		status = "At this point you're trying to get all of my dialogue"
	case codePct >= 200:
		status = "May the god Emperor have mercy on us all"
	case codePct >= 160:
		status = "Start praying to the Omnissiah"
	case codePct >= 120:
		status = "Call the orcs For their WAAAGH"
	case codePct >= 100:
		status = "OVER Budget"
	case codePct >= 70:
		status = "Budget concerns"
	case codePct >= 30:
		status = "OK"
	}
	log.Printf("FRAME: %.2fms total (%.0f%%) | code: %.2fms (%.0f%%) | overhead: %.2fms | min: %.2fms | worst: %.2fms | %s",
		e.TotalFrameMs, totalPct,
		e.CpuAvg, codePct,
		overheadMs,
		e.CpuMin, e.CpuWorst,
		status)
	log.Printf("OBJECTS: %d | FPS: %.1f", len(tbl), ebiten.ActualFPS())
	e.CpuWorst = 0
	e.CpuMin = 1e9
}
