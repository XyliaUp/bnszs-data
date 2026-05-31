package game

import (
	"bnszs-data/models"
)

// IndicatorSocial 模型
type IndicatorSocial struct {
	models.Record
	Alias                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Interval              string `bns:"interval;max:600000;default:0" json:"interval" xml:"interval,attr"`
	Duration2             string `bns:"duration2;max:600000;default:0" json:"duration2" xml:"duration2,attr"`
	BegineTime2           []string `bns:"begine-time2;repeat:10;max:60000;default:0" json:"begine-time2" xml:"begine-time2,attr"`
	BalloonText2          []string `bns:"balloon-text2;repeat:10;max:0" json:"balloon-text2" xml:"balloon-text2,attr"`
	BalloonText2Duration  []string `bns:"balloon-text2-duration;repeat:10;min:-2147483647;default:3000" json:"balloon-text2-duration" xml:"balloon-text2-duration,attr"`
	VoiceSync             []bool `bns:"voice-sync;repeat:10;max:0;default:n" json:"voice-sync" xml:"voice-sync,attr"`
	Show2                 []string `bns:"show2;repeat:10;max:256" json:"show2" xml:"show2,attr"`
	Rotate2               IndicatorSocialRotate2 `bns:"rotate2;repeat:10;max:0;default:keep" json:"rotate2" xml:"rotate2,attr"`
	SubNpc2               []string `bns:"sub-npc2;repeat:10;max:0" json:"sub-npc2" xml:"sub-npc2,attr"`
	SubIndicatorSocial2   []string `bns:"sub-indicator-social2;repeat:10;max:0" json:"sub-indicator-social2" xml:"sub-indicator-social2,attr"`
}

// 指定表名
func (IndicatorSocial) TableName() string {
	return "IndicatorSocialData.xml"
}

// 指定版本
func (IndicatorSocial) TableVersion() string {
	return "0.18"
}


// IndicatorSocialRotate2 枚举类型定义
type IndicatorSocialRotate2 string

const (
	IndicatorSocialRotate2_KEEP IndicatorSocialRotate2 = "keep"
	IndicatorSocialRotate2_SERVER_YAW IndicatorSocialRotate2 = "server-yaw"
	IndicatorSocialRotate2_TOPLAYER IndicatorSocialRotate2 = "toplayer"
)

func (t *IndicatorSocialRotate2) UnmarshalText(text []byte) error {
	*t = IndicatorSocialRotate2(string(text))
	return nil
}

