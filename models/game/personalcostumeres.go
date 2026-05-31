package game

import (
	"bnszs-data/models"
)

// Personalcostumeres 模型
type Personalcostumeres struct {
	models.Record
	Id                            int8 `bns:"id;key:true;required:true;min:-128;max:127" json:"id" xml:"id,attr"`
	TableResourcetype             PersonalcostumeresTableResourcetype `bns:"table-resourcetype;key:true;required:true;max:0" json:"table-resourcetype" xml:"table-resourcetype,attr"`
	Alias                         string `bns:"alias;required:true;max:128" json:"alias" xml:"alias,attr"`
	DataVersion                   int16 `bns:"data-version;min:-32768;max:32767;default:1" json:"data-version" xml:"data-version,attr"`
	PersonalcostumeresColorres    PersonalcostumeresColorres `bns:"colorres" json:"colorres" xml:"colorres"`
	PersonalcostumeresTextureres  PersonalcostumeresTextureres `bns:"textureres" json:"textureres" xml:"textureres"`
}

// 指定表名
func (Personalcostumeres) TableName() string {
	return "PersonalcostumeresData.xml"
}

// 指定版本
func (Personalcostumeres) TableVersion() string {
	return "0.2"
}


// PersonalcostumeresTableResourcetype 枚举类型定义
type PersonalcostumeresTableResourcetype string

const (
	PersonalcostumeresTableResourcetype_COLOR PersonalcostumeresTableResourcetype = "color"
	PersonalcostumeresTableResourcetype_TEXTURE_MASK PersonalcostumeresTableResourcetype = "texture-mask"
)

func (t *PersonalcostumeresTableResourcetype) UnmarshalText(text []byte) error {
	*t = PersonalcostumeresTableResourcetype(string(text))
	return nil
}


// PersonalcostumeresColorres 子结构
type PersonalcostumeresColorres struct {
	Color  []models.FColor `bns:"color;repeat:10;max:0;default:0,0,0" json:"color" xml:"color,attr"`
}

// PersonalcostumeresTextureres 子结构
type PersonalcostumeresTextureres struct {
	TexturePath  string `bns:"texture-path;max:256" json:"texture-path" xml:"texture-path,attr"`
}
