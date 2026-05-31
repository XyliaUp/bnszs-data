package game

import (
	"bnszs-data/models"
)

// Zonearea 模型
type Zonearea struct {
	models.Record
	Zone         int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id           int16 `bns:"id;key:true;required:true;min:-32768;max:800" json:"id" xml:"id,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Box          models.Box `bns:"box;required:true;min:-32768;max:32767" json:"box" xml:"box,attr"`
	Description  string `bns:"description;max:50" json:"description" xml:"description,attr"`
	Areacolor    models.IColor `bns:"areacolor;max:255;default:1,122,189" json:"areacolor" xml:"areacolor,attr"`
	Pos          models.Vector32 `bns:"pos;min:-2147483647" json:"pos" xml:"pos,attr"`
	ScaleX       float32 `bns:"scale-x;max:0" json:"scale-x" xml:"scale-x,attr"`
	ScaleY       float32 `bns:"scale-y;max:0" json:"scale-y" xml:"scale-y,attr"`
	ScaleZ       float32 `bns:"scale-z;max:0" json:"scale-z" xml:"scale-z,attr"`
}

// 指定表名
func (Zonearea) TableName() string {
	return "ZoneareaData.xml"
}

// 指定版本
func (Zonearea) TableVersion() string {
	return "0.55"
}

