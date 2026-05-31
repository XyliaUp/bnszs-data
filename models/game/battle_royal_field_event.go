package game

import (
	"bnszs-data/models"
)

// BattleRoyalFieldEvent 模型
type BattleRoyalFieldEvent struct {
	models.Record
	Id                      int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DefaultEventAreaRadius  int32 `bns:"default-event-area-radius;min:-2147483647;default:0" json:"default-event-area-radius" xml:"default-event-area-radius,attr"`
	NoticeTime              []int32 `bns:"notice-time;repeat:10;min:-2147483647;default:0" json:"notice-time" xml:"notice-time,attr"`
	StartTime               []int32 `bns:"start-time;repeat:10;min:-2147483647;default:0" json:"start-time" xml:"start-time,attr"`
	Duration                []int32 `bns:"duration;repeat:10;min:-2147483647;default:0" json:"duration" xml:"duration,attr"`
	ToxicEventAreaRadius    []int32 `bns:"toxic-event-area-radius;repeat:10;min:-2147483647;default:0" json:"toxic-event-area-radius" xml:"toxic-event-area-radius,attr"`
}

// 指定表名
func (BattleRoyalFieldEvent) TableName() string {
	return "BattleRoyalFieldEventData.xml"
}

// 指定版本
func (BattleRoyalFieldEvent) TableVersion() string {
	return "0.7"
}

