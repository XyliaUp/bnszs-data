package game

import (
	"bnszs-data/models"
)

// TeenBodyMaterial 模型
type TeenBodyMaterial struct {
	models.Record
	BodyMaterialName      string `bns:"body-material-name;required:true;max:70" json:"body-material-name" xml:"body-material-name,attr"`
	TeenBodyMaterialName  string `bns:"teen-body-material-name;required:true;max:70" json:"teen-body-material-name" xml:"teen-body-material-name,attr"`
	BodyMeshName          string `bns:"body-mesh-name;required:true;max:70" json:"body-mesh-name" xml:"body-mesh-name,attr"`
}

// 指定表名
func (TeenBodyMaterial) TableName() string {
	return "TeenBodyMaterialData.xml"
}

// 指定版本
func (TeenBodyMaterial) TableVersion() string {
	return "0.3"
}

