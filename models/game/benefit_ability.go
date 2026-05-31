package game

import (
	"bnszs-data/models"
)

// BenefitAbility 模型
type BenefitAbility struct {
	models.Record
}

// 指定表名
func (BenefitAbility) TableName() string {
	return "BenefitAbilityData.xml"
}

// 指定版本
func (BenefitAbility) TableVersion() string {
	return "7.0"
}

