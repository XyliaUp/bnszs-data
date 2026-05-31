package game

import (
	"bnszs-data/models"
)

// Emoticon 模型
type Emoticon struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Index             int32 `bns:"index;required:true;min:-2147483647" json:"index" xml:"index,attr"`
	EmoticonEmoticon  EmoticonEmoticon `bns:"emoticon" json:"emoticon" xml:"emoticon"`
	EmoticonProfile   EmoticonProfile `bns:"profile" json:"profile" xml:"profile"`
}

// 指定表名
func (Emoticon) TableName() string {
	return "EmoticonData.xml"
}

// 指定版本
func (Emoticon) TableVersion() string {
	return "0.5"
}


// EmoticonEmoticon 子结构
type EmoticonEmoticon struct {
	Tip            string `bns:"tip;max:0" json:"tip" xml:"tip,attr"`
	Name2          string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	CandidateName  string `bns:"candidate-name;max:0" json:"candidate-name" xml:"candidate-name,attr"`
	SingleName     string `bns:"single-name;max:0" json:"single-name" xml:"single-name,attr"`
}

// EmoticonProfile 子结构
type EmoticonProfile struct {
	ProfileImageSetPath  string `bns:"profile-image-set-path;max:70" json:"profile-image-set-path" xml:"profile-image-set-path,attr"`
}
