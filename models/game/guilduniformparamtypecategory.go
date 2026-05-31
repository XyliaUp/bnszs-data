package game

import (
	"bnszs-data/models"
)

// Guilduniformparamtypecategory 模型
type Guilduniformparamtypecategory struct {
	models.Record
	ParamTypeCategory  GuilduniformparamtypecategoryParamTypeCategory `bns:"param-type-category;key:true;required:true;max:0" json:"param-type-category" xml:"param-type-category,attr"`
	ParamType          []int32 `bns:"param-type;required:true;repeat:28;min:1;max:28" json:"param-type" xml:"param-type,attr"`
	MasterParamType    int32 `bns:"master-param-type;required:true;min:-2147483647" json:"master-param-type" xml:"master-param-type,attr"`
	CategoryName       string `bns:"category-name;max:0" json:"category-name" xml:"category-name,attr"`
	PaymentType        GuilduniformparamtypecategoryPaymentType `bns:"payment-type;max:0;default:selective" json:"payment-type" xml:"payment-type,attr"`
}

// 指定表名
func (Guilduniformparamtypecategory) TableName() string {
	return "GuilduniformparamtypecategoryData.xml"
}

// 指定版本
func (Guilduniformparamtypecategory) TableVersion() string {
	return "0.4"
}


// GuilduniformparamtypecategoryParamTypeCategory 枚举类型定义
type GuilduniformparamtypecategoryParamTypeCategory string

const (
	GuilduniformparamtypecategoryParamTypeCategory_NONE GuilduniformparamtypecategoryParamTypeCategory = "none"
	GuilduniformparamtypecategoryParamTypeCategory_STYLE GuilduniformparamtypecategoryParamTypeCategory = "style"
	GuilduniformparamtypecategoryParamTypeCategory_TOP GuilduniformparamtypecategoryParamTypeCategory = "top"
	GuilduniformparamtypecategoryParamTypeCategory_BOTTOMS GuilduniformparamtypecategoryParamTypeCategory = "bottoms"
	GuilduniformparamtypecategoryParamTypeCategory_POINT_COLOR GuilduniformparamtypecategoryParamTypeCategory = "point-color"
	GuilduniformparamtypecategoryParamTypeCategory_FACE GuilduniformparamtypecategoryParamTypeCategory = "face"
	GuilduniformparamtypecategoryParamTypeCategory_HEAD GuilduniformparamtypecategoryParamTypeCategory = "head"
)

func (t *GuilduniformparamtypecategoryParamTypeCategory) UnmarshalText(text []byte) error {
	*t = GuilduniformparamtypecategoryParamTypeCategory(string(text))
	return nil
}


// GuilduniformparamtypecategoryPaymentType 枚举类型定义
type GuilduniformparamtypecategoryPaymentType string

const (
	GuilduniformparamtypecategoryPaymentType_NONE GuilduniformparamtypecategoryPaymentType = "none"
	GuilduniformparamtypecategoryPaymentType_SELECTIVE GuilduniformparamtypecategoryPaymentType = "selective"
	GuilduniformparamtypecategoryPaymentType_ALL GuilduniformparamtypecategoryPaymentType = "all"
)

func (t *GuilduniformparamtypecategoryPaymentType) UnmarshalText(text []byte) error {
	*t = GuilduniformparamtypecategoryPaymentType(string(text))
	return nil
}

