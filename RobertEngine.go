package main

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
type RobertEngine struct {
	ResolutionW       int
	ResolutionH       int
	Screen            *ebiten.Image // set each frame in Draw
	LCX, LCY          bool
	SCX, SCY          float64
	CameraMode        int
	UpdateRate        int
	FrameRate         int
	MaxFrameSkip      int
	UpdateMs          float64
	DrawMs            float64
	CamX              float64
	CamY              float64
	CurrentTileset    int
	level             int
	FLTS              *ebiten.Image
	RPG               *ebiten.Image
	RPG2              *ebiten.Image
	maxTPS            int
	LTFR              bool
	confirmFrames     int
	allObjects        []Drawable
	dpadUpPad         ebiten.StandardGamepadButton
	dpadUpKey         ebiten.Key
	dpadDownPad       ebiten.StandardGamepadButton
	dpadDownKey       ebiten.Key
	dpadRightPad      ebiten.StandardGamepadButton
	dpadRightKey      ebiten.Key
	dpadleftPad       ebiten.StandardGamepadButton
	dpadleftKey       ebiten.Key
	action_A_Pad      ebiten.StandardGamepadButton
	action_A_Key      ebiten.Key
	action_B_Pad      ebiten.StandardGamepadButton
	action_B_Key      ebiten.Key
	action_X_Pad      ebiten.StandardGamepadButton
	action_X_Key      ebiten.Key
	action_Y_Pad      ebiten.StandardGamepadButton
	action_Y_Key      ebiten.Key
	action_L1_Pad     ebiten.StandardGamepadButton
	action_L1_Key     ebiten.Key
	action_LT_Pad     ebiten.StandardGamepadButton
	action_LT_Key     ebiten.Key
	action_R1_Pad     ebiten.StandardGamepadButton
	action_R1_Key     ebiten.Key
	action_RT_Pad     ebiten.StandardGamepadButton
	action_RT_Key     ebiten.Key
	action_L3_Pad     ebiten.StandardGamepadButton
	action_L3_Key     ebiten.Key
	action_R3_Pad     ebiten.StandardGamepadButton
	action_R3_Key     ebiten.Key
	action_Start_Pad  ebiten.StandardGamepadButton
	action_Start_Key  ebiten.Key
	action_Select_Pad ebiten.StandardGamepadButton
	action_Select_Key ebiten.Key
	solids            []Rect
	DeathTriggers     []Rect
	Item1Placements   []Rect
	EOLT              []Rect
	cpuAvg            float64
	cpuWorst          float64
	cpuMin            float64
	cpuFrames         int
	cpuInit           bool
	statFrames        int
	frameStart        time.Time
	totalFrameMs      float64
	frameInit         bool
	TBV               bool
	CTB               bool
}

func New_Game() *RobertEngine {
	return &RobertEngine{
		UpdateRate:    60,
		FrameRate:     0,
		MaxFrameSkip:  10,
		level:         -1, // force first ChangeSprites call to load
		confirmFrames: 0,
		maxTPS:        monitorRefreshRate(),
		TBV:           false,
		CTB:           false,
	}
}

func (e *RobertEngine) ChangeSprites(level, cts int) (*ebiten.Image, *ebiten.Image, *ebiten.Image) {
	if level == e.level {
		return e.FLTS, e.RPG, e.RPG2
	}
	e.FLTS = e.LoadImageSafe("AF/LAF/FTS.png")
	e.RPG = e.LoadImageSafe("AF/LAF/RPG/TSLL" + fmt.Sprint(cts) + ".png")
	e.RPG2 = e.LoadImageSafe("AF/LAF/RPG/TSDL" + fmt.Sprint(cts) + ".png")
	e.level = level
	return e.FLTS, e.RPG, e.RPG2
}

// ---------------------------------------------------------------------------
// Drawing text and text box with text
// ---------------------------------------------------------------------------
var (
	fontCache  = make(map[string]*text.GoTextFace)
	cacheMutex sync.Mutex
	// Replace with your actual embedded font data
	defaultFontData = []byte{} // Put your default font bytes here if not embedding
)

// getSystemFontDirs returns standard font directories for the current OS This covers Windows, macOS, and ALL Linux distros (Arch, Fedora, Ubuntu, etc.).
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
		// Standard Fontconfig directories used by ALL major distros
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

// findFirstValidFont scans system directories for the first valid .ttf, .otf, or .ttc file.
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

/*
This function just draws text you input at any x, y position you want
You can even change the size if that's what you want And you can change the color
And a new thing is that if the font is non-existent that is no longer a concern because it will use a system font
Whichever one really Exists first So realistically People won't have to deal with any Major problems really
*/
func (e *RobertEngine) DrawText(screen *ebiten.Image, msg string, x, y, size int, clr color.Color, fontFileName string) {
	var face *text.GoTextFace
	var err error

	// 1. Attempt to load the specified custom font
	data, err := os.ReadFile(fontFileName)
	if err == nil {
		source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err == nil {
			face = &text.GoTextFace{Source: source, Size: float64(size)}
		}
	}

	if face == nil {
		log.Printf("Custom font '%s' failed (%v). Scanning system fonts...", fontFileName, err)

		// 2. Fallback: Scan standard system directories for ANY valid font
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

/*
This function was created for the text box and that is where it shall remain
*/
func (e *RobertEngine) DrawWrappedText(screen *ebiten.Image, msg string, x, y, x2, y2, size int, clr color.Color, fontFileName string) {
	// Load the face once for measuring
	data, err := os.ReadFile(fontFileName)
	if err != nil {
		systemFontPath, _ := findFirstValidFont()
		data, _ = os.ReadFile(systemFontPath)
	}
	source, _ := text.NewGoTextFaceSource(bytes.NewReader(data))
	face := &text.GoTextFace{Source: source, Size: float64(size)}

	maxW := float64(x2-x) - 8 // small padding inside the box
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
	// Draw each line using your existing DrawText
	for i, line := range lines {
		e.DrawText(screen, line, x+4, y+4+i*lineHeight, size, clr, fontFileName)
	}
}

/*
The simple text box is meant to show a simple text box No character sprite,
just simply a fairly decent system that will in fact be put to good work
*/
func (e *RobertEngine) simple_text_box(screen *ebiten.Image, x, y, x2, y2 int, msg string) {
	if e.CTB == true || e.TBV == false {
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

// Controller mapping
func (e *RobertEngine) Controller_Rebind(D_Left, D_right, D_up, D_down, A, B, X, Y, L1, R1, LT, RT, L3, R3, Start, Select string) {
	e.dpadleftPad = padButtons[D_Left]
	e.dpadRightPad = padButtons[D_right]
	e.dpadUpPad = padButtons[D_up]
	e.dpadDownPad = padButtons[D_down]
	e.action_A_Pad = padButtons[A]
	e.action_B_Pad = padButtons[B]
	e.action_X_Pad = padButtons[X]
	e.action_Y_Pad = padButtons[Y]
	e.action_L1_Pad = padButtons[L1]
	e.action_R1_Pad = padButtons[R1]
	e.action_LT_Pad = padButtons[LT]
	e.action_RT_Pad = padButtons[RT]
	e.action_L3_Pad = padButtons[L3]
	e.action_R3_Pad = padButtons[R3]
	e.action_Select_Pad = padButtons[Select]
	e.action_Start_Pad = padButtons[Start]
}

// Controller Usage
func (e *RobertEngine) ControllerUsage() (dx, dy float64, A, B, X, Y, L1, R1, LT, RT, L3, R3, Start, Select bool) {
	ids := ebiten.GamepadIDs()
	if len(ids) == 0 {
		return
	}
	id := ids[0]
	// D-pad
	if ebiten.IsStandardGamepadButtonPressed(id, e.dpadleftPad) {
		dx = -1
	}
	if ebiten.IsStandardGamepadButtonPressed(id, e.dpadRightPad) {
		dx = 1
	}
	if ebiten.IsStandardGamepadButtonPressed(id, e.dpadUpPad) {
		dy = -1
	}
	if ebiten.IsStandardGamepadButtonPressed(id, e.dpadDownPad) {
		dy = 1
	}
	// Left stick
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
	// Face buttons
	A = ebiten.IsStandardGamepadButtonPressed(id, e.action_A_Pad)
	B = ebiten.IsStandardGamepadButtonPressed(id, e.action_B_Pad)
	X = ebiten.IsStandardGamepadButtonPressed(id, e.action_X_Pad)
	Y = ebiten.IsStandardGamepadButtonPressed(id, e.action_Y_Pad)
	// Shoulders
	L1 = ebiten.IsStandardGamepadButtonPressed(id, e.action_L1_Pad)
	R1 = ebiten.IsStandardGamepadButtonPressed(id, e.action_R1_Pad)
	// Triggers (analog, but returning bool for now)
	LT = ebiten.IsStandardGamepadButtonPressed(id, e.action_LT_Pad)
	RT = ebiten.IsStandardGamepadButtonPressed(id, e.action_RT_Pad)
	// Stick clicks
	L3 = ebiten.IsStandardGamepadButtonPressed(id, e.action_L3_Pad)
	R3 = ebiten.IsStandardGamepadButtonPressed(id, e.action_R3_Pad)
	// System buttons
	Start = ebiten.IsStandardGamepadButtonPressed(id, e.action_Start_Pad)
	Select = ebiten.IsStandardGamepadButtonPressed(id, e.action_Select_Pad)
	return
}

// ---------------------------------------------------------------------------
// Programmable Keyboard Support
// ---------------------------------------------------------------------------
var keyButtons = map[string]ebiten.Key{
	// Letters
	"a": ebiten.KeyA,
	"b": ebiten.KeyB,
	"c": ebiten.KeyC,
	"d": ebiten.KeyD,
	"e": ebiten.KeyE,
	"f": ebiten.KeyF,
	"g": ebiten.KeyG,
	"h": ebiten.KeyH,
	"i": ebiten.KeyI,
	"j": ebiten.KeyJ,
	"k": ebiten.KeyK,
	"l": ebiten.KeyL,
	"m": ebiten.KeyM,
	"n": ebiten.KeyN,
	"o": ebiten.KeyO,
	"p": ebiten.KeyP,
	"q": ebiten.KeyQ,
	"r": ebiten.KeyR,
	"s": ebiten.KeyS,
	"t": ebiten.KeyT,
	"u": ebiten.KeyU,
	"v": ebiten.KeyV,
	"w": ebiten.KeyW,
	"x": ebiten.KeyX,
	"y": ebiten.KeyY,
	"z": ebiten.KeyZ,
	// Numbers
	"0": ebiten.KeyDigit0,
	"1": ebiten.KeyDigit1,
	"2": ebiten.KeyDigit2,
	"3": ebiten.KeyDigit3,
	"4": ebiten.KeyDigit4,
	"5": ebiten.KeyDigit5,
	"6": ebiten.KeyDigit6,
	"7": ebiten.KeyDigit7,
	"8": ebiten.KeyDigit8,
	"9": ebiten.KeyDigit9,
	// Arrows
	"up":    ebiten.KeyArrowUp,
	"down":  ebiten.KeyArrowDown,
	"left":  ebiten.KeyArrowLeft,
	"right": ebiten.KeyArrowRight,
	// Function keys
	"f1":  ebiten.KeyF1,
	"f2":  ebiten.KeyF2,
	"f3":  ebiten.KeyF3,
	"f4":  ebiten.KeyF4,
	"f5":  ebiten.KeyF5,
	"f6":  ebiten.KeyF6,
	"f7":  ebiten.KeyF7,
	"f8":  ebiten.KeyF8,
	"f9":  ebiten.KeyF9,
	"f10": ebiten.KeyF10,
	"f11": ebiten.KeyF11,
	"f12": ebiten.KeyF12,
	// Modifiers
	"lshift": ebiten.KeyShiftLeft,
	"rshift": ebiten.KeyShiftRight,
	"lctrl":  ebiten.KeyControlLeft,
	"rctrl":  ebiten.KeyControlRight,
	"lalt":   ebiten.KeyAltLeft,
	"ralt":   ebiten.KeyAltRight,
	// Special
	"space":     ebiten.KeySpace,
	"enter":     ebiten.KeyEnter,
	"escape":    ebiten.KeyEscape,
	"tab":       ebiten.KeyTab,
	"backspace": ebiten.KeyBackspace,
	"delete":    ebiten.KeyDelete,
	"insert":    ebiten.KeyInsert,
	"home":      ebiten.KeyHome,
	"end":       ebiten.KeyEnd,
	"pageup":    ebiten.KeyPageUp,
	"pagedown":  ebiten.KeyPageDown,
	// Punctuation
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

// Keyboard mapping
func (e *RobertEngine) Keyboard_Rebind(D_Left, D_right, D_up, D_down, A, B, X, Y, L1, R1, LT, RT, L3, R3, Start, Select string) {
	e.dpadleftKey = keyButtons[D_Left]
	e.dpadRightKey = keyButtons[D_right]
	e.dpadUpKey = keyButtons[D_up]
	e.dpadDownKey = keyButtons[D_down]
	e.action_A_Key = keyButtons[A]
	e.action_B_Key = keyButtons[B]
	e.action_X_Key = keyButtons[X]
	e.action_Y_Key = keyButtons[Y]
	e.action_L1_Key = keyButtons[L1]
	e.action_R1_Key = keyButtons[R1]
	e.action_LT_Key = keyButtons[LT]
	e.action_RT_Key = keyButtons[RT]
	e.action_L3_Key = keyButtons[L3]
	e.action_R3_Key = keyButtons[R3]
	e.action_Select_Key = keyButtons[Select]
	e.action_Start_Key = keyButtons[Start]
}

// Keyboard Usage
func (e *RobertEngine) KeyboardUsage() (dx, dy float64, A, B, X, Y, L1, R1, LT, RT, L3, R3, Start, Select bool) {
	// D-pad
	if ebiten.IsKeyPressed(e.dpadleftKey) {
		dx = -1
	}
	if ebiten.IsKeyPressed(e.dpadRightKey) {
		dx = 1
	}
	if ebiten.IsKeyPressed(e.dpadUpKey) {
		dy = -1
	}
	if ebiten.IsKeyPressed(e.dpadDownKey) {
		dy = 1
	}
	// Face buttons
	A = ebiten.IsKeyPressed(e.action_A_Key)
	B = ebiten.IsKeyPressed(e.action_B_Key)
	X = ebiten.IsKeyPressed(e.action_X_Key)
	Y = ebiten.IsKeyPressed(e.action_Y_Key)
	// Shoulders
	L1 = ebiten.IsKeyPressed(e.action_L1_Key)
	R1 = ebiten.IsKeyPressed(e.action_R1_Key)
	// Triggers
	LT = ebiten.IsKeyPressed(e.action_LT_Key)
	RT = ebiten.IsKeyPressed(e.action_RT_Key)
	// Stick clicks
	L3 = ebiten.IsKeyPressed(e.action_L3_Key)
	R3 = ebiten.IsKeyPressed(e.action_R3_Key)
	// System buttons
	Start = ebiten.IsKeyPressed(e.action_Start_Key)
	Select = ebiten.IsKeyPressed(e.action_Select_Key)
	return
}

// ---------------------------------------------------------------------------
// Resolution
// ---------------------------------------------------------------------------
func (e *RobertEngine) Resolution(windowW, windowH, displayW, displayH int) float64 {
	e.ResolutionW = windowW
	e.ResolutionH = windowH
	scale := math.Min(float64(displayW)/float64(windowW), float64(displayH)/float64(windowH))
	return scale
}

// ---------------------------------------------------------------------------
// Camera
// ---------------------------------------------------------------------------
func (e *RobertEngine) Camera(targetX, targetY, targetW, targetH float64) (float64, float64) {
	tpw := targetW / 2
	tph := targetH / 2
	var camX, camY float64
	if e.CameraMode == 0 {
		camX = e.ToInt(320 - targetX - tpw)
		camY = e.ToInt(180 - targetY - tph)
	}
	return camX, camY
}

func (e *RobertEngine) GetVisibleRange(offsetX, offsetY, screenW, screenH float64) (left, right, top, bottom float64) {
	left = -offsetX
	right = screenW - offsetX
	top = -offsetY
	bottom = screenH - offsetY
	return
}

// ---------------------------------------------------------------------------
// Binary Pack / Unpack (same format as before: [i4 count][d * count])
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
	Version     float64 // e.g. 1.0 -- bump when layout changes
	File_number float64
	Player      []float64 // position, health, etc.
	World       []float64 // world state
	Inventory   []float64 // length-prefixed items
	Flags       []float64 // booleans as 0/1
}

func (e *RobertEngine) Save(data *SaveData, directory, filename string) error {
	if err := ensureDirectoryExists(directory); err != nil {
		return fmt.Errorf("error creating directory: %w", err)
	}
	// -------------------------------------------------------------------------
	buf := new(bytes.Buffer)
	buf.Write(PackTable([]float64{data.Version}))
	buf.Write(PackTable([]float64{data.File_number}))
	buf.Write(PackTable(data.Player))
	buf.Write(PackTable(data.World))
	buf.Write(PackTable(data.Inventory))
	buf.Write(PackTable(data.Flags))
	// -------------------------------------------------------------------------
	fullPath := filepath.Join(directory, filename)
	if err := os.WriteFile(fullPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("error writing file: %w", err)
	}
	return nil
}

func (e *RobertEngine) Load(directory, filename string) (*SaveData, error) {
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
// YSortable is the interface objects in the list must satisfy for Y-sorting.

func (e *RobertEngine) YSorting(loo []Drawable) {
	sort.Slice(loo, func(i, j int) bool {
		return loo[i].Y() < loo[j].Y()
	})
}

// ---------------------------------------------------------------------------
// drawing
// ---------------------------------------------------------------------------
func (e *RobertEngine) DrawObjects(loo []Drawable) {
	for _, obj := range loo {
		obj.Draw(e.Screen, e.CamX, e.CamY)
	}
}

// This one probably is going to go unused.
func (e *RobertEngine) DrawToBuffer(buffer *ebiten.Image, fn func(*ebiten.Image)) {
	fn(buffer)
	e.Screen.DrawImage(buffer, nil) // blit buffer → screen
}

// ---------------------------------------------------------------------------
// Game Loop (Ebitengine-native)
// ---------------------------------------------------------------------------
// SetRate configures the update rate
func (e *RobertEngine) FPS(frameRate int) {
	if e.maxTPS > 0 && frameRate > e.maxTPS {
		frameRate = e.maxTPS
	}
	e.FrameRate = frameRate
	ebiten.SetTPS(frameRate)
}

func (e *RobertEngine) TPSOptions() []int {
	var opts []int
	for _, r := range []int{30, 60, 90, 120, 144, 180, 240} {
		if r <= e.maxTPS {
			opts = append(opts, r)
		}
	}
	return opts
}

// ---------------------------------------------------------------------------
// Utilities
// ---------------------------------------------------------------------------
// ToInt is the Lua "make integers be there" helper.
func (e *RobertEngine) ToInt(value float64) float64 {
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

func (e *RobertEngine) Rectangles(rects []Rect, hitbox *Rect) CollisionResult {
	var lastReaction string
	for i := 0; i < 4; i++ { // max 4 iterations to prevent infinite loops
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

// Overlap checks if hitbox overlaps any rect in the slice.
func (e *RobertEngine) Overlap(rects []Rect, hitbox Rect) bool {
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

func (e *RobertEngine) FindOverlap(hitbox Rect) Interactable {
	hR := hitbox.Right()
	hB := hitbox.Bottom()
	for _, o := range e.allObjects {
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

// ---------------------------------------------------------
func (e *RobertEngine) FindAllOverlaps(hitbox Rect) []Interactable {
	var results []Interactable
	hR := hitbox.Right()
	hB := hitbox.Bottom()
	for _, o := range e.allObjects {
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

func (e *RobertEngine) Message(fn, name string, sentences []string, destination string) error {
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
	// Open with default application
	openFile(ffp)
	return nil
}

func (e *RobertEngine) MessageSilent(fn, name string, sentences []string, destination string) error {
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
// Image Loading (with fallback)
// ---------------------------------------------------------------------------

func normalizePath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	// Strip drive letter prefix like "C:/"
	if len(p) >= 2 && p[1] == ':' {
		p = p[3:] // skip "C:/"
	}
	p = strings.TrimLeft(p, "/")
	return p
}

func (e *RobertEngine) LoadImageSafe(imagePath string) *ebiten.Image {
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
// Quad Cache (sprite sheet tile grid)
// ---------------------------------------------------------------------------

// QuadCache stores source rectangles for a tile grid on a sprite sheet.
type QuadCache struct {
	Quads []image.Rectangle
}

func (e *RobertEngine) InitQuadCache(img *ebiten.Image, tileSize int, cache *QuadCache) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	cols := w / tileSize
	rows := h / tileSize
	id := 0
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			cache.Quads = append(cache.Quads, image.Rect(
				x*tileSize, y*tileSize,
				(x+1)*tileSize, (y+1)*tileSize,
			))
			id++
		}
	}
}

// ---------------------------------------------------------------------------
// Table Equality
// ---------------------------------------------------------------------------

func (e *RobertEngine) TablesEqual(t1, t2 []float64) bool {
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
	// On Linux, read /proc/self/statm; on Windows, use GlobalMemoryStatusEx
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

// windowsMemUsage uses the Windows API to get working set size.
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
	// Call GlobalMemoryStatusEx via syscall
	// (simplified: use /proc on Linux, basic on others)
	return 0
}
func (e *RobertEngine) StatLog(fps int, tbl []Drawable) {
	e.statFrames++
	if e.statFrames < fps {
		return
	}
	e.statFrames = 0

	// RAM
	kb, mb, gb := memUsage()
	switch {
	case gb >= 1:
		log.Printf("RAM: %.4f GB", gb)
	case mb >= 1:
		log.Printf("RAM: %.3f MB", mb)
	default:
		log.Printf("RAM: %.2f KB", kb)
	}

	// Frame budget
	budgetMs := 1000.0 / float64(fps)
	codeMs := e.UpdateMs + e.DrawMs
	overheadMs := e.totalFrameMs - codeMs

	// CPU EMA (your existing logic)
	const alpha = 0.05
	if !e.cpuInit {
		e.cpuAvg = codeMs
		e.cpuMin = codeMs
		e.cpuInit = true
	} else {
		e.cpuAvg += alpha * (codeMs - e.cpuAvg)
		if codeMs < e.cpuMin {
			e.cpuMin = codeMs
		}
	}
	if codeMs > e.cpuWorst {
		e.cpuWorst = codeMs
	}

	// Status based on CODE % of budget (the part you control)
	codePct := (e.cpuAvg / budgetMs) * 100
	// Status based on TOTAL % of budget (catches dropped frames)
	totalPct := (e.totalFrameMs / budgetMs) * 100

	status := "GOOD"
	switch {
	case totalPct > 115:
		status = "FRAME DROPPED"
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
		e.totalFrameMs, totalPct,
		e.cpuAvg, codePct,
		overheadMs,
		e.cpuMin, e.cpuWorst,
		status)

	log.Printf("OBJECTS: %d | FPS: %.1f", len(tbl), ebiten.ActualFPS())

	e.cpuWorst = 0
	e.cpuMin = 1e9
}
