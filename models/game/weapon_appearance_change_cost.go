package game

import (
	"bnszs-data/models"
)

// WeaponAppearanceChangeCost 模型
type WeaponAppearanceChangeCost struct {
	models.Record
	ItemGrade             int8 `bns:"item-grade;key:true;required:true;min:-128;max:127" json:"item-grade" xml:"item-grade,attr"`
	GrowthEfficientLevel  int8 `bns:"growth-efficient-level;key:true;required:true;min:-128;max:127" json:"growth-efficient-level" xml:"growth-efficient-level,attr"`
	WeaponCostType        WeaponAppearanceChangeCostWeaponCostType `bns:"weapon-cost-type;key:true;required:true;max:0" json:"weapon-cost-type" xml:"weapon-cost-type,attr"`
	CostApplyItem         []string `bns:"cost-apply-item;repeat:2;max:0" json:"cost-apply-item" xml:"cost-apply-item,attr"`
	CostApplyItemAmount   []int16 `bns:"cost-apply-item-amount;repeat:2;min:-32768;max:32767;default:0" json:"cost-apply-item-amount" xml:"cost-apply-item-amount,attr"`
	CostApplyMoney        int32 `bns:"cost-apply-money;min:-2147483647;default:0" json:"cost-apply-money" xml:"cost-apply-money,attr"`
	CostRemoveSeparable   bool `bns:"cost-remove-separable;max:0;default:no" json:"cost-remove-separable" xml:"cost-remove-separable,attr"`
	CostRemoveItem        []string `bns:"cost-remove-item;repeat:2;max:0" json:"cost-remove-item" xml:"cost-remove-item,attr"`
	CostRemoveItemAmount  []int16 `bns:"cost-remove-item-amount;repeat:2;min:-32768;max:32767;default:0" json:"cost-remove-item-amount" xml:"cost-remove-item-amount,attr"`
	CostRemoveMoney       int32 `bns:"cost-remove-money;min:-2147483647;default:0" json:"cost-remove-money" xml:"cost-remove-money,attr"`
}

// 指定表名
func (WeaponAppearanceChangeCost) TableName() string {
	return "WeaponAppearanceChangeCostData.xml"
}

// 指定版本
func (WeaponAppearanceChangeCost) TableVersion() string {
	return "0.3"
}


// WeaponAppearanceChangeCostWeaponCostType 枚举类型定义
type WeaponAppearanceChangeCostWeaponCostType string

const (
	WeaponAppearanceChangeCostWeaponCostType_WEAPON WeaponAppearanceChangeCostWeaponCostType = "weapon"
	WeaponAppearanceChangeCostWeaponCostType_PET_1 WeaponAppearanceChangeCostWeaponCostType = "pet-1"
	WeaponAppearanceChangeCostWeaponCostType_PET_2 WeaponAppearanceChangeCostWeaponCostType = "pet-2"
)

func (t *WeaponAppearanceChangeCostWeaponCostType) UnmarshalText(text []byte) error {
	*t = WeaponAppearanceChangeCostWeaponCostType(string(text))
	return nil
}

