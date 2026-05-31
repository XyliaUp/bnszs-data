package game

import (
	"bnszs-data/models"
)

// AppearanceItem 模型
type AppearanceItem struct {
	models.Record
	Alias                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	AppearanceType        AppearanceItemAppearanceType `bns:"appearance-type;max:0;default:Normal" json:"appearance-type" xml:"appearance-type,attr"`
	HypermoveEffect       string `bns:"hypermove-effect;max:256" json:"hypermove-effect" xml:"hypermove-effect,attr"`
	HypermoveSoundSprint  string `bns:"hypermove-sound-sprint;max:256" json:"hypermove-sound-sprint" xml:"hypermove-sound-sprint,attr"`
	HypermoveSoundJump    string `bns:"hypermove-sound-jump;max:256" json:"hypermove-sound-jump" xml:"hypermove-sound-jump,attr"`
	HypermoveSoundGlide   string `bns:"hypermove-sound-glide;max:256" json:"hypermove-sound-glide" xml:"hypermove-sound-glide,attr"`
	HypermoveSoundBoost   string `bns:"hypermove-sound-boost;max:256" json:"hypermove-sound-boost" xml:"hypermove-sound-boost,attr"`
	HypermoveSoundDive    string `bns:"hypermove-sound-dive;max:256" json:"hypermove-sound-dive" xml:"hypermove-sound-dive,attr"`
	IdleShow              string `bns:"idle-show;max:256" json:"idle-show" xml:"idle-show,attr"`
	IdleShowSimple        string `bns:"idle-show-simple;max:256" json:"idle-show-simple" xml:"idle-show-simple,attr"`
	IdleEventTime         string `bns:"idle-event-time;max:600000;default:20000" json:"idle-event-time" xml:"idle-event-time,attr"`
	NormalBeginShow       string `bns:"normal-begin-show;max:256" json:"normal-begin-show" xml:"normal-begin-show,attr"`
	NormalEndShow         string `bns:"normal-end-show;max:256" json:"normal-end-show" xml:"normal-end-show,attr"`
	NameplateWidget       string `bns:"nameplate-widget;max:256" json:"nameplate-widget" xml:"nameplate-widget,attr"`
	BalloonWidget         string `bns:"balloon-widget;max:256" json:"balloon-widget" xml:"balloon-widget,attr"`
}

// 指定表名
func (AppearanceItem) TableName() string {
	return "AppearanceItemData.xml"
}

// 指定版本
func (AppearanceItem) TableVersion() string {
	return "0.6"
}


// AppearanceItemAppearanceType 枚举类型定义
type AppearanceItemAppearanceType string

const (
	AppearanceItemAppearanceType_NORMAL AppearanceItemAppearanceType = "Normal"
	AppearanceItemAppearanceType_IDLE AppearanceItemAppearanceType = "Idle"
	AppearanceItemAppearanceType_HYPERMOVE AppearanceItemAppearanceType = "Hypermove"
	AppearanceItemAppearanceType_UI AppearanceItemAppearanceType = "UI"
)

func (t *AppearanceItemAppearanceType) UnmarshalText(text []byte) error {
	*t = AppearanceItemAppearanceType(string(text))
	return nil
}

