package game

import (
	"bnszs-data/models"
)

// EquipItemGuideItemList 模型
type EquipItemGuideItemList struct {
	models.Record
	Id                int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Item              string `bns:"item;max:0" json:"item" xml:"item,attr"`
	ItemImproveLevel  int8 `bns:"item-improve-level;min:-128;max:127;default:0" json:"item-improve-level" xml:"item-improve-level,attr"`
	ItemStageNumber   int8 `bns:"item-stage-number;min:-128;max:127;default:0" json:"item-stage-number" xml:"item-stage-number,attr"`
	ItemGuide         string `bns:"item-guide;required:true;max:0" json:"item-guide" xml:"item-guide,attr"`
}

// 指定表名
func (EquipItemGuideItemList) TableName() string {
	return "EquipItemGuideItemListData.xml"
}

// 指定版本
func (EquipItemGuideItemList) TableVersion() string {
	return "1.0"
}

