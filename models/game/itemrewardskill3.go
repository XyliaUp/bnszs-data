package game

import (
	"bnszs-data/models"
)

// Itemrewardskill3 模型
type Itemrewardskill3 struct {
	models.Record
	Job                      models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	HeadSkillId              string `bns:"head-skill-id;key:true;required:true;max:0" json:"head-skill-id" xml:"head-skill-id,attr"`
	ChangeSkillId            []string `bns:"change-skill-id;repeat:15;max:0" json:"change-skill-id" xml:"change-skill-id,attr"`
	HeadSkillAcquireRoute    string `bns:"head-skill-acquire-route;max:0" json:"head-skill-acquire-route" xml:"head-skill-acquire-route,attr"`
	ChangeSkillAcquireRoute  []string `bns:"change-skill-acquire-route;repeat:15;max:0" json:"change-skill-acquire-route" xml:"change-skill-acquire-route,attr"`
	EquipType                Itemrewardskill3EquipType `bns:"equip-type;max:0;default:none" json:"equip-type" xml:"equip-type,attr"`
}

// 指定表名
func (Itemrewardskill3) TableName() string {
	return "Itemrewardskill3Data.xml"
}

// 指定版本
func (Itemrewardskill3) TableVersion() string {
	return "1.0"
}


// Itemrewardskill3EquipType 枚举类型定义
type Itemrewardskill3EquipType string

const (
	Itemrewardskill3EquipType_NONE Itemrewardskill3EquipType = "none"
	Itemrewardskill3EquipType_WEAPON Itemrewardskill3EquipType = "weapon"
	Itemrewardskill3EquipType_COSTUME Itemrewardskill3EquipType = "costume"
	Itemrewardskill3EquipType_EARRING Itemrewardskill3EquipType = "earring"
	Itemrewardskill3EquipType_EYEGLASS Itemrewardskill3EquipType = "eyeglass"
	Itemrewardskill3EquipType_HAT Itemrewardskill3EquipType = "hat"
	Itemrewardskill3EquipType_RING Itemrewardskill3EquipType = "ring"
	Itemrewardskill3EquipType_NECKLACE Itemrewardskill3EquipType = "necklace"
	Itemrewardskill3EquipType_GEM_1 Itemrewardskill3EquipType = "gem-1"
	Itemrewardskill3EquipType_GEM_2 Itemrewardskill3EquipType = "gem-2"
	Itemrewardskill3EquipType_GEM_3 Itemrewardskill3EquipType = "gem-3"
	Itemrewardskill3EquipType_GEM_4 Itemrewardskill3EquipType = "gem-4"
	Itemrewardskill3EquipType_GEM_5 Itemrewardskill3EquipType = "gem-5"
	Itemrewardskill3EquipType_GEM_6 Itemrewardskill3EquipType = "gem-6"
	Itemrewardskill3EquipType_GEM_7 Itemrewardskill3EquipType = "gem-7"
	Itemrewardskill3EquipType_GEM_8 Itemrewardskill3EquipType = "gem-8"
	Itemrewardskill3EquipType_ATTACH Itemrewardskill3EquipType = "attach"
	Itemrewardskill3EquipType_BELT Itemrewardskill3EquipType = "belt"
	Itemrewardskill3EquipType_BRACELET Itemrewardskill3EquipType = "bracelet"
	Itemrewardskill3EquipType_SOUL Itemrewardskill3EquipType = "soul"
	Itemrewardskill3EquipType_SOUL_2 Itemrewardskill3EquipType = "soul-2"
	Itemrewardskill3EquipType_GLOVES Itemrewardskill3EquipType = "gloves"
	Itemrewardskill3EquipType_PET_1 Itemrewardskill3EquipType = "pet-1"
	Itemrewardskill3EquipType_PET_2 Itemrewardskill3EquipType = "pet-2"
	Itemrewardskill3EquipType_RUNE_1 Itemrewardskill3EquipType = "rune-1"
	Itemrewardskill3EquipType_RUNE_2 Itemrewardskill3EquipType = "rune-2"
	Itemrewardskill3EquipType_NOVA Itemrewardskill3EquipType = "nova"
	Itemrewardskill3EquipType_BADGE_1_PREMIUM Itemrewardskill3EquipType = "badge-1-premium"
	Itemrewardskill3EquipType_BADGE_2_PREMIUM Itemrewardskill3EquipType = "badge-2-premium"
	Itemrewardskill3EquipType_BADGE_3_PREMIUM Itemrewardskill3EquipType = "badge-3-premium"
	Itemrewardskill3EquipType_BADGE_1_NORMAL Itemrewardskill3EquipType = "badge-1-normal"
	Itemrewardskill3EquipType_BADGE_2_NORMAL Itemrewardskill3EquipType = "badge-2-normal"
	Itemrewardskill3EquipType_BADGE_3_NORMAL Itemrewardskill3EquipType = "badge-3-normal"
	Itemrewardskill3EquipType_BADGE_APPEARANCE Itemrewardskill3EquipType = "badge-appearance"
	Itemrewardskill3EquipType_VEHICLE Itemrewardskill3EquipType = "vehicle"
	Itemrewardskill3EquipType_NORMAL_STATE_APPEARANCE Itemrewardskill3EquipType = "normal-state-appearance"
	Itemrewardskill3EquipType_IDLE_STATE_APPEARANCE Itemrewardskill3EquipType = "idle-state-appearance"
	Itemrewardskill3EquipType_CHATTING_SYMBOL Itemrewardskill3EquipType = "chatting-symbol"
	Itemrewardskill3EquipType_PORTRAIT_APPEARANCE Itemrewardskill3EquipType = "portrait-appearance"
	Itemrewardskill3EquipType_HYPERMOVE_APPEARANCE Itemrewardskill3EquipType = "hypermove-appearance"
	Itemrewardskill3EquipType_NAME_PLATE_APPEARANCE Itemrewardskill3EquipType = "name-plate-appearance"
	Itemrewardskill3EquipType_SPEECH_BUBBLE_APPEARANCE Itemrewardskill3EquipType = "speech-bubble-appearance"
	Itemrewardskill3EquipType_TALK_SOCIAL Itemrewardskill3EquipType = "talk-social"
	Itemrewardskill3EquipType_ARMLET_1 Itemrewardskill3EquipType = "armlet-1"
	Itemrewardskill3EquipType_ARMLET_2 Itemrewardskill3EquipType = "armlet-2"
)

func (t *Itemrewardskill3EquipType) UnmarshalText(text []byte) error {
	*t = Itemrewardskill3EquipType(string(text))
	return nil
}

