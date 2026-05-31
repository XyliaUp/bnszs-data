package game

import (
	"bnszs-data/models"
)

// CharacterMembership 模型
type CharacterMembership struct {
	models.Record
	Id                 CharacterMembershipId `bns:"id;key:true;required:true;max:0" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MembershipBenefit  []string `bns:"membership-benefit;repeat:8;max:0" json:"membership-benefit" xml:"membership-benefit,attr"`
	Name2              string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Description        string `bns:"description;max:0" json:"description" xml:"description,attr"`
	Icon               models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
}

// 指定表名
func (CharacterMembership) TableName() string {
	return "CharacterMembershipData.xml"
}

// 指定版本
func (CharacterMembership) TableVersion() string {
	return "2.3"
}


// CharacterMembershipId 枚举类型定义
type CharacterMembershipId string

const (
	CharacterMembershipId_NONE CharacterMembershipId = "none"
	CharacterMembershipId_MARKET_MEMBERSHIP CharacterMembershipId = "market-membership"
)

func (t *CharacterMembershipId) UnmarshalText(text []byte) error {
	*t = CharacterMembershipId(string(text))
	return nil
}

