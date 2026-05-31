package game

import (
	"bnszs-data/models"
)

// Skillbookcatalogueitem 模型
type Skillbookcatalogueitem struct {
	models.Record
	Id                       int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	ServerType               SkillbookcatalogueitemServerType `bns:"server-type;key:true;required:true;max:0" json:"server-type" xml:"server-type,attr"`
	ParentSkill              string `bns:"parent-skill;max:0" json:"parent-skill" xml:"parent-skill,attr"`
	BaseSkill                string `bns:"base-skill;max:0" json:"base-skill" xml:"base-skill,attr"`
	ChangeSkill              []string `bns:"change-skill;repeat:4;max:0" json:"change-skill" xml:"change-skill,attr"`
	Row                      int8 `bns:"row;min:1;max:8;default:1" json:"row" xml:"row,attr"`
	Column                   int8 `bns:"column;min:1;max:4;default:1" json:"column" xml:"column,attr"`
	Job                      models.JobSeq `bns:"job;max:0;default:job-none" json:"job" xml:"job,attr"`
	EquipType                SkillbookcatalogueitemEquipType `bns:"equip-type;max:0;default:none" json:"equip-type" xml:"equip-type,attr"`
	Tier                     int8 `bns:"tier;min:1;max:8;default:1" json:"tier" xml:"tier,attr"`
	BaseSkillAcquireRoute    string `bns:"base-skill-acquire-route;max:0" json:"base-skill-acquire-route" xml:"base-skill-acquire-route,attr"`
	ChangeSkillAcquireRoute  []string `bns:"change-skill-acquire-route;repeat:4;max:0" json:"change-skill-acquire-route" xml:"change-skill-acquire-route,attr"`
	JobSpecialization        models.JobSeq `bns:"job-specialization;repeat:3;max:0;default:job-specialization-none" json:"job-specialization" xml:"job-specialization,attr"`
}

// 指定表名
func (Skillbookcatalogueitem) TableName() string {
	return "SkillbookcatalogueitemData.xml"
}

// 指定版本
func (Skillbookcatalogueitem) TableVersion() string {
	return "5.0"
}


// SkillbookcatalogueitemServerType 枚举类型定义
type SkillbookcatalogueitemServerType string

const (
	SkillbookcatalogueitemServerType_NCK SkillbookcatalogueitemServerType = "nck"
	SkillbookcatalogueitemServerType_NCK_NEO_GOLD SkillbookcatalogueitemServerType = "nck_neo_gold"
)

func (t *SkillbookcatalogueitemServerType) UnmarshalText(text []byte) error {
	*t = SkillbookcatalogueitemServerType(string(text))
	return nil
}


// SkillbookcatalogueitemEquipType 枚举类型定义
type SkillbookcatalogueitemEquipType string

const (
	SkillbookcatalogueitemEquipType_NONE SkillbookcatalogueitemEquipType = "none"
	SkillbookcatalogueitemEquipType_WEAPON SkillbookcatalogueitemEquipType = "weapon"
	SkillbookcatalogueitemEquipType_COSTUME SkillbookcatalogueitemEquipType = "costume"
	SkillbookcatalogueitemEquipType_EARRING SkillbookcatalogueitemEquipType = "earring"
	SkillbookcatalogueitemEquipType_EYEGLASS SkillbookcatalogueitemEquipType = "eyeglass"
	SkillbookcatalogueitemEquipType_HAT SkillbookcatalogueitemEquipType = "hat"
	SkillbookcatalogueitemEquipType_RING SkillbookcatalogueitemEquipType = "ring"
	SkillbookcatalogueitemEquipType_NECKLACE SkillbookcatalogueitemEquipType = "necklace"
	SkillbookcatalogueitemEquipType_GEM_1 SkillbookcatalogueitemEquipType = "gem-1"
	SkillbookcatalogueitemEquipType_GEM_2 SkillbookcatalogueitemEquipType = "gem-2"
	SkillbookcatalogueitemEquipType_GEM_3 SkillbookcatalogueitemEquipType = "gem-3"
	SkillbookcatalogueitemEquipType_GEM_4 SkillbookcatalogueitemEquipType = "gem-4"
	SkillbookcatalogueitemEquipType_GEM_5 SkillbookcatalogueitemEquipType = "gem-5"
	SkillbookcatalogueitemEquipType_GEM_6 SkillbookcatalogueitemEquipType = "gem-6"
	SkillbookcatalogueitemEquipType_GEM_7 SkillbookcatalogueitemEquipType = "gem-7"
	SkillbookcatalogueitemEquipType_GEM_8 SkillbookcatalogueitemEquipType = "gem-8"
	SkillbookcatalogueitemEquipType_ATTACH SkillbookcatalogueitemEquipType = "attach"
	SkillbookcatalogueitemEquipType_BELT SkillbookcatalogueitemEquipType = "belt"
	SkillbookcatalogueitemEquipType_BRACELET SkillbookcatalogueitemEquipType = "bracelet"
	SkillbookcatalogueitemEquipType_SOUL SkillbookcatalogueitemEquipType = "soul"
	SkillbookcatalogueitemEquipType_SOUL_2 SkillbookcatalogueitemEquipType = "soul-2"
	SkillbookcatalogueitemEquipType_GLOVES SkillbookcatalogueitemEquipType = "gloves"
	SkillbookcatalogueitemEquipType_PET_1 SkillbookcatalogueitemEquipType = "pet-1"
	SkillbookcatalogueitemEquipType_PET_2 SkillbookcatalogueitemEquipType = "pet-2"
	SkillbookcatalogueitemEquipType_RUNE_1 SkillbookcatalogueitemEquipType = "rune-1"
	SkillbookcatalogueitemEquipType_RUNE_2 SkillbookcatalogueitemEquipType = "rune-2"
	SkillbookcatalogueitemEquipType_NOVA SkillbookcatalogueitemEquipType = "nova"
	SkillbookcatalogueitemEquipType_BADGE_1_PREMIUM SkillbookcatalogueitemEquipType = "badge-1-premium"
	SkillbookcatalogueitemEquipType_BADGE_2_PREMIUM SkillbookcatalogueitemEquipType = "badge-2-premium"
	SkillbookcatalogueitemEquipType_BADGE_3_PREMIUM SkillbookcatalogueitemEquipType = "badge-3-premium"
	SkillbookcatalogueitemEquipType_BADGE_1_NORMAL SkillbookcatalogueitemEquipType = "badge-1-normal"
	SkillbookcatalogueitemEquipType_BADGE_2_NORMAL SkillbookcatalogueitemEquipType = "badge-2-normal"
	SkillbookcatalogueitemEquipType_BADGE_3_NORMAL SkillbookcatalogueitemEquipType = "badge-3-normal"
	SkillbookcatalogueitemEquipType_BADGE_APPEARANCE SkillbookcatalogueitemEquipType = "badge-appearance"
	SkillbookcatalogueitemEquipType_VEHICLE SkillbookcatalogueitemEquipType = "vehicle"
	SkillbookcatalogueitemEquipType_NORMAL_STATE_APPEARANCE SkillbookcatalogueitemEquipType = "normal-state-appearance"
	SkillbookcatalogueitemEquipType_IDLE_STATE_APPEARANCE SkillbookcatalogueitemEquipType = "idle-state-appearance"
	SkillbookcatalogueitemEquipType_CHATTING_SYMBOL SkillbookcatalogueitemEquipType = "chatting-symbol"
	SkillbookcatalogueitemEquipType_PORTRAIT_APPEARANCE SkillbookcatalogueitemEquipType = "portrait-appearance"
	SkillbookcatalogueitemEquipType_HYPERMOVE_APPEARANCE SkillbookcatalogueitemEquipType = "hypermove-appearance"
	SkillbookcatalogueitemEquipType_NAME_PLATE_APPEARANCE SkillbookcatalogueitemEquipType = "name-plate-appearance"
	SkillbookcatalogueitemEquipType_SPEECH_BUBBLE_APPEARANCE SkillbookcatalogueitemEquipType = "speech-bubble-appearance"
	SkillbookcatalogueitemEquipType_TALK_SOCIAL SkillbookcatalogueitemEquipType = "talk-social"
	SkillbookcatalogueitemEquipType_ARMLET_1 SkillbookcatalogueitemEquipType = "armlet-1"
	SkillbookcatalogueitemEquipType_ARMLET_2 SkillbookcatalogueitemEquipType = "armlet-2"
)

func (t *SkillbookcatalogueitemEquipType) UnmarshalText(text []byte) error {
	*t = SkillbookcatalogueitemEquipType(string(text))
	return nil
}

