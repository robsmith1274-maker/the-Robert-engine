package Robert

import "github.com/hajimehoshi/ebiten/v2"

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

func (e *Engine) Keyboard_Rebind(D_Left, D_right, D_up, D_down, button1, button2, button3, Y, L1, R1, LT, RT, L3, R3, Start, Select string) {
	e.DpadLeftKey = keyButtons[D_Left]
	e.DpadRightKey = keyButtons[D_right]
	e.DpadUpKey = keyButtons[D_up]
	e.DpadDownKey = keyButtons[D_down]
	e.ActionAKey = keyButtons[button1]
	e.ActionBKey = keyButtons[button2]
	e.ActionXKey = keyButtons[button3]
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
