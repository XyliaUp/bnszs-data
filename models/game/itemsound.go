package game

import (
	"bnszs-data/models"
)

// Itemsound 模型
type Itemsound struct {
	models.Record
	Id                  int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	ItemId              int32 `bns:"item-id;max:2000000;default:0" json:"item-id" xml:"item-id,attr"`
	Name                string `bns:"name;max:50" json:"name" xml:"name,attr"`
	ItemType            ItemsoundItemType `bns:"item-type;max:0" json:"item-type" xml:"item-type,attr"`
	ItemDropSound       string `bns:"item-drop-sound;max:50" json:"item-drop-sound" xml:"item-drop-sound,attr"`
	ItemMoveSound       string `bns:"item-move-sound;max:50" json:"item-move-sound" xml:"item-move-sound,attr"`
	ItemEquipSound      string `bns:"item-equip-sound;max:50" json:"item-equip-sound" xml:"item-equip-sound,attr"`
	ItemUseSound        string `bns:"item-use-sound;max:50" json:"item-use-sound" xml:"item-use-sound,attr"`
	ItemGetSound        string `bns:"item-get-sound;max:50" json:"item-get-sound" xml:"item-get-sound,attr"`
	FielditemDropSound  string `bns:"fielditem-drop-sound;max:50" json:"fielditem-drop-sound" xml:"fielditem-drop-sound,attr"`
}

// 指定表名
func (Itemsound) TableName() string {
	return "ItemsoundData.xml"
}

// 指定版本
func (Itemsound) TableVersion() string {
	return "0.2"
}


// ItemsoundItemType 枚举类型定义
type ItemsoundItemType string

const (
	ItemsoundItemType_WEAPON ItemsoundItemType = "weapon"
	ItemsoundItemType_GEM ItemsoundItemType = "gem"
	ItemsoundItemType_COSTUME ItemsoundItemType = "costume"
	ItemsoundItemType_GROCERY ItemsoundItemType = "grocery"
	ItemsoundItemType_FIELDITEM ItemsoundItemType = "fielditem"
)

func (t *ItemsoundItemType) UnmarshalText(text []byte) error {
	*t = ItemsoundItemType(string(text))
	return nil
}

