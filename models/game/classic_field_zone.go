package game

import (
	"bnszs-data/models"
)

// ClassicFieldZone 模型
type ClassicFieldZone struct {
	models.Record
	Id                           int16 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                         []string `bns:"zone;repeat:2;max:0" json:"zone" xml:"zone,attr"`
	Group                        string `bns:"group;max:0" json:"group" xml:"group,attr"`
	AttractionQuest              []string `bns:"attraction-quest;repeat:5;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	UiFilterAttractionQuestOnly  bool `bns:"ui-filter-attraction-quest-only;max:0;default:n" json:"ui-filter-attraction-quest-only" xml:"ui-filter-attraction-quest-only,attr"`
	RespawnConfirmText           string `bns:"respawn-confirm-text;max:0" json:"respawn-confirm-text" xml:"respawn-confirm-text,attr"`
	EscapeCaveConfirmText        string `bns:"escape-cave-confirm-text;max:0" json:"escape-cave-confirm-text" xml:"escape-cave-confirm-text,attr"`
	RecommendAttackPower         int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon           string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	ClassicFieldZoneName2        string `bns:"classic-field-zone-name2;max:0" json:"classic-field-zone-name2" xml:"classic-field-zone-name2,attr"`
	ClassicFieldZoneDesc         string `bns:"classic-field-zone-desc;max:0" json:"classic-field-zone-desc" xml:"classic-field-zone-desc,attr"`
	ThumbnailImage               string `bns:"thumbnail-image;max:70" json:"thumbnail-image" xml:"thumbnail-image,attr"`
	RewardSummary                string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	UiTextGrade                  int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	Tactic                       string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias               string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
	RecommendLevelMin            int8 `bns:"recommend-level-min;min:-128;max:127;default:0" json:"recommend-level-min" xml:"recommend-level-min,attr"`
	RecommendLevelMax            int8 `bns:"recommend-level-max;min:-128;max:127;default:0" json:"recommend-level-max" xml:"recommend-level-max,attr"`
	RecommendMasteryLevelMin     int8 `bns:"recommend-mastery-level-min;min:-128;max:127;default:0" json:"recommend-mastery-level-min" xml:"recommend-mastery-level-min,attr"`
	RecommendMasteryLevelMax     int8 `bns:"recommend-mastery-level-max;min:-128;max:127;default:0" json:"recommend-mastery-level-max" xml:"recommend-mastery-level-max,attr"`
}

// 指定表名
func (ClassicFieldZone) TableName() string {
	return "ClassicFieldZoneData.xml"
}

// 指定版本
func (ClassicFieldZone) TableVersion() string {
	return "0.17"
}

