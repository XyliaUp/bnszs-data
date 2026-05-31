package game

import (
	"bnszs-data/models"
)

// Charactermeshnvoice 模型
type Charactermeshnvoice struct {
	models.Record
	Id               int16 `bns:"id;key:true;required:true;min:-32768;max:32767" json:"id" xml:"id,attr"`
	TypeMesh         CharactermeshnvoiceTypeMesh `bns:"type-mesh;key:true;required:true;max:0" json:"type-mesh" xml:"type-mesh,attr"`
	Race             models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex              models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	Alias            string `bns:"alias;required:true;max:128" json:"alias" xml:"alias,attr"`
	DataVersion      int16 `bns:"data-version;min:-32768;max:32767;default:1" json:"data-version" xml:"data-version,attr"`
	Name             string `bns:"name;max:128" json:"name" xml:"name,attr"`
	Description      string `bns:"description;max:128" json:"description" xml:"description,attr"`
	ResourceName     string `bns:"resource-name;max:256" json:"resource-name" xml:"resource-name,attr"`
	SubMaterialName  []string `bns:"sub-material-name;repeat:50;max:256" json:"sub-material-name" xml:"sub-material-name,attr"`
}

// 指定表名
func (Charactermeshnvoice) TableName() string {
	return "CharactermeshnvoiceData.xml"
}

// 指定版本
func (Charactermeshnvoice) TableVersion() string {
	return "0.21"
}


// CharactermeshnvoiceTypeMesh 枚举类型定义
type CharactermeshnvoiceTypeMesh string

const (
	CharactermeshnvoiceTypeMesh_HAIR_MESH CharactermeshnvoiceTypeMesh = "hair-mesh"
	CharactermeshnvoiceTypeMesh_TAIL_MESH CharactermeshnvoiceTypeMesh = "tail-mesh"
	CharactermeshnvoiceTypeMesh_BODY_MESH CharactermeshnvoiceTypeMesh = "body-mesh"
	CharactermeshnvoiceTypeMesh_ACCESSORY_MESH CharactermeshnvoiceTypeMesh = "accessory-mesh"
	CharactermeshnvoiceTypeMesh_VOICE_SET CharactermeshnvoiceTypeMesh = "voice-set"
)

func (t *CharactermeshnvoiceTypeMesh) UnmarshalText(text []byte) error {
	*t = CharactermeshnvoiceTypeMesh(string(text))
	return nil
}

