package game

import (
	"bnszs-data/models"
)

// KeyCap 模型
type KeyCap struct {
	models.Record
	KeyCode              KeyCapKeyCode `bns:"key-code;key:true;required:true;max:0" json:"key-code" xml:"key-code,attr"`
	Name                 string `bns:"name;max:0" json:"name" xml:"name,attr"`
	ShortName            string `bns:"short-name;max:0" json:"short-name" xml:"short-name,attr"`
	Image                string `bns:"image;max:0" json:"image" xml:"image,attr"`
	Icon                 models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	ScrollImageset       string `bns:"scroll-imageset;max:70" json:"scroll-imageset" xml:"scroll-imageset,attr"`
	ScrollImagesetScale  float32 `bns:"scroll-imageset-scale;max:0;default:1.0" json:"scroll-imageset-scale" xml:"scroll-imageset-scale,attr"`
}

// 指定表名
func (KeyCap) TableName() string {
	return "KeyCapData.xml"
}

// 指定版本
func (KeyCap) TableVersion() string {
	return "0.13"
}


// KeyCapKeyCode 枚举类型定义
type KeyCapKeyCode string

const (
	KeyCapKeyCode_NONE KeyCapKeyCode = "none"
	KeyCapKeyCode_0 KeyCapKeyCode = "0"
	KeyCapKeyCode_1 KeyCapKeyCode = "1"
	KeyCapKeyCode_2 KeyCapKeyCode = "2"
	KeyCapKeyCode_3 KeyCapKeyCode = "3"
	KeyCapKeyCode_4 KeyCapKeyCode = "4"
	KeyCapKeyCode_5 KeyCapKeyCode = "5"
	KeyCapKeyCode_6 KeyCapKeyCode = "6"
	KeyCapKeyCode_7 KeyCapKeyCode = "7"
	KeyCapKeyCode_8 KeyCapKeyCode = "8"
	KeyCapKeyCode_9 KeyCapKeyCode = "9"
	KeyCapKeyCode_NUMPAD_0 KeyCapKeyCode = "numpad-0"
	KeyCapKeyCode_NUMPAD_1 KeyCapKeyCode = "numpad-1"
	KeyCapKeyCode_NUMPAD_2 KeyCapKeyCode = "numpad-2"
	KeyCapKeyCode_NUMPAD_3 KeyCapKeyCode = "numpad-3"
	KeyCapKeyCode_NUMPAD_4 KeyCapKeyCode = "numpad-4"
	KeyCapKeyCode_NUMPAD_5 KeyCapKeyCode = "numpad-5"
	KeyCapKeyCode_NUMPAD_6 KeyCapKeyCode = "numpad-6"
	KeyCapKeyCode_NUMPAD_7 KeyCapKeyCode = "numpad-7"
	KeyCapKeyCode_NUMPAD_8 KeyCapKeyCode = "numpad-8"
	KeyCapKeyCode_NUMPAD_9 KeyCapKeyCode = "numpad-9"
	KeyCapKeyCode_F1 KeyCapKeyCode = "f1"
	KeyCapKeyCode_F2 KeyCapKeyCode = "f2"
	KeyCapKeyCode_F3 KeyCapKeyCode = "f3"
	KeyCapKeyCode_F4 KeyCapKeyCode = "f4"
	KeyCapKeyCode_F5 KeyCapKeyCode = "f5"
	KeyCapKeyCode_F6 KeyCapKeyCode = "f6"
	KeyCapKeyCode_F7 KeyCapKeyCode = "f7"
	KeyCapKeyCode_F8 KeyCapKeyCode = "f8"
	KeyCapKeyCode_F9 KeyCapKeyCode = "f9"
	KeyCapKeyCode_F10 KeyCapKeyCode = "f10"
	KeyCapKeyCode_F11 KeyCapKeyCode = "f11"
	KeyCapKeyCode_F12 KeyCapKeyCode = "f12"
	KeyCapKeyCode_A KeyCapKeyCode = "a"
	KeyCapKeyCode_B KeyCapKeyCode = "b"
	KeyCapKeyCode_C KeyCapKeyCode = "c"
	KeyCapKeyCode_D KeyCapKeyCode = "d"
	KeyCapKeyCode_E KeyCapKeyCode = "e"
	KeyCapKeyCode_F KeyCapKeyCode = "f"
	KeyCapKeyCode_G KeyCapKeyCode = "g"
	KeyCapKeyCode_H KeyCapKeyCode = "h"
	KeyCapKeyCode_I KeyCapKeyCode = "i"
	KeyCapKeyCode_J KeyCapKeyCode = "j"
	KeyCapKeyCode_K KeyCapKeyCode = "k"
	KeyCapKeyCode_L KeyCapKeyCode = "l"
	KeyCapKeyCode_M KeyCapKeyCode = "m"
	KeyCapKeyCode_N KeyCapKeyCode = "n"
	KeyCapKeyCode_O KeyCapKeyCode = "o"
	KeyCapKeyCode_P KeyCapKeyCode = "p"
	KeyCapKeyCode_Q KeyCapKeyCode = "q"
	KeyCapKeyCode_R KeyCapKeyCode = "r"
	KeyCapKeyCode_S KeyCapKeyCode = "s"
	KeyCapKeyCode_T KeyCapKeyCode = "t"
	KeyCapKeyCode_U KeyCapKeyCode = "u"
	KeyCapKeyCode_V KeyCapKeyCode = "v"
	KeyCapKeyCode_W KeyCapKeyCode = "w"
	KeyCapKeyCode_X KeyCapKeyCode = "x"
	KeyCapKeyCode_Y KeyCapKeyCode = "y"
	KeyCapKeyCode_Z KeyCapKeyCode = "z"
	KeyCapKeyCode_BACK_SPACE KeyCapKeyCode = "back-space"
	KeyCapKeyCode_TAB KeyCapKeyCode = "tab"
	KeyCapKeyCode_CAPS_LOCK KeyCapKeyCode = "caps-lock"
	KeyCapKeyCode_SPACE KeyCapKeyCode = "space"
	KeyCapKeyCode_PAGE_UP KeyCapKeyCode = "page-up"
	KeyCapKeyCode_PAGE_DOWN KeyCapKeyCode = "page-down"
	KeyCapKeyCode_END KeyCapKeyCode = "end"
	KeyCapKeyCode_HOME KeyCapKeyCode = "home"
	KeyCapKeyCode_LEFT KeyCapKeyCode = "left"
	KeyCapKeyCode_UP KeyCapKeyCode = "up"
	KeyCapKeyCode_RIGHT KeyCapKeyCode = "right"
	KeyCapKeyCode_DOWN KeyCapKeyCode = "down"
	KeyCapKeyCode_INSERT KeyCapKeyCode = "insert"
	KeyCapKeyCode_DELETE KeyCapKeyCode = "delete"
	KeyCapKeyCode_MULTIPLY KeyCapKeyCode = "multiply"
	KeyCapKeyCode_ADD KeyCapKeyCode = "add"
	KeyCapKeyCode_SUBTRACT KeyCapKeyCode = "subtract"
	KeyCapKeyCode_DECIMAL KeyCapKeyCode = "decimal"
	KeyCapKeyCode_DIVIDE KeyCapKeyCode = "divide"
	KeyCapKeyCode_NUM_LOCK KeyCapKeyCode = "num-lock"
	KeyCapKeyCode_SHIFT KeyCapKeyCode = "shift"
	KeyCapKeyCode_CONTROL KeyCapKeyCode = "control"
	KeyCapKeyCode_ALT KeyCapKeyCode = "alt"
	KeyCapKeyCode_SEMICOLON KeyCapKeyCode = "semicolon"
	KeyCapKeyCode_EQUAL KeyCapKeyCode = "equal"
	KeyCapKeyCode_MINUS KeyCapKeyCode = "minus"
	KeyCapKeyCode_COMMA KeyCapKeyCode = "comma"
	KeyCapKeyCode_PERIOD KeyCapKeyCode = "period"
	KeyCapKeyCode_SLASH KeyCapKeyCode = "slash"
	KeyCapKeyCode_TILDE KeyCapKeyCode = "tilde"
	KeyCapKeyCode_LEFT_SQUARE_BRACKET KeyCapKeyCode = "left-square-bracket"
	KeyCapKeyCode_BACK_SLASH KeyCapKeyCode = "back-slash"
	KeyCapKeyCode_RIGHT_SQUARE_BRACKET KeyCapKeyCode = "right-square-bracket"
	KeyCapKeyCode_SINGLE_QUATATION KeyCapKeyCode = "single-quatation"
	KeyCapKeyCode_MOUSE_LEFT_BUTTON KeyCapKeyCode = "mouse-left-button"
	KeyCapKeyCode_MOUSE_MIDDLE_BUTTON KeyCapKeyCode = "mouse-middle-button"
	KeyCapKeyCode_MOUSE_RIGHT_BUTTON KeyCapKeyCode = "mouse-right-button"
	KeyCapKeyCode_JOYBTN_A KeyCapKeyCode = "joybtn-a"
	KeyCapKeyCode_JOYBTN_B KeyCapKeyCode = "joybtn-b"
	KeyCapKeyCode_JOYBTN_X KeyCapKeyCode = "joybtn-x"
	KeyCapKeyCode_JOYBTN_Y KeyCapKeyCode = "joybtn-y"
	KeyCapKeyCode_JOYBTN_DPAD_UP KeyCapKeyCode = "joybtn-dpad-up"
	KeyCapKeyCode_JOYBTN_DPAD_DOWN KeyCapKeyCode = "joybtn-dpad-down"
	KeyCapKeyCode_JOYBTN_DPAD_LEFT KeyCapKeyCode = "joybtn-dpad-left"
	KeyCapKeyCode_JOYBTN_DPAD_RIGHT KeyCapKeyCode = "joybtn-dpad-right"
	KeyCapKeyCode_JOYBTN_LEFTSTICK_UP KeyCapKeyCode = "joybtn-leftstick-up"
	KeyCapKeyCode_JOYBTN_LEFTSTICK_DOWN KeyCapKeyCode = "joybtn-leftstick-down"
	KeyCapKeyCode_JOYBTN_LEFTSTICK_LEFT KeyCapKeyCode = "joybtn-leftstick-left"
	KeyCapKeyCode_JOYBTN_LEFTSTICK_RIGHT KeyCapKeyCode = "joybtn-leftstick-right"
	KeyCapKeyCode_JOYBTN_RIGHTSTICK_UP KeyCapKeyCode = "joybtn-rightstick-up"
	KeyCapKeyCode_JOYBTN_RIGHTSTICK_DOWN KeyCapKeyCode = "joybtn-rightstick-down"
	KeyCapKeyCode_JOYBTN_RIGHTSTICK_LEFT KeyCapKeyCode = "joybtn-rightstick-left"
	KeyCapKeyCode_JOYBTN_RIGHTSTICK_RIGHT KeyCapKeyCode = "joybtn-rightstick-right"
	KeyCapKeyCode_JOYBTN_LEFTSHOULDER KeyCapKeyCode = "joybtn-leftshoulder"
	KeyCapKeyCode_JOYBTN_RIGHTSHOULDER KeyCapKeyCode = "joybtn-rightshoulder"
	KeyCapKeyCode_JOYBTN_START KeyCapKeyCode = "joybtn-start"
	KeyCapKeyCode_JOYBTN_BACK KeyCapKeyCode = "joybtn-back"
	KeyCapKeyCode_JOYBTN_LEFTTHUMBSTICK KeyCapKeyCode = "joybtn-leftthumbstick"
	KeyCapKeyCode_JOYBTN_RIGHTTHUMBSTICK KeyCapKeyCode = "joybtn-rightthumbstick"
	KeyCapKeyCode_JOYBTN_LEFTTRIGGER KeyCapKeyCode = "joybtn-lefttrigger"
	KeyCapKeyCode_JOYBTN_RIGHTTRIGGER KeyCapKeyCode = "joybtn-righttrigger"
	KeyCapKeyCode_JOYBTN_FUNCTION1 KeyCapKeyCode = "joybtn-function1"
	KeyCapKeyCode_JOYBTN_FUNCTION2 KeyCapKeyCode = "joybtn-function2"
	KeyCapKeyCode_ESCAPE KeyCapKeyCode = "escape"
	KeyCapKeyCode_ENTER KeyCapKeyCode = "enter"
	KeyCapKeyCode_SHIFT_JOYPAD_REPLACEABLE KeyCapKeyCode = "shift-joypad-replaceable"
	KeyCapKeyCode_SHIFT_DASH_FORWARD_JOYPAD_REPLACEABLE KeyCapKeyCode = "shift-dash-forward-joypad-replaceable"
	KeyCapKeyCode_CONTROL_JOYPAD_REPLACEABLE KeyCapKeyCode = "control-joypad-replaceable"
	KeyCapKeyCode_ALT_JOYPAD_REPLACEABLE KeyCapKeyCode = "alt-joypad-replaceable"
	KeyCapKeyCode_MOUSE_LEFT_BUTTON_JOYPAD_REPLACEABLE KeyCapKeyCode = "mouse-left-button-joypad-replaceable"
	KeyCapKeyCode_MOUSE_RIGHT_BUTTON_JOYPAD_REPLACEABLE KeyCapKeyCode = "mouse-right-button-joypad-replaceable"
	KeyCapKeyCode_ESCAPE_JOYPAD_REPLACEABLE KeyCapKeyCode = "escape-joypad-replaceable"
)

func (t *KeyCapKeyCode) UnmarshalText(text []byte) error {
	*t = KeyCapKeyCode(string(text))
	return nil
}

