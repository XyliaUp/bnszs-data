package game

import (
	"bnszs-data/models"
)

// Customizingdetailicon 模型
type Customizingdetailicon struct {
	models.Record
	Race         models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex          models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	ParamIndex   int8 `bns:"param-index;key:true;required:true;max:95" json:"param-index" xml:"param-index,attr"`
	Order        int16 `bns:"order;key:true;required:true;min:1;max:144" json:"order" xml:"order,attr"`
	ParamValue   int8 `bns:"param-value;required:true;min:-128;max:127" json:"param-value" xml:"param-value,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Desc         string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
}

// 指定表名
func (Customizingdetailicon) TableName() string {
	return "CustomizingdetailiconData.xml"
}

// 指定版本
func (Customizingdetailicon) TableVersion() string {
	return "2.0"
}

