package game

import (
	"bnszs-data/models"
)

// CustomDressDesignCost 模型
type CustomDressDesignCost struct {
	models.Record
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ItemType           CustomDressDesignCostItemType `bns:"item-type;key:true;required:true;max:0" json:"item-type" xml:"item-type,attr"`
	CustomizeId        int8 `bns:"customize-id;key:true;required:true;min:1;max:127" json:"customize-id" xml:"customize-id,attr"`
	ResourceIndex      int8 `bns:"resource-index;key:true;required:true;max:127" json:"resource-index" xml:"resource-index,attr"`
	IconTexture        string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex          int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Name               string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Desc               string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	Order              int32 `bns:"order;required:true;min:-2147483647" json:"order" xml:"order,attr"`
	Usable             bool `bns:"usable;max:0;default:y" json:"usable" xml:"usable,attr"`
	ResetDesign        bool `bns:"reset-design;max:0;default:n" json:"reset-design" xml:"reset-design,attr"`
	RequiredItem       []string `bns:"required-item;repeat:3;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount  []int16 `bns:"required-item-count;repeat:3;max:1000;default:0" json:"required-item-count" xml:"required-item-count,attr"`
	RequiredMoneyCost  int32 `bns:"required-money-cost;max:2000000000;default:0" json:"required-money-cost" xml:"required-money-cost,attr"`
}

// 指定表名
func (CustomDressDesignCost) TableName() string {
	return "CustomDressDesignCostData.xml"
}

// 指定版本
func (CustomDressDesignCost) TableVersion() string {
	return "0.3"
}


// CustomDressDesignCostItemType 枚举类型定义
type CustomDressDesignCostItemType string

const (
	CustomDressDesignCostItemType_NONE CustomDressDesignCostItemType = "none"
	CustomDressDesignCostItemType_COSTUME CustomDressDesignCostItemType = "costume"
	CustomDressDesignCostItemType_COSTUME_ATTACH CustomDressDesignCostItemType = "costume-attach"
	CustomDressDesignCostItemType_HEAD_ATTACH CustomDressDesignCostItemType = "head-attach"
	CustomDressDesignCostItemType_FACE_ATTACH CustomDressDesignCostItemType = "face-attach"
)

func (t *CustomDressDesignCostItemType) UnmarshalText(text []byte) error {
	*t = CustomDressDesignCostItemType(string(text))
	return nil
}

