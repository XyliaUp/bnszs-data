package game

import (
	"bnszs-data/models"
)

// SkillBuildUpGroupList 模型
type SkillBuildUpGroupList struct {
	models.Record
	Id                            int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SkillBuildUpGroup             []string `bns:"skill-build-up-group;repeat:10;max:0" json:"skill-build-up-group" xml:"skill-build-up-group,attr"`
	SkillBuildUpGroupWeight       []int16 `bns:"skill-build-up-group-weight;repeat:10;max:32768;default:0" json:"skill-build-up-group-weight" xml:"skill-build-up-group-weight,attr"`
	SkillBuildUpGroupTotalWeight  int32 `bns:"skill-build-up-group-total-weight;min:-2147483647;default:0" json:"skill-build-up-group-total-weight" xml:"skill-build-up-group-total-weight,attr"`
	SkillBuildUpGroupTotalCount   int8 `bns:"skill-build-up-group-total-count;min:-128;max:127;default:0" json:"skill-build-up-group-total-count" xml:"skill-build-up-group-total-count,attr"`
	DrawEnable                    bool `bns:"draw-enable;max:0;default:n" json:"draw-enable" xml:"draw-enable,attr"`
}

// 指定表名
func (SkillBuildUpGroupList) TableName() string {
	return "SkillBuildUpGroupListData.xml"
}

// 指定版本
func (SkillBuildUpGroupList) TableVersion() string {
	return "4.0"
}

