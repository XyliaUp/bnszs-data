package game

import (
	"bnszs-data/models"
)

// RaidDungeon 模型
type RaidDungeon struct {
	models.Record
	Id                           int32 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2                        string `bns:"name2;required:true;max:0" json:"name2" xml:"name2,attr"`
	DungeonType                  RaidDungeonDungeonType `bns:"dungeon-type;max:0;default:unbind" json:"dungeon-type" xml:"dungeon-type,attr"`
	Group                        string `bns:"group;max:0" json:"group" xml:"group,attr"`
	MaxUnbindCount               int8 `bns:"max-unbind-count;max:100;default:0" json:"max-unbind-count" xml:"max-unbind-count,attr"`
	ResetMoney                   int32 `bns:"reset-money;default:0" json:"reset-money" xml:"reset-money,attr"`
	ResetItem                    []string `bns:"reset-item;repeat:4;max:0" json:"reset-item" xml:"reset-item,attr"`
	ResetItemCount               []int8 `bns:"reset-item-count;repeat:4;max:127;default:0" json:"reset-item-count" xml:"reset-item-count,attr"`
	UsePersonalBinding           bool `bns:"use-personal-binding;max:0;default:n" json:"use-personal-binding" xml:"use-personal-binding,attr"`
	PersonalBindingSlot          RaidDungeonPersonalBindingSlot `bns:"personal-binding-slot;max:0;default:none" json:"personal-binding-slot" xml:"personal-binding-slot,attr"`
	PcMax                        int16 `bns:"pc-max;max:12;default:0" json:"pc-max" xml:"pc-max,attr"`
	RequiredLevel                int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel         int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest       []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck  RaidDungeonRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	AttractionQuest              []string `bns:"attraction-quest;repeat:10;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	EnableHeartCount             bool `bns:"enable-heart-count;max:0;default:n" json:"enable-heart-count" xml:"enable-heart-count,attr"`
	MaxInstantHeartCount         int8 `bns:"max-instant-heart-count;min:-128;max:127;default:0" json:"max-instant-heart-count" xml:"max-instant-heart-count,attr"`
	Effect                       []string `bns:"effect;repeat:3;max:0" json:"effect" xml:"effect,attr"`
	StepCount                    int8 `bns:"step-count;min:1;max:9;default:1" json:"step-count" xml:"step-count,attr"`
	Zone                         []string `bns:"zone;repeat:9;max:0" json:"zone" xml:"zone,attr"`
	BossNpc                      []string `bns:"boss-npc;repeat:9;max:0" json:"boss-npc" xml:"boss-npc,attr"`
	ZoneIndex                    []int8 `bns:"zone-index;repeat:9;max:17;default:0" json:"zone-index" xml:"zone-index,attr"`
	DungeonTapName2              string `bns:"dungeon-tap-name2;max:0" json:"dungeon-tap-name2" xml:"dungeon-tap-name2,attr"`
	StepName2                    []string `bns:"step-name2;repeat:9;max:0" json:"step-name2" xml:"step-name2,attr"`
	StepImage                    []string `bns:"step-image;repeat:9;max:70" json:"step-image" xml:"step-image,attr"`
	ArenaMinimap                 string `bns:"arena-minimap;max:70" json:"arena-minimap" xml:"arena-minimap,attr"`
	RaidDungeonDesc              string `bns:"raid-dungeon-desc;max:0" json:"raid-dungeon-desc" xml:"raid-dungeon-desc,attr"`
	UiTextGrade                  int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	RewardSummary                string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	RecommandLevelMin            int8 `bns:"recommand-level-min;min:-128;max:127;default:0" json:"recommand-level-min" xml:"recommand-level-min,attr"`
	RecommandLevelMax            int8 `bns:"recommand-level-max;min:-128;max:127;default:0" json:"recommand-level-max" xml:"recommand-level-max,attr"`
	RecommandMasteryLevelMin     int8 `bns:"recommand-mastery-level-min;min:-128;max:127;default:0" json:"recommand-mastery-level-min" xml:"recommand-mastery-level-min,attr"`
	RecommandMasteryLevelMax     int8 `bns:"recommand-mastery-level-max;min:-128;max:127;default:0" json:"recommand-mastery-level-max" xml:"recommand-mastery-level-max,attr"`
	RecommendAttackPower         int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon           string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	DisplayQuests                []string `bns:"display-quests;repeat:12;max:0" json:"display-quests" xml:"display-quests,attr"`
	Tactic                       string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias               string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
	ContentsReset                string `bns:"contents-reset;max:0" json:"contents-reset" xml:"contents-reset,attr"`
	BossNpcAlias                 []string `bns:"boss-npc-alias;repeat:8;max:0" json:"boss-npc-alias" xml:"boss-npc-alias,attr"`
	BossNpcSection               []string `bns:"boss-npc-section;repeat:8;max:0" json:"boss-npc-section" xml:"boss-npc-section,attr"`
}

// 指定表名
func (RaidDungeon) TableName() string {
	return "RaidDungeonData.xml"
}

// 指定版本
func (RaidDungeon) TableVersion() string {
	return "6.12"
}


// RaidDungeonDungeonType 枚举类型定义
type RaidDungeonDungeonType string

const (
	RaidDungeonDungeonType_UNBIND RaidDungeonDungeonType = "unbind"
	RaidDungeonDungeonType_BIND RaidDungeonDungeonType = "bind"
)

func (t *RaidDungeonDungeonType) UnmarshalText(text []byte) error {
	*t = RaidDungeonDungeonType(string(text))
	return nil
}


// RaidDungeonPersonalBindingSlot 枚举类型定义
type RaidDungeonPersonalBindingSlot string

const (
	RaidDungeonPersonalBindingSlot_NONE RaidDungeonPersonalBindingSlot = "none"
	RaidDungeonPersonalBindingSlot_SLOT_1 RaidDungeonPersonalBindingSlot = "slot-1"
	RaidDungeonPersonalBindingSlot_SLOT_2 RaidDungeonPersonalBindingSlot = "slot-2"
	RaidDungeonPersonalBindingSlot_SLOT_3 RaidDungeonPersonalBindingSlot = "slot-3"
)

func (t *RaidDungeonPersonalBindingSlot) UnmarshalText(text []byte) error {
	*t = RaidDungeonPersonalBindingSlot(string(text))
	return nil
}


// RaidDungeonRequiredPrecedingQuestCheck 枚举类型定义
type RaidDungeonRequiredPrecedingQuestCheck string

const (
	RaidDungeonRequiredPrecedingQuestCheck_AND RaidDungeonRequiredPrecedingQuestCheck = "and"
	RaidDungeonRequiredPrecedingQuestCheck_OR RaidDungeonRequiredPrecedingQuestCheck = "or"
)

func (t *RaidDungeonRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = RaidDungeonRequiredPrecedingQuestCheck(string(text))
	return nil
}

