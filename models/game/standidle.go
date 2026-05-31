package game

import (
	"bnszs-data/models"
)

// Standidle 模型
type Standidle struct {
	models.Record
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SkipTime                string `bns:"skip-time;max:600000;default:20000" json:"skip-time" xml:"skip-time,attr"`
	EventTime               string `bns:"event-time;max:600000;default:20000" json:"event-time" xml:"event-time,attr"`
	IdleEventAni1           []string `bns:"idle-event-ani-1;repeat:4;max:60" json:"idle-event-ani-1" xml:"idle-event-ani-1,attr"`
	IdleEventAniRate1       []int16 `bns:"idle-event-ani-rate-1;repeat:4;min:-32768;max:32767" json:"idle-event-ani-rate-1" xml:"idle-event-ani-rate-1,attr"`
	LobbyIdleEventAniRate1  []int16 `bns:"lobby-idle-event-ani-rate-1;repeat:4;min:-32768;max:32767" json:"lobby-idle-event-ani-rate-1" xml:"lobby-idle-event-ani-rate-1,attr"`
	IdleEventType1          StandidleIdleEventType1 `bns:"idle-event-type-1;repeat:4;max:0;default:animation" json:"idle-event-type-1" xml:"idle-event-type-1,attr"`
	IdleEventNeedWeapon1    []bool `bns:"idle-event-need-weapon-1;repeat:4;max:0;default:n" json:"idle-event-need-weapon-1" xml:"idle-event-need-weapon-1,attr"`
	SecondIdle              string `bns:"second-idle;max:60" json:"second-idle" xml:"second-idle,attr"`
	IdleEventAni2           []string `bns:"idle-event-ani-2;repeat:4;max:60" json:"idle-event-ani-2" xml:"idle-event-ani-2,attr"`
	IdleEventAniRate2       []int16 `bns:"idle-event-ani-rate-2;repeat:4;min:-32768;max:32767" json:"idle-event-ani-rate-2" xml:"idle-event-ani-rate-2,attr"`
	LobbyIdleEventAniRate2  []int16 `bns:"lobby-idle-event-ani-rate-2;repeat:4;min:-32768;max:32767" json:"lobby-idle-event-ani-rate-2" xml:"lobby-idle-event-ani-rate-2,attr"`
	IdleEventType2          StandidleIdleEventType2 `bns:"idle-event-type-2;repeat:4;max:0;default:animation" json:"idle-event-type-2" xml:"idle-event-type-2,attr"`
	IdleEventNeedWeapon2    []bool `bns:"idle-event-need-weapon-2;repeat:4;max:0;default:n" json:"idle-event-need-weapon-2" xml:"idle-event-need-weapon-2,attr"`
	HpIdleRate              int16 `bns:"hp-idle-rate;min:-32768;max:32767" json:"hp-idle-rate" xml:"hp-idle-rate,attr"`
	HpIdle                  string `bns:"hp-idle;max:60" json:"hp-idle" xml:"hp-idle,attr"`
}

// 指定表名
func (Standidle) TableName() string {
	return "StandidleData.xml"
}

// 指定版本
func (Standidle) TableVersion() string {
	return "0.10"
}


// StandidleIdleEventType1 枚举类型定义
type StandidleIdleEventType1 string

const (
	StandidleIdleEventType1_ANIMATION StandidleIdleEventType1 = "animation"
	StandidleIdleEventType1_SHOW StandidleIdleEventType1 = "show"
)

func (t *StandidleIdleEventType1) UnmarshalText(text []byte) error {
	*t = StandidleIdleEventType1(string(text))
	return nil
}


// StandidleIdleEventType2 枚举类型定义
type StandidleIdleEventType2 string

const (
	StandidleIdleEventType2_ANIMATION StandidleIdleEventType2 = "animation"
	StandidleIdleEventType2_SHOW StandidleIdleEventType2 = "show"
)

func (t *StandidleIdleEventType2) UnmarshalText(text []byte) error {
	*t = StandidleIdleEventType2(string(text))
	return nil
}

