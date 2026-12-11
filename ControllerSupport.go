package Robert

import "github.com/hajimehoshi/ebiten/v2"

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
