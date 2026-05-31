package game

import (
	"bnszs-data/models"
)

// FishingShow 模型
type FishingShow struct {
	models.Record
	Id                   int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ShowType             FishingShowShowType `bns:"show-type;required:true;max:0" json:"show-type" xml:"show-type,attr"`
	PlayerShow           string `bns:"player-show;max:70" json:"player-show" xml:"player-show,attr"`
	FishingRodAnim       string `bns:"fishing-rod-anim;max:70" json:"fishing-rod-anim" xml:"fishing-rod-anim,attr"`
	FishingFloatShow     string `bns:"fishing-float-show;max:70" json:"fishing-float-show" xml:"fishing-float-show,attr"`
	FishAnim             string `bns:"fish-anim;max:70" json:"fish-anim" xml:"fish-anim,attr"`
	FishingShowDuration  string `bns:"fishing-show-duration;required:true;min:-2147483647" json:"fishing-show-duration" xml:"fishing-show-duration,attr"`
	Loop                 bool `bns:"loop;required:true;max:0" json:"loop" xml:"loop,attr"`
}

// 指定表名
func (FishingShow) TableName() string {
	return "FishingShowData.xml"
}

// 指定版本
func (FishingShow) TableVersion() string {
	return "0.12"
}


// FishingShowShowType 枚举类型定义
type FishingShowShowType string

const (
	FishingShowShowType_NONE FishingShowShowType = "none"
	FishingShowShowType_CASTING FishingShowShowType = "casting"
	FishingShowShowType_BONUS_FISHING_POINT_CASTING FishingShowShowType = "bonus-fishing-point-casting"
	FishingShowShowType_IDLE FishingShowShowType = "idle"
	FishingShowShowType_FAKE FishingShowShowType = "fake"
	FishingShowShowType_BEFORE_HOOKSET FishingShowShowType = "before-hookset"
	FishingShowShowType_HOOKSET FishingShowShowType = "hookset"
	FishingShowShowType_HOOKSET_HALF FishingShowShowType = "hookset-half"
	FishingShowShowType_FAIL FishingShowShowType = "fail"
	FishingShowShowType_CATCH_SMALL FishingShowShowType = "catch-small"
	FishingShowShowType_CATCH_BIG FishingShowShowType = "catch-big"
	FishingShowShowType_GRAB_SMALL_NORMAL FishingShowShowType = "grab-small-normal"
	FishingShowShowType_GRAB_SMALL_RARE FishingShowShowType = "grab-small-rare"
	FishingShowShowType_GRAB_BIG_NORMAL FishingShowShowType = "grab-big-normal"
	FishingShowShowType_GRAB_BIG_RARE FishingShowShowType = "grab-big-rare"
)

func (t *FishingShowShowType) UnmarshalText(text []byte) error {
	*t = FishingShowShowType(string(text))
	return nil
}

