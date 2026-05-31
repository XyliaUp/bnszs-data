package game

import (
	"bnszs-data/models"
)

// ItemCombinationMileage 模型
type ItemCombinationMileage struct {
	models.Record
	Id               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	ItemType         ItemCombinationMileageItemType `bns:"item-type;required:true;max:0" json:"item-type" xml:"item-type,attr"`
	ItemGrade        int8 `bns:"item-grade;min:1;max:9;default:1" json:"item-grade" xml:"item-grade,attr"`
	GradeName        string `bns:"grade-name;max:0" json:"grade-name" xml:"grade-name,attr"`
	MileageMax       int32 `bns:"mileage-max;max:100000000;default:0" json:"mileage-max" xml:"mileage-max,attr"`
	RewardItem       string `bns:"reward-item;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount  int32 `bns:"reward-item-count;max:100000000;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
}

// 指定表名
func (ItemCombinationMileage) TableName() string {
	return "ItemCombinationMileageData.xml"
}

// 指定版本
func (ItemCombinationMileage) TableVersion() string {
	return "1.0"
}


// ItemCombinationMileageItemType 枚举类型定义
type ItemCombinationMileageItemType string

const (
	ItemCombinationMileageItemType_STAR_STONE ItemCombinationMileageItemType = "star-stone"
	ItemCombinationMileageItemType_CARD ItemCombinationMileageItemType = "card"
	ItemCombinationMileageItemType_GLYPH ItemCombinationMileageItemType = "glyph"
)

func (t *ItemCombinationMileageItemType) UnmarshalText(text []byte) error {
	*t = ItemCombinationMileageItemType(string(text))
	return nil
}

