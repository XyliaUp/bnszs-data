package game

import (
	"bnszs-data/models"
)

// Skillskin 模型
type Skillskin struct {
	models.Record
	Id                 int16 `bns:"id;key:true;required:true;min:1;max:3000" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SkillSkinType      SkillskinSkillSkinType `bns:"skill-skin-type;required:true;max:0" json:"skill-skin-type" xml:"skill-skin-type,attr"`
	Name               string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Icon               models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	Iteminfo           []string `bns:"iteminfo;repeat:20;max:0" json:"iteminfo" xml:"iteminfo,attr"`
	Grade              int8 `bns:"grade;min:1;max:8;default:1" json:"grade" xml:"grade,attr"`
	SkillSkinPlayBink  []string `bns:"skill-skin-play-bink;repeat:20;max:256" json:"skill-skin-play-bink" xml:"skill-skin-play-bink,attr"`
	BackgroundImage    string `bns:"background-image;max:256" json:"background-image" xml:"background-image,attr"`
}

// 指定表名
func (Skillskin) TableName() string {
	return "SkillskinData.xml"
}

// 指定版本
func (Skillskin) TableVersion() string {
	return "1.1"
}


// SkillskinSkillSkinType 枚举类型定义
type SkillskinSkillSkinType string

const (
	SkillskinSkillSkinType_NONE SkillskinSkillSkinType = "none"
	SkillskinSkillSkinType_USE_GROCERY SkillskinSkillSkinType = "use-grocery"
	SkillskinSkillSkinType_EQUIP_ITEM SkillskinSkillSkinType = "equip-item"
	SkillskinSkillSkinType_EQUIP_SET_ITEM SkillskinSkillSkinType = "equip-set-item"
)

func (t *SkillskinSkillSkinType) UnmarshalText(text []byte) error {
	*t = SkillskinSkillSkinType(string(text))
	return nil
}

