package game

import (
	"bnszs-data/models"
)

// Customizingpreview 模型
type Customizingpreview struct {
	models.Record
	PreviewType                   CustomizingpreviewPreviewType `bns:"preview-type;key:true;required:true;max:0" json:"preview-type" xml:"preview-type,attr"`
	PreviewValue                  int8 `bns:"preview-value;key:true;required:true;min:1;max:40" json:"preview-value" xml:"preview-value,attr"`
	Race                          models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex                           models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	CustomizingpreviewPose        CustomizingpreviewPose `bns:"pose" json:"pose" xml:"pose"`
	CustomizingpreviewFaceLook    CustomizingpreviewFaceLook `bns:"face-look" json:"face-look" xml:"face-look"`
	CustomizingpreviewCostume     CustomizingpreviewCostume `bns:"costume" json:"costume" xml:"costume"`
	CustomizingpreviewLight       CustomizingpreviewLight `bns:"light" json:"light" xml:"light"`
	CustomizingpreviewSilhouette  CustomizingpreviewSilhouette `bns:"silhouette" json:"silhouette" xml:"silhouette"`
}

// 指定表名
func (Customizingpreview) TableName() string {
	return "CustomizingpreviewData.xml"
}

// 指定版本
func (Customizingpreview) TableVersion() string {
	return "0.5"
}


// CustomizingpreviewPreviewType 枚举类型定义
type CustomizingpreviewPreviewType string

const (
	CustomizingpreviewPreviewType_NONE CustomizingpreviewPreviewType = "none"
	CustomizingpreviewPreviewType_POSE CustomizingpreviewPreviewType = "pose"
	CustomizingpreviewPreviewType_FACE_LOOK CustomizingpreviewPreviewType = "face-look"
	CustomizingpreviewPreviewType_COSTUME CustomizingpreviewPreviewType = "costume"
	CustomizingpreviewPreviewType_LIGHT CustomizingpreviewPreviewType = "light"
	CustomizingpreviewPreviewType_SILHOUETTE CustomizingpreviewPreviewType = "silhouette"
)

func (t *CustomizingpreviewPreviewType) UnmarshalText(text []byte) error {
	*t = CustomizingpreviewPreviewType(string(text))
	return nil
}


// CustomizingpreviewPose 子结构
type CustomizingpreviewPose struct {
	PoseShowname      string `bns:"pose-showname;max:50" json:"pose-showname" xml:"pose-showname,attr"`
	PoseShowDuration  string `bns:"pose-show-duration;required:true;min:-2147483647" json:"pose-show-duration" xml:"pose-show-duration,attr"`
	IconTexture       string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex         int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
}

// CustomizingpreviewFaceLook 子结构
type CustomizingpreviewFaceLook struct {
	FaceLookShowname      string `bns:"face-look-showname;max:50" json:"face-look-showname" xml:"face-look-showname,attr"`
	FaceLookShowDuration  string `bns:"face-look-show-duration;required:true;min:-2147483647" json:"face-look-show-duration" xml:"face-look-show-duration,attr"`
	IconTexture           string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex             int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
}

// CustomizingpreviewCostume 子结构
type CustomizingpreviewCostume struct {
	CostumeItem  string `bns:"costume-item;max:0" json:"costume-item" xml:"costume-item,attr"`
}

// CustomizingpreviewLight 子结构
type CustomizingpreviewLight struct {
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	LightIndex   int16 `bns:"light-index;required:true;min:-32768;max:32767" json:"light-index" xml:"light-index,attr"`
}

// CustomizingpreviewSilhouette 子结构
type CustomizingpreviewSilhouette struct {
	SilhouetteDesignerPresetIndex  int32 `bns:"silhouette-designer-preset-index;required:true;min:-2147483647" json:"silhouette-designer-preset-index" xml:"silhouette-designer-preset-index,attr"`
	SilhouetteRace                 models.RaceSeq `bns:"silhouette-race;required:true;max:0" json:"silhouette-race" xml:"silhouette-race,attr"`
	SilhouetteSex                  models.SexSeq `bns:"silhouette-sex;required:true;max:0" json:"silhouette-sex" xml:"silhouette-sex,attr"`
	IconTexture                    string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex                      int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Desc                           string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
}
