package game

import (
	"bnszs-data/models"
)

// OverrideContentsRuleConfig 模型
type OverrideContentsRuleConfig struct {
	models.Record
	Publisher   OverrideContentsRuleConfigPublisher `bns:"publisher;required:true;max:0" json:"publisher" xml:"publisher,attr"`
	ConfigName  string `bns:"config-name;required:true;max:70" json:"config-name" xml:"config-name,attr"`
	Value       string `bns:"value;required:true;max:255" json:"value" xml:"value,attr"`
}

// 指定表名
func (OverrideContentsRuleConfig) TableName() string {
	return "OverrideContentsRuleConfigData.xml"
}

// 指定版本
func (OverrideContentsRuleConfig) TableVersion() string {
	return "3.0"
}


// OverrideContentsRuleConfigPublisher 枚举类型定义
type OverrideContentsRuleConfigPublisher string

const (
	OverrideContentsRuleConfigPublisher_NONE OverrideContentsRuleConfigPublisher = "none"
	OverrideContentsRuleConfigPublisher_NCK OverrideContentsRuleConfigPublisher = "nck"
	OverrideContentsRuleConfigPublisher_NCA OverrideContentsRuleConfigPublisher = "nca"
	OverrideContentsRuleConfigPublisher_NCJ OverrideContentsRuleConfigPublisher = "ncj"
	OverrideContentsRuleConfigPublisher_NCT OverrideContentsRuleConfigPublisher = "nct"
	OverrideContentsRuleConfigPublisher_INV OverrideContentsRuleConfigPublisher = "inv"
	OverrideContentsRuleConfigPublisher_TX OverrideContentsRuleConfigPublisher = "tx"
	OverrideContentsRuleConfigPublisher_NCK_NEO_GOLD OverrideContentsRuleConfigPublisher = "nck-neo-gold"
)

func (t *OverrideContentsRuleConfigPublisher) UnmarshalText(text []byte) error {
	*t = OverrideContentsRuleConfigPublisher(string(text))
	return nil
}

