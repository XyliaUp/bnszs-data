package game

import (
	"bnszs-data/models"
)

// JobChangeItemExchangeType 模型
type JobChangeItemExchangeType struct {
	models.Record
	ItemExchangeType  JobChangeItemExchangeTypeItemExchangeType `bns:"item-exchange-type;key:true;required:true;max:0" json:"item-exchange-type" xml:"item-exchange-type,attr"`
	Condition         JobChangeItemExchangeTypeCondition `bns:"condition;max:0;default:item-equip-type" json:"condition" xml:"condition,attr"`
	Icon              string `bns:"icon;max:256" json:"icon" xml:"icon,attr"`
	NameText          string `bns:"name-text;max:0" json:"name-text" xml:"name-text,attr"`
}

// 指定表名
func (JobChangeItemExchangeType) TableName() string {
	return "JobChangeItemExchangeTypeData.xml"
}

// 指定版本
func (JobChangeItemExchangeType) TableVersion() string {
	return "1.1"
}


// JobChangeItemExchangeTypeItemExchangeType 枚举类型定义
type JobChangeItemExchangeTypeItemExchangeType string

const (
	JobChangeItemExchangeTypeItemExchangeType_NONE JobChangeItemExchangeTypeItemExchangeType = "none"
	JobChangeItemExchangeTypeItemExchangeType_WEAPON JobChangeItemExchangeTypeItemExchangeType = "weapon"
	JobChangeItemExchangeTypeItemExchangeType_WEAPON_APPEARANCE JobChangeItemExchangeTypeItemExchangeType = "weapon-appearance"
	JobChangeItemExchangeTypeItemExchangeType_COSTUME JobChangeItemExchangeTypeItemExchangeType = "costume"
	JobChangeItemExchangeTypeItemExchangeType_EARRING JobChangeItemExchangeTypeItemExchangeType = "earring"
	JobChangeItemExchangeTypeItemExchangeType_EYEGLASS JobChangeItemExchangeTypeItemExchangeType = "eyeglass"
	JobChangeItemExchangeTypeItemExchangeType_HAT JobChangeItemExchangeTypeItemExchangeType = "hat"
	JobChangeItemExchangeTypeItemExchangeType_RING JobChangeItemExchangeTypeItemExchangeType = "ring"
	JobChangeItemExchangeTypeItemExchangeType_NECKLACE JobChangeItemExchangeTypeItemExchangeType = "necklace"
	JobChangeItemExchangeTypeItemExchangeType_GEM_1 JobChangeItemExchangeTypeItemExchangeType = "gem-1"
	JobChangeItemExchangeTypeItemExchangeType_GEM_2 JobChangeItemExchangeTypeItemExchangeType = "gem-2"
	JobChangeItemExchangeTypeItemExchangeType_GEM_3 JobChangeItemExchangeTypeItemExchangeType = "gem-3"
	JobChangeItemExchangeTypeItemExchangeType_GEM_4 JobChangeItemExchangeTypeItemExchangeType = "gem-4"
	JobChangeItemExchangeTypeItemExchangeType_GEM_5 JobChangeItemExchangeTypeItemExchangeType = "gem-5"
	JobChangeItemExchangeTypeItemExchangeType_GEM_6 JobChangeItemExchangeTypeItemExchangeType = "gem-6"
	JobChangeItemExchangeTypeItemExchangeType_GEM_7 JobChangeItemExchangeTypeItemExchangeType = "gem-7"
	JobChangeItemExchangeTypeItemExchangeType_GEM_8 JobChangeItemExchangeTypeItemExchangeType = "gem-8"
	JobChangeItemExchangeTypeItemExchangeType_ATTACH JobChangeItemExchangeTypeItemExchangeType = "attach"
	JobChangeItemExchangeTypeItemExchangeType_BELT JobChangeItemExchangeTypeItemExchangeType = "belt"
	JobChangeItemExchangeTypeItemExchangeType_BRACELET JobChangeItemExchangeTypeItemExchangeType = "bracelet"
	JobChangeItemExchangeTypeItemExchangeType_SOUL JobChangeItemExchangeTypeItemExchangeType = "soul"
	JobChangeItemExchangeTypeItemExchangeType_SOUL_2 JobChangeItemExchangeTypeItemExchangeType = "soul-2"
	JobChangeItemExchangeTypeItemExchangeType_GLOVES JobChangeItemExchangeTypeItemExchangeType = "gloves"
	JobChangeItemExchangeTypeItemExchangeType_PET_1 JobChangeItemExchangeTypeItemExchangeType = "pet-1"
	JobChangeItemExchangeTypeItemExchangeType_PET_2 JobChangeItemExchangeTypeItemExchangeType = "pet-2"
	JobChangeItemExchangeTypeItemExchangeType_RUNE_1 JobChangeItemExchangeTypeItemExchangeType = "rune-1"
	JobChangeItemExchangeTypeItemExchangeType_RUNE_2 JobChangeItemExchangeTypeItemExchangeType = "rune-2"
	JobChangeItemExchangeTypeItemExchangeType_NOVA JobChangeItemExchangeTypeItemExchangeType = "nova"
	JobChangeItemExchangeTypeItemExchangeType_BADGE_1_PREMIUM JobChangeItemExchangeTypeItemExchangeType = "badge-1-premium"
	JobChangeItemExchangeTypeItemExchangeType_BADGE_2_PREMIUM JobChangeItemExchangeTypeItemExchangeType = "badge-2-premium"
	JobChangeItemExchangeTypeItemExchangeType_BADGE_3_PREMIUM JobChangeItemExchangeTypeItemExchangeType = "badge-3-premium"
	JobChangeItemExchangeTypeItemExchangeType_BADGE_1_NORMAL JobChangeItemExchangeTypeItemExchangeType = "badge-1-normal"
	JobChangeItemExchangeTypeItemExchangeType_BADGE_2_NORMAL JobChangeItemExchangeTypeItemExchangeType = "badge-2-normal"
	JobChangeItemExchangeTypeItemExchangeType_BADGE_3_NORMAL JobChangeItemExchangeTypeItemExchangeType = "badge-3-normal"
	JobChangeItemExchangeTypeItemExchangeType_BADGE_APPEARANCE JobChangeItemExchangeTypeItemExchangeType = "badge-appearance"
	JobChangeItemExchangeTypeItemExchangeType_VEHICLE JobChangeItemExchangeTypeItemExchangeType = "vehicle"
	JobChangeItemExchangeTypeItemExchangeType_ARMLET_1 JobChangeItemExchangeTypeItemExchangeType = "armlet-1"
	JobChangeItemExchangeTypeItemExchangeType_ARMLET_2 JobChangeItemExchangeTypeItemExchangeType = "armlet-2"
	JobChangeItemExchangeTypeItemExchangeType_WEAPON_ENCHANT_GEM JobChangeItemExchangeTypeItemExchangeType = "weapon-enchant-gem"
)

func (t *JobChangeItemExchangeTypeItemExchangeType) UnmarshalText(text []byte) error {
	*t = JobChangeItemExchangeTypeItemExchangeType(string(text))
	return nil
}


// JobChangeItemExchangeTypeCondition 枚举类型定义
type JobChangeItemExchangeTypeCondition string

const (
	JobChangeItemExchangeTypeCondition_ITEM_EQUIP_TYPE JobChangeItemExchangeTypeCondition = "item-equip-type"
	JobChangeItemExchangeTypeCondition_WEAPON_APPEARANCE JobChangeItemExchangeTypeCondition = "weapon-appearance"
	JobChangeItemExchangeTypeCondition_WEAPON_ENCHANT_GEM JobChangeItemExchangeTypeCondition = "weapon-enchant-gem"
)

func (t *JobChangeItemExchangeTypeCondition) UnmarshalText(text []byte) error {
	*t = JobChangeItemExchangeTypeCondition(string(text))
	return nil
}

