package game

import (
	"bnszs-data/models"
)

// Ristrictedcostumeres 模型
type Ristrictedcostumeres struct {
	models.Record
	Id                 int8 `bns:"id;key:true;required:true;min:-128;max:127" json:"id" xml:"id,attr"`
	Default            bool `bns:"default;max:0;default:n" json:"default" xml:"default,attr"`
	Race               models.RaceSeq `bns:"race;max:0;default:0" json:"race" xml:"race,attr"`
	Sex                models.SexSeq `bns:"sex;max:0;default:0" json:"sex" xml:"sex,attr"`
	DefaultMesh        string `bns:"default-mesh;max:50" json:"default-mesh" xml:"default-mesh,attr"`
	DefaultMaterial    string `bns:"default-material;max:50" json:"default-material" xml:"default-material,attr"`
	RistrictedCostume  string `bns:"ristricted-costume;max:50" json:"ristricted-costume" xml:"ristricted-costume,attr"`
}

// 指定表名
func (Ristrictedcostumeres) TableName() string {
	return "RistrictedcostumeresData.xml"
}

// 指定版本
func (Ristrictedcostumeres) TableVersion() string {
	return "0.1"
}

