package game

import (
	"bnszs-data/models"
)

// PublicRaidEvent 模型
type PublicRaidEvent struct {
	models.Record
	Id                         int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	EventDuration              string `bns:"event-duration;max:600000;default:0" json:"event-duration" xml:"event-duration,attr"`
	EventType                  PublicRaidEventEventType `bns:"event-type;max:0;default:none" json:"event-type" xml:"event-type,attr"`
	PublicRaidEventScoreEvent  PublicRaidEventScoreEvent `bns:"score-event" json:"score-event" xml:"score-event"`
}

// 指定表名
func (PublicRaidEvent) TableName() string {
	return "PublicRaidEventData.xml"
}

// 指定版本
func (PublicRaidEvent) TableVersion() string {
	return "0.3"
}


// PublicRaidEventEventType 枚举类型定义
type PublicRaidEventEventType string

const (
	PublicRaidEventEventType_NONE PublicRaidEventEventType = "none"
	PublicRaidEventEventType_CLASH PublicRaidEventEventType = "clash"
	PublicRaidEventEventType_ESCAPE PublicRaidEventEventType = "escape"
)

func (t *PublicRaidEventEventType) UnmarshalText(text []byte) error {
	*t = PublicRaidEventEventType(string(text))
	return nil
}


// PublicRaidEventScoreEvent 子结构
type PublicRaidEventScoreEvent struct {
	StartScoreAmount         int16 `bns:"start-score-amount;max:10000;default:0" json:"start-score-amount" xml:"start-score-amount,attr"`
	AddScoreAmount           int16 `bns:"add-score-amount;max:10000;default:0" json:"add-score-amount" xml:"add-score-amount,attr"`
	ReduceScoreAmount        int16 `bns:"reduce-score-amount;max:10000;default:0" json:"reduce-score-amount" xml:"reduce-score-amount,attr"`
	FinalScore               []int16 `bns:"final-score;repeat:6;max:10000;default:0" json:"final-score" xml:"final-score,attr"`
	AddScoreRecycleDuration  string `bns:"add-score-recycle-duration;max:600000;default:0" json:"add-score-recycle-duration" xml:"add-score-recycle-duration,attr"`
}
