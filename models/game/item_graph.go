package game

import (
	"bnszs-data/models"
)

// ItemGraph 模型
type ItemGraph struct {
	models.Record
	ItemGraphSeed  ItemGraphSeed `bns:"seed" json:"seed" xml:"seed"`
	ItemGraphEdge  ItemGraphEdge `bns:"edge" json:"edge" xml:"edge"`
}

// 指定表名
func (ItemGraph) TableName() string {
	return "ItemGraphData.xml"
}

// 指定版本
func (ItemGraph) TableVersion() string {
	return "1.16"
}


// ItemGraphSeed 子结构
type ItemGraphSeed struct {
	SeedItem          []string `bns:"seed-item;repeat:42;max:0" json:"seed-item" xml:"seed-item,attr"`
	SeedItemGroup     string `bns:"seed-item-group;max:0" json:"seed-item-group" xml:"seed-item-group,attr"`
	SeedItemSubGroup  ItemGraphSeedSeedItemSubGroup `bns:"seed-item-sub-group;repeat:42;max:0;default:sub-group-1" json:"seed-item-sub-group" xml:"seed-item-sub-group,attr"`
	NodeType          ItemGraphSeedNodeType `bns:"node-type;required:true;max:0" json:"node-type" xml:"node-type,attr"`
	AttributeGroup    ItemGraphSeedAttributeGroup `bns:"attribute-group;max:0;default:none" json:"attribute-group" xml:"attribute-group,attr"`
	ItemEquipType     ItemGraphSeedItemEquipType `bns:"item-equip-type;required:true;max:0" json:"item-equip-type" xml:"item-equip-type,attr"`
	GrowthCategory    ItemGraphSeedGrowthCategory `bns:"growth-category;max:0;default:none" json:"growth-category" xml:"growth-category,attr"`
	Row               int16 `bns:"row;max:30000;default:0" json:"row" xml:"row,attr"`
	Column            int16 `bns:"column;max:30000;default:0" json:"column" xml:"column,attr"`
}

// ItemGraphSeedSeedItemSubGroup 枚举类型定义
type ItemGraphSeedSeedItemSubGroup string

const (
	ItemGraphSeedSeedItemSubGroup_SUB_GROUP_1 ItemGraphSeedSeedItemSubGroup = "sub-group-1"
	ItemGraphSeedSeedItemSubGroup_SUB_GROUP_2 ItemGraphSeedSeedItemSubGroup = "sub-group-2"
)

func (t *ItemGraphSeedSeedItemSubGroup) UnmarshalText(text []byte) error {
	*t = ItemGraphSeedSeedItemSubGroup(string(text))
	return nil
}


// ItemGraphSeedNodeType 枚举类型定义
type ItemGraphSeedNodeType string

const (
	ItemGraphSeedNodeType_SEED_NORMAL ItemGraphSeedNodeType = "seed-normal"
	ItemGraphSeedNodeType_SEED_BLACK_SKY ItemGraphSeedNodeType = "seed-black-sky"
)

func (t *ItemGraphSeedNodeType) UnmarshalText(text []byte) error {
	*t = ItemGraphSeedNodeType(string(text))
	return nil
}


// ItemGraphSeedAttributeGroup 枚举类型定义
type ItemGraphSeedAttributeGroup string

const (
	ItemGraphSeedAttributeGroup_NONE ItemGraphSeedAttributeGroup = "none"
	ItemGraphSeedAttributeGroup_ATTRIBUTE_GROUP_1 ItemGraphSeedAttributeGroup = "attribute-group-1"
	ItemGraphSeedAttributeGroup_ATTRIBUTE_GROUP_2 ItemGraphSeedAttributeGroup = "attribute-group-2"
)

func (t *ItemGraphSeedAttributeGroup) UnmarshalText(text []byte) error {
	*t = ItemGraphSeedAttributeGroup(string(text))
	return nil
}


// ItemGraphSeedItemEquipType 枚举类型定义
type ItemGraphSeedItemEquipType string

const (
	ItemGraphSeedItemEquipType_NONE ItemGraphSeedItemEquipType = "none"
	ItemGraphSeedItemEquipType_WEAPON ItemGraphSeedItemEquipType = "weapon"
	ItemGraphSeedItemEquipType_COSTUME ItemGraphSeedItemEquipType = "costume"
	ItemGraphSeedItemEquipType_EARRING ItemGraphSeedItemEquipType = "earring"
	ItemGraphSeedItemEquipType_EYEGLASS ItemGraphSeedItemEquipType = "eyeglass"
	ItemGraphSeedItemEquipType_HAT ItemGraphSeedItemEquipType = "hat"
	ItemGraphSeedItemEquipType_RING ItemGraphSeedItemEquipType = "ring"
	ItemGraphSeedItemEquipType_NECKLACE ItemGraphSeedItemEquipType = "necklace"
	ItemGraphSeedItemEquipType_GEM_1 ItemGraphSeedItemEquipType = "gem-1"
	ItemGraphSeedItemEquipType_GEM_2 ItemGraphSeedItemEquipType = "gem-2"
	ItemGraphSeedItemEquipType_GEM_3 ItemGraphSeedItemEquipType = "gem-3"
	ItemGraphSeedItemEquipType_GEM_4 ItemGraphSeedItemEquipType = "gem-4"
	ItemGraphSeedItemEquipType_GEM_5 ItemGraphSeedItemEquipType = "gem-5"
	ItemGraphSeedItemEquipType_GEM_6 ItemGraphSeedItemEquipType = "gem-6"
	ItemGraphSeedItemEquipType_GEM_7 ItemGraphSeedItemEquipType = "gem-7"
	ItemGraphSeedItemEquipType_GEM_8 ItemGraphSeedItemEquipType = "gem-8"
	ItemGraphSeedItemEquipType_ATTACH ItemGraphSeedItemEquipType = "attach"
	ItemGraphSeedItemEquipType_BELT ItemGraphSeedItemEquipType = "belt"
	ItemGraphSeedItemEquipType_BRACELET ItemGraphSeedItemEquipType = "bracelet"
	ItemGraphSeedItemEquipType_SOUL ItemGraphSeedItemEquipType = "soul"
	ItemGraphSeedItemEquipType_SOUL_2 ItemGraphSeedItemEquipType = "soul-2"
	ItemGraphSeedItemEquipType_GLOVES ItemGraphSeedItemEquipType = "gloves"
	ItemGraphSeedItemEquipType_PET_1 ItemGraphSeedItemEquipType = "pet-1"
	ItemGraphSeedItemEquipType_PET_2 ItemGraphSeedItemEquipType = "pet-2"
	ItemGraphSeedItemEquipType_RUNE_1 ItemGraphSeedItemEquipType = "rune-1"
	ItemGraphSeedItemEquipType_RUNE_2 ItemGraphSeedItemEquipType = "rune-2"
	ItemGraphSeedItemEquipType_NOVA ItemGraphSeedItemEquipType = "nova"
	ItemGraphSeedItemEquipType_BADGE_1_PREMIUM ItemGraphSeedItemEquipType = "badge-1-premium"
	ItemGraphSeedItemEquipType_BADGE_2_PREMIUM ItemGraphSeedItemEquipType = "badge-2-premium"
	ItemGraphSeedItemEquipType_BADGE_3_PREMIUM ItemGraphSeedItemEquipType = "badge-3-premium"
	ItemGraphSeedItemEquipType_BADGE_1_NORMAL ItemGraphSeedItemEquipType = "badge-1-normal"
	ItemGraphSeedItemEquipType_BADGE_2_NORMAL ItemGraphSeedItemEquipType = "badge-2-normal"
	ItemGraphSeedItemEquipType_BADGE_3_NORMAL ItemGraphSeedItemEquipType = "badge-3-normal"
	ItemGraphSeedItemEquipType_BADGE_APPEARANCE ItemGraphSeedItemEquipType = "badge-appearance"
	ItemGraphSeedItemEquipType_VEHICLE ItemGraphSeedItemEquipType = "vehicle"
	ItemGraphSeedItemEquipType_NORMAL_STATE_APPEARANCE ItemGraphSeedItemEquipType = "normal-state-appearance"
	ItemGraphSeedItemEquipType_IDLE_STATE_APPEARANCE ItemGraphSeedItemEquipType = "idle-state-appearance"
	ItemGraphSeedItemEquipType_CHATTING_SYMBOL ItemGraphSeedItemEquipType = "chatting-symbol"
	ItemGraphSeedItemEquipType_PORTRAIT_APPEARANCE ItemGraphSeedItemEquipType = "portrait-appearance"
	ItemGraphSeedItemEquipType_HYPERMOVE_APPEARANCE ItemGraphSeedItemEquipType = "hypermove-appearance"
	ItemGraphSeedItemEquipType_NAME_PLATE_APPEARANCE ItemGraphSeedItemEquipType = "name-plate-appearance"
	ItemGraphSeedItemEquipType_SPEECH_BUBBLE_APPEARANCE ItemGraphSeedItemEquipType = "speech-bubble-appearance"
	ItemGraphSeedItemEquipType_TALK_SOCIAL ItemGraphSeedItemEquipType = "talk-social"
	ItemGraphSeedItemEquipType_ARMLET_1 ItemGraphSeedItemEquipType = "armlet-1"
	ItemGraphSeedItemEquipType_ARMLET_2 ItemGraphSeedItemEquipType = "armlet-2"
)

func (t *ItemGraphSeedItemEquipType) UnmarshalText(text []byte) error {
	*t = ItemGraphSeedItemEquipType(string(text))
	return nil
}


// ItemGraphSeedGrowthCategory 枚举类型定义
type ItemGraphSeedGrowthCategory string

const (
	ItemGraphSeedGrowthCategory_NONE ItemGraphSeedGrowthCategory = "none"
	ItemGraphSeedGrowthCategory_DUNGEON ItemGraphSeedGrowthCategory = "dungeon"
	ItemGraphSeedGrowthCategory_RAID ItemGraphSeedGrowthCategory = "raid"
	ItemGraphSeedGrowthCategory_PVP ItemGraphSeedGrowthCategory = "pvp"
	ItemGraphSeedGrowthCategory_ATTRIBUTE ItemGraphSeedGrowthCategory = "attribute"
	ItemGraphSeedGrowthCategory_ETC1 ItemGraphSeedGrowthCategory = "etc1"
	ItemGraphSeedGrowthCategory_ETC2 ItemGraphSeedGrowthCategory = "etc2"
)

func (t *ItemGraphSeedGrowthCategory) UnmarshalText(text []byte) error {
	*t = ItemGraphSeedGrowthCategory(string(text))
	return nil
}


// ItemGraphEdge 子结构
type ItemGraphEdge struct {
	EdgeType            ItemGraphEdgeEdgeType `bns:"edge-type;required:true;max:0" json:"edge-type" xml:"edge-type,attr"`
	AttributeGroup      ItemGraphEdgeAttributeGroup `bns:"attribute-group;max:0;default:none" json:"attribute-group" xml:"attribute-group,attr"`
	SeedItemSubGroup    ItemGraphEdgeSeedItemSubGroup `bns:"seed-item-sub-group;max:0;default:sub-group-1" json:"seed-item-sub-group" xml:"seed-item-sub-group,attr"`
	FeedItem            string `bns:"feed-item;max:0" json:"feed-item" xml:"feed-item,attr"`
	FeedRecipe          string `bns:"feed-recipe;max:0" json:"feed-recipe" xml:"feed-recipe,attr"`
	StartItem           string `bns:"start-item;required:true;max:0" json:"start-item" xml:"start-item,attr"`
	StartOrientation    ItemGraphEdgeStartOrientation `bns:"start-orientation;max:0;default:vertical" json:"start-orientation" xml:"start-orientation,attr"`
	EndItem             string `bns:"end-item;required:true;max:0" json:"end-item" xml:"end-item,attr"`
	EndOrientation      ItemGraphEdgeEndOrientation `bns:"end-orientation;max:0;default:vertical" json:"end-orientation" xml:"end-orientation,attr"`
	SuccessProbability  ItemGraphEdgeSuccessProbability `bns:"success-probability;max:0;default:definite" json:"success-probability" xml:"success-probability,attr"`
	HasArrow            bool `bns:"has-arrow;max:0;default:y" json:"has-arrow" xml:"has-arrow,attr"`
}

// ItemGraphEdgeEdgeType 枚举类型定义
type ItemGraphEdgeEdgeType string

const (
	ItemGraphEdgeEdgeType_GROWTH ItemGraphEdgeEdgeType = "growth"
	ItemGraphEdgeEdgeType_AWAKEN ItemGraphEdgeEdgeType = "awaken"
	ItemGraphEdgeEdgeType_TRANSFORM ItemGraphEdgeEdgeType = "transform"
	ItemGraphEdgeEdgeType_JUMP_TRANSFORM ItemGraphEdgeEdgeType = "jump-transform"
	ItemGraphEdgeEdgeType_PURIFICATION ItemGraphEdgeEdgeType = "purification"
)

func (t *ItemGraphEdgeEdgeType) UnmarshalText(text []byte) error {
	*t = ItemGraphEdgeEdgeType(string(text))
	return nil
}


// ItemGraphEdgeAttributeGroup 枚举类型定义
type ItemGraphEdgeAttributeGroup string

const (
	ItemGraphEdgeAttributeGroup_NONE ItemGraphEdgeAttributeGroup = "none"
	ItemGraphEdgeAttributeGroup_ATTRIBUTE_GROUP_1 ItemGraphEdgeAttributeGroup = "attribute-group-1"
	ItemGraphEdgeAttributeGroup_ATTRIBUTE_GROUP_2 ItemGraphEdgeAttributeGroup = "attribute-group-2"
)

func (t *ItemGraphEdgeAttributeGroup) UnmarshalText(text []byte) error {
	*t = ItemGraphEdgeAttributeGroup(string(text))
	return nil
}


// ItemGraphEdgeSeedItemSubGroup 枚举类型定义
type ItemGraphEdgeSeedItemSubGroup string

const (
	ItemGraphEdgeSeedItemSubGroup_SUB_GROUP_1 ItemGraphEdgeSeedItemSubGroup = "sub-group-1"
	ItemGraphEdgeSeedItemSubGroup_SUB_GROUP_2 ItemGraphEdgeSeedItemSubGroup = "sub-group-2"
)

func (t *ItemGraphEdgeSeedItemSubGroup) UnmarshalText(text []byte) error {
	*t = ItemGraphEdgeSeedItemSubGroup(string(text))
	return nil
}


// ItemGraphEdgeStartOrientation 枚举类型定义
type ItemGraphEdgeStartOrientation string

const (
	ItemGraphEdgeStartOrientation_HORIZONTAL ItemGraphEdgeStartOrientation = "horizontal"
	ItemGraphEdgeStartOrientation_VERTICAL ItemGraphEdgeStartOrientation = "vertical"
)

func (t *ItemGraphEdgeStartOrientation) UnmarshalText(text []byte) error {
	*t = ItemGraphEdgeStartOrientation(string(text))
	return nil
}


// ItemGraphEdgeEndOrientation 枚举类型定义
type ItemGraphEdgeEndOrientation string

const (
	ItemGraphEdgeEndOrientation_HORIZONTAL ItemGraphEdgeEndOrientation = "horizontal"
	ItemGraphEdgeEndOrientation_VERTICAL ItemGraphEdgeEndOrientation = "vertical"
)

func (t *ItemGraphEdgeEndOrientation) UnmarshalText(text []byte) error {
	*t = ItemGraphEdgeEndOrientation(string(text))
	return nil
}


// ItemGraphEdgeSuccessProbability 枚举类型定义
type ItemGraphEdgeSuccessProbability string

const (
	ItemGraphEdgeSuccessProbability_DEFINITE ItemGraphEdgeSuccessProbability = "definite"
	ItemGraphEdgeSuccessProbability_STOCHASTIC ItemGraphEdgeSuccessProbability = "stochastic"
)

func (t *ItemGraphEdgeSuccessProbability) UnmarshalText(text []byte) error {
	*t = ItemGraphEdgeSuccessProbability(string(text))
	return nil
}

