package game

import (
	"bnszs-data/models"
)

// SetItem 模型
type SetItem struct {
	models.Record
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                    SetItemPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Count1Effect                 []string `bns:"count-1-effect;repeat:2;max:0" json:"count-1-effect" xml:"count-1-effect,attr"`
	Count2Effect                 []string `bns:"count-2-effect;repeat:2;max:0" json:"count-2-effect" xml:"count-2-effect,attr"`
	Count3Effect                 []string `bns:"count-3-effect;repeat:2;max:0" json:"count-3-effect" xml:"count-3-effect,attr"`
	Count4Effect                 []string `bns:"count-4-effect;repeat:2;max:0" json:"count-4-effect" xml:"count-4-effect,attr"`
	Count5Effect                 []string `bns:"count-5-effect;repeat:2;max:0" json:"count-5-effect" xml:"count-5-effect,attr"`
	Count6Effect                 []string `bns:"count-6-effect;repeat:2;max:0" json:"count-6-effect" xml:"count-6-effect,attr"`
	Count7Effect                 []string `bns:"count-7-effect;repeat:2;max:0" json:"count-7-effect" xml:"count-7-effect,attr"`
	Count8Effect                 []string `bns:"count-8-effect;repeat:2;max:0" json:"count-8-effect" xml:"count-8-effect,attr"`
	Count9Effect                 []string `bns:"count-9-effect;repeat:2;max:0" json:"count-9-effect" xml:"count-9-effect,attr"`
	Count10Effect                []string `bns:"count-10-effect;repeat:2;max:0" json:"count-10-effect" xml:"count-10-effect,attr"`
	Count1SkillModifyInfoGroup   []string `bns:"count-1-skill-modify-info-group;repeat:10;max:0" json:"count-1-skill-modify-info-group" xml:"count-1-skill-modify-info-group,attr"`
	Count2SkillModifyInfoGroup   []string `bns:"count-2-skill-modify-info-group;repeat:10;max:0" json:"count-2-skill-modify-info-group" xml:"count-2-skill-modify-info-group,attr"`
	Count3SkillModifyInfoGroup   []string `bns:"count-3-skill-modify-info-group;repeat:10;max:0" json:"count-3-skill-modify-info-group" xml:"count-3-skill-modify-info-group,attr"`
	Count4SkillModifyInfoGroup   []string `bns:"count-4-skill-modify-info-group;repeat:10;max:0" json:"count-4-skill-modify-info-group" xml:"count-4-skill-modify-info-group,attr"`
	Count5SkillModifyInfoGroup   []string `bns:"count-5-skill-modify-info-group;repeat:10;max:0" json:"count-5-skill-modify-info-group" xml:"count-5-skill-modify-info-group,attr"`
	Count6SkillModifyInfoGroup   []string `bns:"count-6-skill-modify-info-group;repeat:10;max:0" json:"count-6-skill-modify-info-group" xml:"count-6-skill-modify-info-group,attr"`
	Count7SkillModifyInfoGroup   []string `bns:"count-7-skill-modify-info-group;repeat:10;max:0" json:"count-7-skill-modify-info-group" xml:"count-7-skill-modify-info-group,attr"`
	Count8SkillModifyInfoGroup   []string `bns:"count-8-skill-modify-info-group;repeat:10;max:0" json:"count-8-skill-modify-info-group" xml:"count-8-skill-modify-info-group,attr"`
	Count9SkillModifyInfoGroup   []string `bns:"count-9-skill-modify-info-group;repeat:10;max:0" json:"count-9-skill-modify-info-group" xml:"count-9-skill-modify-info-group,attr"`
	Count10SkillModifyInfoGroup  []string `bns:"count-10-skill-modify-info-group;repeat:10;max:0" json:"count-10-skill-modify-info-group" xml:"count-10-skill-modify-info-group,attr"`
	Count1Tooltip                []bool `bns:"count-1-tooltip;repeat:2;max:0;default:n" json:"count-1-tooltip" xml:"count-1-tooltip,attr"`
	Count2Tooltip                []bool `bns:"count-2-tooltip;repeat:2;max:0;default:n" json:"count-2-tooltip" xml:"count-2-tooltip,attr"`
	Count3Tooltip                []bool `bns:"count-3-tooltip;repeat:2;max:0;default:n" json:"count-3-tooltip" xml:"count-3-tooltip,attr"`
	Count4Tooltip                []bool `bns:"count-4-tooltip;repeat:2;max:0;default:n" json:"count-4-tooltip" xml:"count-4-tooltip,attr"`
	Count5Tooltip                []bool `bns:"count-5-tooltip;repeat:2;max:0;default:n" json:"count-5-tooltip" xml:"count-5-tooltip,attr"`
	Count6Tooltip                []bool `bns:"count-6-tooltip;repeat:2;max:0;default:n" json:"count-6-tooltip" xml:"count-6-tooltip,attr"`
	Count7Tooltip                []bool `bns:"count-7-tooltip;repeat:2;max:0;default:n" json:"count-7-tooltip" xml:"count-7-tooltip,attr"`
	Count8Tooltip                []bool `bns:"count-8-tooltip;repeat:2;max:0;default:n" json:"count-8-tooltip" xml:"count-8-tooltip,attr"`
	Count9Tooltip                []bool `bns:"count-9-tooltip;repeat:2;max:0;default:n" json:"count-9-tooltip" xml:"count-9-tooltip,attr"`
	Count10Tooltip               []bool `bns:"count-10-tooltip;repeat:2;max:0;default:n" json:"count-10-tooltip" xml:"count-10-tooltip,attr"`
	Count1Talksocial             []string `bns:"count-1-talksocial;repeat:8;max:0" json:"count-1-talksocial" xml:"count-1-talksocial,attr"`
	Count2Talksocial             []string `bns:"count-2-talksocial;repeat:8;max:0" json:"count-2-talksocial" xml:"count-2-talksocial,attr"`
	Count3Talksocial             []string `bns:"count-3-talksocial;repeat:8;max:0" json:"count-3-talksocial" xml:"count-3-talksocial,attr"`
	Count4Talksocial             []string `bns:"count-4-talksocial;repeat:8;max:0" json:"count-4-talksocial" xml:"count-4-talksocial,attr"`
	Count5Talksocial             []string `bns:"count-5-talksocial;repeat:8;max:0" json:"count-5-talksocial" xml:"count-5-talksocial,attr"`
	Count6Talksocial             []string `bns:"count-6-talksocial;repeat:8;max:0" json:"count-6-talksocial" xml:"count-6-talksocial,attr"`
	Count7Talksocial             []string `bns:"count-7-talksocial;repeat:8;max:0" json:"count-7-talksocial" xml:"count-7-talksocial,attr"`
	Count8Talksocial             []string `bns:"count-8-talksocial;repeat:8;max:0" json:"count-8-talksocial" xml:"count-8-talksocial,attr"`
	Count9Talksocial             []string `bns:"count-9-talksocial;repeat:8;max:0" json:"count-9-talksocial" xml:"count-9-talksocial,attr"`
	Count10Talksocial            []string `bns:"count-10-talksocial;repeat:8;max:0" json:"count-10-talksocial" xml:"count-10-talksocial,attr"`
	Count1SkillSkin              string `bns:"count-1-skill-skin;max:0" json:"count-1-skill-skin" xml:"count-1-skill-skin,attr"`
	Count2SkillSkin              string `bns:"count-2-skill-skin;max:0" json:"count-2-skill-skin" xml:"count-2-skill-skin,attr"`
	Count3SkillSkin              string `bns:"count-3-skill-skin;max:0" json:"count-3-skill-skin" xml:"count-3-skill-skin,attr"`
	Count4SkillSkin              string `bns:"count-4-skill-skin;max:0" json:"count-4-skill-skin" xml:"count-4-skill-skin,attr"`
	Count5SkillSkin              string `bns:"count-5-skill-skin;max:0" json:"count-5-skill-skin" xml:"count-5-skill-skin,attr"`
	Count6SkillSkin              string `bns:"count-6-skill-skin;max:0" json:"count-6-skill-skin" xml:"count-6-skill-skin,attr"`
	Count7SkillSkin              string `bns:"count-7-skill-skin;max:0" json:"count-7-skill-skin" xml:"count-7-skill-skin,attr"`
	Count8SkillSkin              string `bns:"count-8-skill-skin;max:0" json:"count-8-skill-skin" xml:"count-8-skill-skin,attr"`
	Count9SkillSkin              string `bns:"count-9-skill-skin;max:0" json:"count-9-skill-skin" xml:"count-9-skill-skin,attr"`
	Count10SkillSkin             string `bns:"count-10-skill-skin;max:0" json:"count-10-skill-skin" xml:"count-10-skill-skin,attr"`
	Name2                        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	SlotName                     []string `bns:"slot-name;repeat:10;max:0" json:"slot-name" xml:"slot-name,attr"`
	SlotTagIcon                  []models.Icon `bns:"slot-tag-icon;repeat:10;max:32767" json:"slot-tag-icon" xml:"slot-tag-icon,attr"`
	SlotEquipType                SetItemSlotEquipType `bns:"slot-equip-type;repeat:10;max:0;default:none" json:"slot-equip-type" xml:"slot-equip-type,attr"`
}

// 指定表名
func (SetItem) TableName() string {
	return "SetItemData.xml"
}

// 指定版本
func (SetItem) TableVersion() string {
	return "1.19"
}


// SetItemPublisher 枚举类型定义
type SetItemPublisher string

const (
	SetItemPublisher_NONE SetItemPublisher = "NONE"
	SetItemPublisher_NCK SetItemPublisher = "NCK"
	SetItemPublisher_NCA SetItemPublisher = "NCA"
	SetItemPublisher_NCJ SetItemPublisher = "NCJ"
	SetItemPublisher_NCT SetItemPublisher = "NCT"
	SetItemPublisher_INV SetItemPublisher = "INV"
	SetItemPublisher_TX SetItemPublisher = "TX"
	SetItemPublisher_NCK_NEO_GOLD SetItemPublisher = "NCK_NEO_GOLD"
)

func (t *SetItemPublisher) UnmarshalText(text []byte) error {
	*t = SetItemPublisher(string(text))
	return nil
}


// SetItemSlotEquipType 枚举类型定义
type SetItemSlotEquipType string

const (
	SetItemSlotEquipType_NONE SetItemSlotEquipType = "none"
	SetItemSlotEquipType_WEAPON SetItemSlotEquipType = "weapon"
	SetItemSlotEquipType_COSTUME SetItemSlotEquipType = "costume"
	SetItemSlotEquipType_EARRING SetItemSlotEquipType = "earring"
	SetItemSlotEquipType_EYEGLASS SetItemSlotEquipType = "eyeglass"
	SetItemSlotEquipType_HAT SetItemSlotEquipType = "hat"
	SetItemSlotEquipType_RING SetItemSlotEquipType = "ring"
	SetItemSlotEquipType_NECKLACE SetItemSlotEquipType = "necklace"
	SetItemSlotEquipType_GEM_1 SetItemSlotEquipType = "gem-1"
	SetItemSlotEquipType_GEM_2 SetItemSlotEquipType = "gem-2"
	SetItemSlotEquipType_GEM_3 SetItemSlotEquipType = "gem-3"
	SetItemSlotEquipType_GEM_4 SetItemSlotEquipType = "gem-4"
	SetItemSlotEquipType_GEM_5 SetItemSlotEquipType = "gem-5"
	SetItemSlotEquipType_GEM_6 SetItemSlotEquipType = "gem-6"
	SetItemSlotEquipType_GEM_7 SetItemSlotEquipType = "gem-7"
	SetItemSlotEquipType_GEM_8 SetItemSlotEquipType = "gem-8"
	SetItemSlotEquipType_ATTACH SetItemSlotEquipType = "attach"
	SetItemSlotEquipType_BELT SetItemSlotEquipType = "belt"
	SetItemSlotEquipType_BRACELET SetItemSlotEquipType = "bracelet"
	SetItemSlotEquipType_SOUL SetItemSlotEquipType = "soul"
	SetItemSlotEquipType_SOUL_2 SetItemSlotEquipType = "soul-2"
	SetItemSlotEquipType_GLOVES SetItemSlotEquipType = "gloves"
	SetItemSlotEquipType_PET_1 SetItemSlotEquipType = "pet-1"
	SetItemSlotEquipType_PET_2 SetItemSlotEquipType = "pet-2"
	SetItemSlotEquipType_RUNE_1 SetItemSlotEquipType = "rune-1"
	SetItemSlotEquipType_RUNE_2 SetItemSlotEquipType = "rune-2"
	SetItemSlotEquipType_NOVA SetItemSlotEquipType = "nova"
	SetItemSlotEquipType_BADGE_1_PREMIUM SetItemSlotEquipType = "badge-1-premium"
	SetItemSlotEquipType_BADGE_2_PREMIUM SetItemSlotEquipType = "badge-2-premium"
	SetItemSlotEquipType_BADGE_3_PREMIUM SetItemSlotEquipType = "badge-3-premium"
	SetItemSlotEquipType_BADGE_1_NORMAL SetItemSlotEquipType = "badge-1-normal"
	SetItemSlotEquipType_BADGE_2_NORMAL SetItemSlotEquipType = "badge-2-normal"
	SetItemSlotEquipType_BADGE_3_NORMAL SetItemSlotEquipType = "badge-3-normal"
	SetItemSlotEquipType_BADGE_APPEARANCE SetItemSlotEquipType = "badge-appearance"
	SetItemSlotEquipType_VEHICLE SetItemSlotEquipType = "vehicle"
	SetItemSlotEquipType_NORMAL_STATE_APPEARANCE SetItemSlotEquipType = "normal-state-appearance"
	SetItemSlotEquipType_IDLE_STATE_APPEARANCE SetItemSlotEquipType = "idle-state-appearance"
	SetItemSlotEquipType_CHATTING_SYMBOL SetItemSlotEquipType = "chatting-symbol"
	SetItemSlotEquipType_PORTRAIT_APPEARANCE SetItemSlotEquipType = "portrait-appearance"
	SetItemSlotEquipType_HYPERMOVE_APPEARANCE SetItemSlotEquipType = "hypermove-appearance"
	SetItemSlotEquipType_NAME_PLATE_APPEARANCE SetItemSlotEquipType = "name-plate-appearance"
	SetItemSlotEquipType_SPEECH_BUBBLE_APPEARANCE SetItemSlotEquipType = "speech-bubble-appearance"
	SetItemSlotEquipType_TALK_SOCIAL SetItemSlotEquipType = "talk-social"
	SetItemSlotEquipType_ARMLET_1 SetItemSlotEquipType = "armlet-1"
	SetItemSlotEquipType_ARMLET_2 SetItemSlotEquipType = "armlet-2"
)

func (t *SetItemSlotEquipType) UnmarshalText(text []byte) error {
	*t = SetItemSlotEquipType(string(text))
	return nil
}

