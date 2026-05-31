package game

import (
	"bnszs-data/models"
)

// FactionBattleFieldZone 模型
type FactionBattleFieldZone struct {
	models.Record
	Id                           int16 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                         string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Group                        string `bns:"group;max:0" json:"group" xml:"group,attr"`
	UiFilterAttractionQuestOnly  bool `bns:"ui-filter-attraction-quest-only;max:0;default:n" json:"ui-filter-attraction-quest-only" xml:"ui-filter-attraction-quest-only,attr"`
	RespawnConfirmText           string `bns:"respawn-confirm-text;max:0" json:"respawn-confirm-text" xml:"respawn-confirm-text,attr"`
	AttractionQuest              []string `bns:"attraction-quest;repeat:10;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	RequiredLevel                int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredFactionLevel         int8 `bns:"required-faction-level;max:100;default:0" json:"required-faction-level" xml:"required-faction-level,attr"`
	FactionBattleFieldZoneName2  string `bns:"faction-battle-field-zone-name2;max:0" json:"faction-battle-field-zone-name2" xml:"faction-battle-field-zone-name2,attr"`
	FactionBattleFieldZoneDesc   string `bns:"faction-battle-field-zone-desc;max:0" json:"faction-battle-field-zone-desc" xml:"faction-battle-field-zone-desc,attr"`
	ThumbnailImage               string `bns:"thumbnail-image;max:70" json:"thumbnail-image" xml:"thumbnail-image,attr"`
	RewardSummary                string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	EntranceQuota                string `bns:"entrance-quota;max:0" json:"entrance-quota" xml:"entrance-quota,attr"`
}

// 指定表名
func (FactionBattleFieldZone) TableName() string {
	return "FactionBattleFieldZoneData.xml"
}

// 指定版本
func (FactionBattleFieldZone) TableVersion() string {
	return "2.0"
}

