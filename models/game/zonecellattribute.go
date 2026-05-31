package game

import (
	"bnszs-data/models"
)

// Zonecellattribute 模型
type Zonecellattribute struct {
	models.Record
	Id             int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone           string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	PosCount       int8 `bns:"pos-count;required:true;min:3;max:20" json:"pos-count" xml:"pos-count,attr"`
	PosX           []int32 `bns:"pos-x;required:true;repeat:20;min:-2147483647" json:"pos-x" xml:"pos-x,attr"`
	PosY           []int32 `bns:"pos-y;required:true;repeat:20;min:-2147483647" json:"pos-y" xml:"pos-y,attr"`
	PosZStart      int32 `bns:"pos-z-start;required:true;min:-2147483647" json:"pos-z-start" xml:"pos-z-start,attr"`
	PosZEnd        int32 `bns:"pos-z-end;required:true;min:-2147483647" json:"pos-z-end" xml:"pos-z-end,attr"`
	CellAttribute  ZonecellattributeCellAttribute `bns:"cell-attribute;required:true;max:0" json:"cell-attribute" xml:"cell-attribute,attr"`
}

// 指定表名
func (Zonecellattribute) TableName() string {
	return "ZonecellattributeData.xml"
}

// 指定版本
func (Zonecellattribute) TableVersion() string {
	return "0.3"
}


// ZonecellattributeCellAttribute 枚举类型定义
type ZonecellattributeCellAttribute string

const (
	ZonecellattributeCellAttribute_INVALID ZonecellattributeCellAttribute = "invalid"
	ZonecellattributeCellAttribute_SAFE ZonecellattributeCellAttribute = "safe"
)

func (t *ZonecellattributeCellAttribute) UnmarshalText(text []byte) error {
	*t = ZonecellattributeCellAttribute(string(text))
	return nil
}

