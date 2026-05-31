package game

import (
	"bnszs-data/models"
)

// Summonedstandidle 模型
type Summonedstandidle struct {
	models.Record
	SkipTime                string `bns:"skip-time;max:600000;default:20000" json:"skip-time" xml:"skip-time,attr"`
	EventTime               string `bns:"event-time;max:600000;default:20000" json:"event-time" xml:"event-time,attr"`
	IdleEventAni1           []string `bns:"idle-event-ani-1;repeat:4;max:60" json:"idle-event-ani-1" xml:"idle-event-ani-1,attr"`
	IdleEventAniRate1       []int16 `bns:"idle-event-ani-rate-1;repeat:4;min:-32768;max:32767" json:"idle-event-ani-rate-1" xml:"idle-event-ani-rate-1,attr"`
	LobbyIdleEventAniRate1  []int16 `bns:"lobby-idle-event-ani-rate-1;repeat:4;min:-32768;max:32767" json:"lobby-idle-event-ani-rate-1" xml:"lobby-idle-event-ani-rate-1,attr"`
	IdleEventType1          SummonedstandidleIdleEventType1 `bns:"idle-event-type-1;repeat:4;max:0;default:animation" json:"idle-event-type-1" xml:"idle-event-type-1,attr"`
	SecondIdle              string `bns:"second-idle;max:60" json:"second-idle" xml:"second-idle,attr"`
	IdleEventAni2           []string `bns:"idle-event-ani-2;repeat:4;max:60" json:"idle-event-ani-2" xml:"idle-event-ani-2,attr"`
	IdleEventAniRate2       []int16 `bns:"idle-event-ani-rate-2;repeat:4;min:-32768;max:32767" json:"idle-event-ani-rate-2" xml:"idle-event-ani-rate-2,attr"`
	LobbyIdleEventAniRate2  []int16 `bns:"lobby-idle-event-ani-rate-2;repeat:4;min:-32768;max:32767" json:"lobby-idle-event-ani-rate-2" xml:"lobby-idle-event-ani-rate-2,attr"`
	IdleEventType2          SummonedstandidleIdleEventType2 `bns:"idle-event-type-2;repeat:4;max:0;default:animation" json:"idle-event-type-2" xml:"idle-event-type-2,attr"`
	HpIdleRate              int16 `bns:"hp-idle-rate;min:-32768;max:32767" json:"hp-idle-rate" xml:"hp-idle-rate,attr"`
	HpIdle                  string `bns:"hp-idle;max:60" json:"hp-idle" xml:"hp-idle,attr"`
}

// 指定表名
func (Summonedstandidle) TableName() string {
	return "SummonedstandidleData.xml"
}

// 指定版本
func (Summonedstandidle) TableVersion() string {
	return "0.3"
}


// SummonedstandidleIdleEventType1 枚举类型定义
type SummonedstandidleIdleEventType1 string

const (
	SummonedstandidleIdleEventType1_ANIMATION SummonedstandidleIdleEventType1 = "animation"
	SummonedstandidleIdleEventType1_SHOW SummonedstandidleIdleEventType1 = "show"
)

func (t *SummonedstandidleIdleEventType1) UnmarshalText(text []byte) error {
	*t = SummonedstandidleIdleEventType1(string(text))
	return nil
}


// SummonedstandidleIdleEventType2 枚举类型定义
type SummonedstandidleIdleEventType2 string

const (
	SummonedstandidleIdleEventType2_ANIMATION SummonedstandidleIdleEventType2 = "animation"
	SummonedstandidleIdleEventType2_SHOW SummonedstandidleIdleEventType2 = "show"
)

func (t *SummonedstandidleIdleEventType2) UnmarshalText(text []byte) error {
	*t = SummonedstandidleIdleEventType2(string(text))
	return nil
}

