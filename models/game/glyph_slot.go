package game

import (
	"bnszs-data/models"
)

// GlyphSlot 模型
type GlyphSlot struct {
	models.Record
	Slot                     int8 `bns:"slot;key:true;required:true;min:1;max:30" json:"slot" xml:"slot,attr"`
	SlotType                 GlyphSlotSlotType `bns:"slot-type;required:true;max:0" json:"slot-type" xml:"slot-type,attr"`
	SlotColor                GlyphSlotSlotColor `bns:"slot-color;max:0;default:none" json:"slot-color" xml:"slot-color,attr"`
	RequiredLevel            int32 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel     int32 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredSealedDungeon    string `bns:"required-sealed-dungeon;max:0" json:"required-sealed-dungeon" xml:"required-sealed-dungeon,attr"`
	RequiredSealedLevel      int16 `bns:"required-sealed-level;max:32767;default:0" json:"required-sealed-level" xml:"required-sealed-level,attr"`
	RequiredQuestId          int16 `bns:"required-quest-id;max:32001;default:0" json:"required-quest-id" xml:"required-quest-id,attr"`
	RequiredAchievementId    int16 `bns:"required-achievement-id;max:11000;default:0" json:"required-achievement-id" xml:"required-achievement-id,attr"`
	RequiredAchievementStep  int16 `bns:"required-achievement-step;max:8;default:0" json:"required-achievement-step" xml:"required-achievement-step,attr"`
	CostMoney                int32 `bns:"cost-money;default:0" json:"cost-money" xml:"cost-money,attr"`
	CostItem                 []string `bns:"cost-item;repeat:4;max:0" json:"cost-item" xml:"cost-item,attr"`
	CostItemCount            []int16 `bns:"cost-item-count;repeat:4;max:30000;default:0" json:"cost-item-count" xml:"cost-item-count,attr"`
}

// 指定表名
func (GlyphSlot) TableName() string {
	return "GlyphSlotData.xml"
}

// 指定版本
func (GlyphSlot) TableVersion() string {
	return "5.0"
}


// GlyphSlotSlotType 枚举类型定义
type GlyphSlotSlotType string

const (
	GlyphSlotSlotType_NONE GlyphSlotSlotType = "none"
	GlyphSlotSlotType_NORMAL GlyphSlotSlotType = "normal"
	GlyphSlotSlotType_SPECIAL GlyphSlotSlotType = "special"
	GlyphSlotSlotType_MATERIAL GlyphSlotSlotType = "material"
)

func (t *GlyphSlotSlotType) UnmarshalText(text []byte) error {
	*t = GlyphSlotSlotType(string(text))
	return nil
}


// GlyphSlotSlotColor 枚举类型定义
type GlyphSlotSlotColor string

const (
	GlyphSlotSlotColor_NONE GlyphSlotSlotColor = "none"
	GlyphSlotSlotColor_RED GlyphSlotSlotColor = "red"
	GlyphSlotSlotColor_YELLOW GlyphSlotSlotColor = "yellow"
	GlyphSlotSlotColor_BLUE GlyphSlotSlotColor = "blue"
)

func (t *GlyphSlotSlotColor) UnmarshalText(text []byte) error {
	*t = GlyphSlotSlotColor(string(text))
	return nil
}

