package game

import (
	"bnszs-data/models"
)

// Npcresponse 模型
type Npcresponse struct {
	models.Record
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	FactionCheckType       NpcresponseFactionCheckType `bns:"faction-check-type;max:0;default:is" json:"faction-check-type" xml:"faction-check-type,attr"`
	Faction                []string `bns:"faction;repeat:2;max:0" json:"faction" xml:"faction,attr"`
	RequiredCompleteQuest  string `bns:"required-complete-quest;max:0" json:"required-complete-quest" xml:"required-complete-quest,attr"`
	FactionLevelCheckType  NpcresponseFactionLevelCheckType `bns:"faction-level-check-type;max:0;default:none" json:"faction-level-check-type" xml:"faction-level-check-type,attr"`
	TalkMessage            string `bns:"talk-message;max:0" json:"talk-message" xml:"talk-message,attr"`
	IndicatorSocial        string `bns:"indicator-social;max:0" json:"indicator-social" xml:"indicator-social,attr"`
	ApproachSocial         string `bns:"approach-social;max:0" json:"approach-social" xml:"approach-social,attr"`
	Idle                   string `bns:"idle;max:0" json:"idle" xml:"idle,attr"`
	IdleVisible            bool `bns:"idle-visible;max:0;default:true" json:"idle-visible" xml:"idle-visible,attr"`
	IdleStart              string `bns:"idle-start;max:0" json:"idle-start" xml:"idle-start,attr"`
	IdleEnd                string `bns:"idle-end;max:0" json:"idle-end" xml:"idle-end,attr"`
}

// 指定表名
func (Npcresponse) TableName() string {
	return "NpcresponseData.xml"
}

// 指定版本
func (Npcresponse) TableVersion() string {
	return "0.5"
}


// NpcresponseFactionCheckType 枚举类型定义
type NpcresponseFactionCheckType string

const (
	NpcresponseFactionCheckType_IS NpcresponseFactionCheckType = "is"
	NpcresponseFactionCheckType_IS_NOT NpcresponseFactionCheckType = "is-not"
	NpcresponseFactionCheckType_IS_NONE NpcresponseFactionCheckType = "is-none"
)

func (t *NpcresponseFactionCheckType) UnmarshalText(text []byte) error {
	*t = NpcresponseFactionCheckType(string(text))
	return nil
}


// NpcresponseFactionLevelCheckType 枚举类型定义
type NpcresponseFactionLevelCheckType string

const (
	NpcresponseFactionLevelCheckType_NONE NpcresponseFactionLevelCheckType = "none"
	NpcresponseFactionLevelCheckType_CHECK_FOR_SUCCESS NpcresponseFactionLevelCheckType = "check-for-success"
	NpcresponseFactionLevelCheckType_CHECK_FOR_FAIL NpcresponseFactionLevelCheckType = "check-for-fail"
)

func (t *NpcresponseFactionLevelCheckType) UnmarshalText(text []byte) error {
	*t = NpcresponseFactionLevelCheckType(string(text))
	return nil
}

