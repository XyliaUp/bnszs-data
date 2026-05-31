package game

import (
	"bnszs-data/models"
)

// ExtractSkillTrainByItem 模型
type ExtractSkillTrainByItem struct {
	models.Record
	Id                                int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	SkillTrainByItem                  string `bns:"skill-train-by-item;required:true;max:0" json:"skill-train-by-item" xml:"skill-train-by-item,attr"`
	SkillTrainByItemExtractCostGroup  []string `bns:"skill-train-by-item-extract-cost-group;repeat:8;max:0" json:"skill-train-by-item-extract-cost-group" xml:"skill-train-by-item-extract-cost-group,attr"`
	ExtractSkillTrainByItem           string `bns:"extract-skill-train-by-item;required:true;max:0" json:"extract-skill-train-by-item" xml:"extract-skill-train-by-item,attr"`
	DisableSealTransmittedEquipment   bool `bns:"disable-seal-transmitted-equipment;max:0;default:y" json:"disable-seal-transmitted-equipment" xml:"disable-seal-transmitted-equipment,attr"`
}

// 指定表名
func (ExtractSkillTrainByItem) TableName() string {
	return "ExtractSkillTrainByItemData.xml"
}

// 指定版本
func (ExtractSkillTrainByItem) TableVersion() string {
	return "2.0"
}

