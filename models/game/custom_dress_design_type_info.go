package game

import (
	"bnszs-data/models"
)

// CustomDressDesignTypeInfo 模型
type CustomDressDesignTypeInfo struct {
	models.Record
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ItemType           CustomDressDesignTypeInfoItemType `bns:"item-type;key:true;required:true;max:0" json:"item-type" xml:"item-type,attr"`
	CustomizeId        int8 `bns:"customize-id;key:true;required:true;min:1;max:127" json:"customize-id" xml:"customize-id,attr"`
	DesignType         CustomDressDesignTypeInfoDesignType `bns:"design-type;max:0;default:color" json:"design-type" xml:"design-type,attr"`
	CustomizeCategory  CustomDressDesignTypeInfoCustomizeCategory `bns:"customize-category;max:0;default:center" json:"customize-category" xml:"customize-category,attr"`
	PriceRef           string `bns:"price-ref;max:0" json:"price-ref" xml:"price-ref,attr"`
	MinValue           int8 `bns:"min-value;min:-128;max:127;default:0" json:"min-value" xml:"min-value,attr"`
	MaxValue           int8 `bns:"max-value;min:-128;max:127;default:0" json:"max-value" xml:"max-value,attr"`
	Name               string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Desc               string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
}

// 指定表名
func (CustomDressDesignTypeInfo) TableName() string {
	return "CustomDressDesignTypeInfoData.xml"
}

// 指定版本
func (CustomDressDesignTypeInfo) TableVersion() string {
	return "0.2"
}


// CustomDressDesignTypeInfoItemType 枚举类型定义
type CustomDressDesignTypeInfoItemType string

const (
	CustomDressDesignTypeInfoItemType_NONE CustomDressDesignTypeInfoItemType = "none"
	CustomDressDesignTypeInfoItemType_COSTUME CustomDressDesignTypeInfoItemType = "costume"
	CustomDressDesignTypeInfoItemType_COSTUME_ATTACH CustomDressDesignTypeInfoItemType = "costume-attach"
	CustomDressDesignTypeInfoItemType_HEAD_ATTACH CustomDressDesignTypeInfoItemType = "head-attach"
	CustomDressDesignTypeInfoItemType_FACE_ATTACH CustomDressDesignTypeInfoItemType = "face-attach"
)

func (t *CustomDressDesignTypeInfoItemType) UnmarshalText(text []byte) error {
	*t = CustomDressDesignTypeInfoItemType(string(text))
	return nil
}


// CustomDressDesignTypeInfoDesignType 枚举类型定义
type CustomDressDesignTypeInfoDesignType string

const (
	CustomDressDesignTypeInfoDesignType_NONE CustomDressDesignTypeInfoDesignType = "none"
	CustomDressDesignTypeInfoDesignType_COLOR CustomDressDesignTypeInfoDesignType = "color"
	CustomDressDesignTypeInfoDesignType_PATTERN CustomDressDesignTypeInfoDesignType = "pattern"
	CustomDressDesignTypeInfoDesignType_SATURATION CustomDressDesignTypeInfoDesignType = "saturation"
)

func (t *CustomDressDesignTypeInfoDesignType) UnmarshalText(text []byte) error {
	*t = CustomDressDesignTypeInfoDesignType(string(text))
	return nil
}


// CustomDressDesignTypeInfoCustomizeCategory 枚举类型定义
type CustomDressDesignTypeInfoCustomizeCategory string

const (
	CustomDressDesignTypeInfoCustomizeCategory_NONE CustomDressDesignTypeInfoCustomizeCategory = "none"
	CustomDressDesignTypeInfoCustomizeCategory_CENTER CustomDressDesignTypeInfoCustomizeCategory = "center"
	CustomDressDesignTypeInfoCustomizeCategory_SUB CustomDressDesignTypeInfoCustomizeCategory = "sub"
	CustomDressDesignTypeInfoCustomizeCategory_LEG CustomDressDesignTypeInfoCustomizeCategory = "leg"
	CustomDressDesignTypeInfoCustomizeCategory_DRESSLINE CustomDressDesignTypeInfoCustomizeCategory = "dressline"
	CustomDressDesignTypeInfoCustomizeCategory_HAIR CustomDressDesignTypeInfoCustomizeCategory = "hair"
)

func (t *CustomDressDesignTypeInfoCustomizeCategory) UnmarshalText(text []byte) error {
	*t = CustomDressDesignTypeInfoCustomizeCategory(string(text))
	return nil
}

