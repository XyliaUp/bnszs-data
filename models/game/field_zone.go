package game

import (
	"bnszs-data/models"
)

// FieldZone 模型
type FieldZone struct {
	models.Record
	Id                                 int16 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                               []string `bns:"zone;repeat:30;max:0" json:"zone" xml:"zone,attr"`
	Group                              string `bns:"group;max:0" json:"group" xml:"group,attr"`
	AttractionQuest                    []string `bns:"attraction-quest;repeat:5;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	UiFilterAttractionQuestOnly        bool `bns:"ui-filter-attraction-quest-only;max:0;default:n" json:"ui-filter-attraction-quest-only" xml:"ui-filter-attraction-quest-only,attr"`
	RespawnConfirmText                 string `bns:"respawn-confirm-text;max:0" json:"respawn-confirm-text" xml:"respawn-confirm-text,attr"`
	Name2                              string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Desc                               string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	UiTextGrade                        int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	RewardSummary                      string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	FieldZoneNormal                    FieldZoneNormal `bns:"normal" json:"normal" xml:"normal"`
	FieldZoneGuildBattleFieldEntrance  FieldZoneGuildBattleFieldEntrance `bns:"guild-battle-field-entrance" json:"guild-battle-field-entrance" xml:"guild-battle-field-entrance"`
}

// 指定表名
func (FieldZone) TableName() string {
	return "FieldZoneData.xml"
}

// 指定版本
func (FieldZone) TableVersion() string {
	return "0.16"
}


// FieldZoneNormal 子结构
type FieldZoneNormal struct {
}

// FieldZoneGuildBattleFieldEntrance 子结构
type FieldZoneGuildBattleFieldEntrance struct {
	GuildBattleFieldZone  string `bns:"guild-battle-field-zone;required:true;max:0" json:"guild-battle-field-zone" xml:"guild-battle-field-zone,attr"`
	MinFixedChannel       int8 `bns:"min-fixed-channel;min:1;max:10;default:2" json:"min-fixed-channel" xml:"min-fixed-channel,attr"`
}
