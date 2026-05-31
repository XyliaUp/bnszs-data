package game

import (
	"bnszs-data/models"
)

// Guildcustomizeres 模型
type Guildcustomizeres struct {
	models.Record
	Id                            int8 `bns:"id;key:true;required:true;min:-128;max:127" json:"id" xml:"id,attr"`
	TableResourcetype             GuildcustomizeresTableResourcetype `bns:"table-resourcetype;key:true;required:true;max:0" json:"table-resourcetype" xml:"table-resourcetype,attr"`
	Alias                         string `bns:"alias;required:true;max:128" json:"alias" xml:"alias,attr"`
	DataVersion                   int16 `bns:"data-version;min:-32768;max:32767;default:1" json:"data-version" xml:"data-version,attr"`
	UseItem                       bool `bns:"use-item;max:0;default:y" json:"use-item" xml:"use-item,attr"`
	BmItem                        bool `bns:"bm-item;max:0;default:n" json:"bm-item" xml:"bm-item,attr"`
	GuildcustomizeresMeshres      GuildcustomizeresMeshres `bns:"meshres" json:"meshres" xml:"meshres"`
	GuildcustomizeresMaterialres  GuildcustomizeresMaterialres `bns:"materialres" json:"materialres" xml:"materialres"`
	GuildcustomizeresColorres     GuildcustomizeresColorres `bns:"colorres" json:"colorres" xml:"colorres"`
	GuildcustomizeresTextureres   GuildcustomizeresTextureres `bns:"textureres" json:"textureres" xml:"textureres"`
}

// 指定表名
func (Guildcustomizeres) TableName() string {
	return "GuildcustomizeresData.xml"
}

// 指定版本
func (Guildcustomizeres) TableVersion() string {
	return "0.3"
}


// GuildcustomizeresTableResourcetype 枚举类型定义
type GuildcustomizeresTableResourcetype string

const (
	GuildcustomizeresTableResourcetype_CLOTH_ATTACH_MESH GuildcustomizeresTableResourcetype = "cloth-attach-mesh"
	GuildcustomizeresTableResourcetype_FACE_ACC_MESH GuildcustomizeresTableResourcetype = "face-acc-mesh"
	GuildcustomizeresTableResourcetype_HAIR_ACC_MESH GuildcustomizeresTableResourcetype = "hair-acc-mesh"
	GuildcustomizeresTableResourcetype_FLAG_ACC_MESH GuildcustomizeresTableResourcetype = "flag-acc-mesh"
	GuildcustomizeresTableResourcetype_CLOTH_TOP_MAT GuildcustomizeresTableResourcetype = "cloth-top-mat"
	GuildcustomizeresTableResourcetype_CLOTH_LOWER_MAT GuildcustomizeresTableResourcetype = "cloth-lower-mat"
	GuildcustomizeresTableResourcetype_CLOTH_ATTACH_TOP_MASK GuildcustomizeresTableResourcetype = "cloth-attach-top-mask"
	GuildcustomizeresTableResourcetype_CLOTH_ATTACH_LOWER_MASK GuildcustomizeresTableResourcetype = "cloth-attach-lower-mask"
	GuildcustomizeresTableResourcetype_CLOTH_TOP_MASK GuildcustomizeresTableResourcetype = "cloth-top-mask"
	GuildcustomizeresTableResourcetype_CLOTH_LOWER_MASK GuildcustomizeresTableResourcetype = "cloth-lower-mask"
	GuildcustomizeresTableResourcetype_HAIR_ACC_MASK GuildcustomizeresTableResourcetype = "hair-acc-mask"
	GuildcustomizeresTableResourcetype_FACE_ACC_MASK GuildcustomizeresTableResourcetype = "face-acc-mask"
	GuildcustomizeresTableResourcetype_FLAG_ACC_MASK GuildcustomizeresTableResourcetype = "flag-acc-mask"
	GuildcustomizeresTableResourcetype_GUILD_COLOR GuildcustomizeresTableResourcetype = "guild-color"
)

func (t *GuildcustomizeresTableResourcetype) UnmarshalText(text []byte) error {
	*t = GuildcustomizeresTableResourcetype(string(text))
	return nil
}


// GuildcustomizeresMeshres 子结构
type GuildcustomizeresMeshres struct {
	JinmMesh     string `bns:"jinm-mesh;max:256" json:"jinm-mesh" xml:"jinm-mesh,attr"`
	JinfMesh     string `bns:"jinf-mesh;max:256" json:"jinf-mesh" xml:"jinf-mesh,attr"`
	GonmMesh     string `bns:"gonm-mesh;max:256" json:"gonm-mesh" xml:"gonm-mesh,attr"`
	GonfMesh     string `bns:"gonf-mesh;max:256" json:"gonf-mesh" xml:"gonf-mesh,attr"`
	LynmMesh     string `bns:"lynm-mesh;max:256" json:"lynm-mesh" xml:"lynm-mesh,attr"`
	LynfMesh     string `bns:"lynf-mesh;max:256" json:"lynf-mesh" xml:"lynf-mesh,attr"`
	KunfMesh     string `bns:"kunf-mesh;max:256" json:"kunf-mesh" xml:"kunf-mesh,attr"`
	JinmCol      string `bns:"jinm-col;max:256" json:"jinm-col" xml:"jinm-col,attr"`
	JinfCol      string `bns:"jinf-col;max:256" json:"jinf-col" xml:"jinf-col,attr"`
	GonmCol      string `bns:"gonm-col;max:256" json:"gonm-col" xml:"gonm-col,attr"`
	GonfCol      string `bns:"gonf-col;max:256" json:"gonf-col" xml:"gonf-col,attr"`
	LynmCol      string `bns:"lynm-col;max:256" json:"lynm-col" xml:"lynm-col,attr"`
	LynfCol      string `bns:"lynf-col;max:256" json:"lynf-col" xml:"lynf-col,attr"`
	KunfCol      string `bns:"kunf-col;max:256" json:"kunf-col" xml:"kunf-col,attr"`
	ReplaceMesh  bool `bns:"replace-mesh;max:0;default:n" json:"replace-mesh" xml:"replace-mesh,attr"`
}

// GuildcustomizeresMaterialres 子结构
type GuildcustomizeresMaterialres struct {
	JinmCol  string `bns:"jinm-col;max:256" json:"jinm-col" xml:"jinm-col,attr"`
	JinfCol  string `bns:"jinf-col;max:256" json:"jinf-col" xml:"jinf-col,attr"`
	GonmCol  string `bns:"gonm-col;max:256" json:"gonm-col" xml:"gonm-col,attr"`
	GonfCol  string `bns:"gonf-col;max:256" json:"gonf-col" xml:"gonf-col,attr"`
	LynmCol  string `bns:"lynm-col;max:256" json:"lynm-col" xml:"lynm-col,attr"`
	LynfCol  string `bns:"lynf-col;max:256" json:"lynf-col" xml:"lynf-col,attr"`
	KunfCol  string `bns:"kunf-col;max:256" json:"kunf-col" xml:"kunf-col,attr"`
}

// GuildcustomizeresColorres 子结构
type GuildcustomizeresColorres struct {
	Color  []models.FColor `bns:"color;repeat:10;max:0;default:0,0,0" json:"color" xml:"color,attr"`
}

// GuildcustomizeresTextureres 子结构
type GuildcustomizeresTextureres struct {
	TexturePath  string `bns:"texture-path;max:256" json:"texture-path" xml:"texture-path,attr"`
}
