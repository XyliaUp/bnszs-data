package game

import (
	"bnszs-data/models"
)

// EquipItemGuide 模型
type EquipItemGuide struct {
	models.Record
	Id                             int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	ItemGroup                      string `bns:"item-group;required:true;max:0" json:"item-group" xml:"item-group,attr"`
	ItemEquipType                  EquipItemGuideItemEquipType `bns:"item-equip-type;required:true;max:0" json:"item-equip-type" xml:"item-equip-type,attr"`
	ItemEquipJob                   models.JobSeq `bns:"item-equip-job;required:true;max:0" json:"item-equip-job" xml:"item-equip-job,attr"`
	ItemScore                      int32 `bns:"item-score;required:true;min:-2147483647" json:"item-score" xml:"item-score,attr"`
	RepresentativeItem             string `bns:"representative-item;required:true;max:0" json:"representative-item" xml:"representative-item,attr"`
	NextItemGuideList              []string `bns:"next-item-guide-list;repeat:3;max:0" json:"next-item-guide-list" xml:"next-item-guide-list,attr"`
	ImproveMainFeedList            []string `bns:"improve-main-feed-list;repeat:15;max:0" json:"improve-main-feed-list" xml:"improve-main-feed-list,attr"`
	ImproveSubFeedList             []string `bns:"improve-sub-feed-list;repeat:15;max:0" json:"improve-sub-feed-list" xml:"improve-sub-feed-list,attr"`
	TransformMainFeedList          []string `bns:"transform-main-feed-list;repeat:15;max:0" json:"transform-main-feed-list" xml:"transform-main-feed-list,attr"`
	TransformSubFeedList           []string `bns:"transform-sub-feed-list;repeat:15;max:0" json:"transform-sub-feed-list" xml:"transform-sub-feed-list,attr"`
	GrowthMainFeedList             []string `bns:"growth-main-feed-list;repeat:15;max:0" json:"growth-main-feed-list" xml:"growth-main-feed-list,attr"`
	GrowthSubFeedList              []string `bns:"growth-sub-feed-list;repeat:15;max:0" json:"growth-sub-feed-list" xml:"growth-sub-feed-list,attr"`
	ImproveSetList                 []string `bns:"improve-set-list;repeat:4;max:0" json:"improve-set-list" xml:"improve-set-list,attr"`
	ImproveOptionAcquireLevelList  []int8 `bns:"improve-option-acquire-level-list;repeat:5;min:-128;max:127;default:0" json:"improve-option-acquire-level-list" xml:"improve-option-acquire-level-list,attr"`
}

// 指定表名
func (EquipItemGuide) TableName() string {
	return "EquipItemGuideData.xml"
}

// 指定版本
func (EquipItemGuide) TableVersion() string {
	return "1.2"
}


// EquipItemGuideItemEquipType 枚举类型定义
type EquipItemGuideItemEquipType string

const (
	EquipItemGuideItemEquipType_NONE EquipItemGuideItemEquipType = "none"
	EquipItemGuideItemEquipType_WEAPON EquipItemGuideItemEquipType = "weapon"
	EquipItemGuideItemEquipType_COSTUME EquipItemGuideItemEquipType = "costume"
	EquipItemGuideItemEquipType_EARRING EquipItemGuideItemEquipType = "earring"
	EquipItemGuideItemEquipType_EYEGLASS EquipItemGuideItemEquipType = "eyeglass"
	EquipItemGuideItemEquipType_HAT EquipItemGuideItemEquipType = "hat"
	EquipItemGuideItemEquipType_RING EquipItemGuideItemEquipType = "ring"
	EquipItemGuideItemEquipType_NECKLACE EquipItemGuideItemEquipType = "necklace"
	EquipItemGuideItemEquipType_GEM_1 EquipItemGuideItemEquipType = "gem-1"
	EquipItemGuideItemEquipType_GEM_2 EquipItemGuideItemEquipType = "gem-2"
	EquipItemGuideItemEquipType_GEM_3 EquipItemGuideItemEquipType = "gem-3"
	EquipItemGuideItemEquipType_GEM_4 EquipItemGuideItemEquipType = "gem-4"
	EquipItemGuideItemEquipType_GEM_5 EquipItemGuideItemEquipType = "gem-5"
	EquipItemGuideItemEquipType_GEM_6 EquipItemGuideItemEquipType = "gem-6"
	EquipItemGuideItemEquipType_GEM_7 EquipItemGuideItemEquipType = "gem-7"
	EquipItemGuideItemEquipType_GEM_8 EquipItemGuideItemEquipType = "gem-8"
	EquipItemGuideItemEquipType_ATTACH EquipItemGuideItemEquipType = "attach"
	EquipItemGuideItemEquipType_BELT EquipItemGuideItemEquipType = "belt"
	EquipItemGuideItemEquipType_BRACELET EquipItemGuideItemEquipType = "bracelet"
	EquipItemGuideItemEquipType_SOUL EquipItemGuideItemEquipType = "soul"
	EquipItemGuideItemEquipType_SOUL_2 EquipItemGuideItemEquipType = "soul-2"
	EquipItemGuideItemEquipType_GLOVES EquipItemGuideItemEquipType = "gloves"
	EquipItemGuideItemEquipType_PET_1 EquipItemGuideItemEquipType = "pet-1"
	EquipItemGuideItemEquipType_PET_2 EquipItemGuideItemEquipType = "pet-2"
	EquipItemGuideItemEquipType_RUNE_1 EquipItemGuideItemEquipType = "rune-1"
	EquipItemGuideItemEquipType_RUNE_2 EquipItemGuideItemEquipType = "rune-2"
	EquipItemGuideItemEquipType_NOVA EquipItemGuideItemEquipType = "nova"
	EquipItemGuideItemEquipType_BADGE_1_PREMIUM EquipItemGuideItemEquipType = "badge-1-premium"
	EquipItemGuideItemEquipType_BADGE_2_PREMIUM EquipItemGuideItemEquipType = "badge-2-premium"
	EquipItemGuideItemEquipType_BADGE_3_PREMIUM EquipItemGuideItemEquipType = "badge-3-premium"
	EquipItemGuideItemEquipType_BADGE_1_NORMAL EquipItemGuideItemEquipType = "badge-1-normal"
	EquipItemGuideItemEquipType_BADGE_2_NORMAL EquipItemGuideItemEquipType = "badge-2-normal"
	EquipItemGuideItemEquipType_BADGE_3_NORMAL EquipItemGuideItemEquipType = "badge-3-normal"
	EquipItemGuideItemEquipType_BADGE_APPEARANCE EquipItemGuideItemEquipType = "badge-appearance"
	EquipItemGuideItemEquipType_VEHICLE EquipItemGuideItemEquipType = "vehicle"
	EquipItemGuideItemEquipType_NORMAL_STATE_APPEARANCE EquipItemGuideItemEquipType = "normal-state-appearance"
	EquipItemGuideItemEquipType_IDLE_STATE_APPEARANCE EquipItemGuideItemEquipType = "idle-state-appearance"
	EquipItemGuideItemEquipType_CHATTING_SYMBOL EquipItemGuideItemEquipType = "chatting-symbol"
	EquipItemGuideItemEquipType_PORTRAIT_APPEARANCE EquipItemGuideItemEquipType = "portrait-appearance"
	EquipItemGuideItemEquipType_HYPERMOVE_APPEARANCE EquipItemGuideItemEquipType = "hypermove-appearance"
	EquipItemGuideItemEquipType_NAME_PLATE_APPEARANCE EquipItemGuideItemEquipType = "name-plate-appearance"
	EquipItemGuideItemEquipType_SPEECH_BUBBLE_APPEARANCE EquipItemGuideItemEquipType = "speech-bubble-appearance"
	EquipItemGuideItemEquipType_TALK_SOCIAL EquipItemGuideItemEquipType = "talk-social"
	EquipItemGuideItemEquipType_ARMLET_1 EquipItemGuideItemEquipType = "armlet-1"
	EquipItemGuideItemEquipType_ARMLET_2 EquipItemGuideItemEquipType = "armlet-2"
)

func (t *EquipItemGuideItemEquipType) UnmarshalText(text []byte) error {
	*t = EquipItemGuideItemEquipType(string(text))
	return nil
}

