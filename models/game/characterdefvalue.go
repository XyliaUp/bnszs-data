package game

import (
	"bnszs-data/models"
)

// Characterdefvalue 模型
type Characterdefvalue struct {
	models.Record
	TableType                     CharacterdefvalueTableType `bns:"table-type;key:true;required:true;max:0" json:"table-type" xml:"table-type,attr"`
	Race                          models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex                           models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	IndexName                     string `bns:"index-name;max:128" json:"index-name" xml:"index-name,attr"`
	DataVersion                   int16 `bns:"data-version;min:-32768;max:32767;default:1" json:"data-version" xml:"data-version,attr"`
	CharacterdefvalueScalarvalue  CharacterdefvalueScalarvalue `bns:"scalarvalue" json:"scalarvalue" xml:"scalarvalue"`
	CharacterdefvalueFacecustom   CharacterdefvalueFacecustom `bns:"facecustom" json:"facecustom" xml:"facecustom"`
	CharacterdefvalueBodycustom   CharacterdefvalueBodycustom `bns:"bodycustom" json:"bodycustom" xml:"bodycustom"`
	CharacterdefvalueGuildscalar  CharacterdefvalueGuildscalar `bns:"guildscalar" json:"guildscalar" xml:"guildscalar"`
}

// 指定表名
func (Characterdefvalue) TableName() string {
	return "CharacterdefvalueData.xml"
}

// 指定版本
func (Characterdefvalue) TableVersion() string {
	return "0.7"
}


// CharacterdefvalueTableType 枚举类型定义
type CharacterdefvalueTableType string

const (
	CharacterdefvalueTableType_SCALARVALUE CharacterdefvalueTableType = "scalarvalue"
	CharacterdefvalueTableType_FACECUSTOM CharacterdefvalueTableType = "facecustom"
	CharacterdefvalueTableType_BODYCUSTOM CharacterdefvalueTableType = "bodycustom"
	CharacterdefvalueTableType_GUILDSCALAR CharacterdefvalueTableType = "guildscalar"
)

func (t *CharacterdefvalueTableType) UnmarshalText(text []byte) error {
	*t = CharacterdefvalueTableType(string(text))
	return nil
}


// CharacterdefvalueScalarvalue 子结构
type CharacterdefvalueScalarvalue struct {
	FaceScalarMin    []float32 `bns:"face-scalar-min;repeat:13;max:0;default:0" json:"face-scalar-min" xml:"face-scalar-min,attr"`
	FaceScalarMax    []float32 `bns:"face-scalar-max;repeat:13;max:0;default:1" json:"face-scalar-max" xml:"face-scalar-max,attr"`
	FaceScalarCount  []int8 `bns:"face-scalar-count;repeat:13;min:-128;max:127;default:21" json:"face-scalar-count" xml:"face-scalar-count,attr"`
}

// CharacterdefvalueFacecustom 子结构
type CharacterdefvalueFacecustom struct {
	FaceCustomMin    []float32 `bns:"face-custom-min;repeat:32;max:0;default:0" json:"face-custom-min" xml:"face-custom-min,attr"`
	FaceCustomMax    []float32 `bns:"face-custom-max;repeat:32;max:0;default:0" json:"face-custom-max" xml:"face-custom-max,attr"`
	FaceCustomCount  []int8 `bns:"face-custom-count;repeat:32;min:-128;max:127;default:0" json:"face-custom-count" xml:"face-custom-count,attr"`
}

// CharacterdefvalueBodycustom 子结构
type CharacterdefvalueBodycustom struct {
	BodyCustomMin    []float32 `bns:"body-custom-min;repeat:30;max:0;default:0" json:"body-custom-min" xml:"body-custom-min,attr"`
	BodyCustomMax    []float32 `bns:"body-custom-max;repeat:30;max:0;default:0" json:"body-custom-max" xml:"body-custom-max,attr"`
	BodyCustomCount  []int8 `bns:"body-custom-count;repeat:30;min:-128;max:127;default:0" json:"body-custom-count" xml:"body-custom-count,attr"`
}

// CharacterdefvalueGuildscalar 子结构
type CharacterdefvalueGuildscalar struct {
	GuildScalarMin    float32 `bns:"guild-scalar-min;max:0;default:0.1" json:"guild-scalar-min" xml:"guild-scalar-min,attr"`
	GuildScalarMax    float32 `bns:"guild-scalar-max;max:0;default:0" json:"guild-scalar-max" xml:"guild-scalar-max,attr"`
	GuildScalarCount  int8 `bns:"guild-scalar-count;min:-128;max:127;default:0" json:"guild-scalar-count" xml:"guild-scalar-count,attr"`
}
