package game

import (
	"bnszs-data/models"
)

// SoulBoostSeason 模型
type SoulBoostSeason struct {
	models.Record
	Id                      int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SoulBoostEvent          string `bns:"soul-boost-event;max:0" json:"soul-boost-event" xml:"soul-boost-event,attr"`
	MaxPcCount              int8 `bns:"max-pc-count;max:127;default:0" json:"max-pc-count" xml:"max-pc-count,attr"`
	StartTime               string `bns:"start-time;max:0" json:"start-time" xml:"start-time,attr"`
	EndTime                 string `bns:"end-time;max:0" json:"end-time" xml:"end-time,attr"`
	ResultExpirationTime    string `bns:"result-expiration-time;max:0" json:"result-expiration-time" xml:"result-expiration-time,attr"`
	SeasonSlotId            int8 `bns:"season-slot-id;min:1;max:127;default:1" json:"season-slot-id" xml:"season-slot-id,attr"`
	SeasonName              string `bns:"season-name;max:32" json:"season-name" xml:"season-name,attr"`
	SeasonNameEn            string `bns:"season-name-en;max:32" json:"season-name-en" xml:"season-name-en,attr"`
	SeasonNameFr            string `bns:"season-name-fr;max:32" json:"season-name-fr" xml:"season-name-fr,attr"`
	SeasonNameDe            string `bns:"season-name-de;max:32" json:"season-name-de" xml:"season-name-de,attr"`
	SeasonNamePt            string `bns:"season-name-pt;max:32" json:"season-name-pt" xml:"season-name-pt,attr"`
	SeasonNameTh            string `bns:"season-name-th;max:32" json:"season-name-th" xml:"season-name-th,attr"`
	SeasonNameVn            string `bns:"season-name-vn;max:32" json:"season-name-vn" xml:"season-name-vn,attr"`
	SeasonNameText          string `bns:"season-name-text;max:0" json:"season-name-text" xml:"season-name-text,attr"`
	SeasonBannerImageRef    string `bns:"season-banner-image-ref;max:128" json:"season-banner-image-ref" xml:"season-banner-image-ref,attr"`
	IsBattlePass            bool `bns:"is-battle-pass;max:0;default:n" json:"is-battle-pass" xml:"is-battle-pass,attr"`
	IsFreePass              bool `bns:"is-free-pass;max:0;default:n" json:"is-free-pass" xml:"is-free-pass,attr"`
	RequiredLevel           int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel    int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest  []string `bns:"required-preceding-quest;repeat:2;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	PurchaseGradeItem       []string `bns:"purchase-grade-item;repeat:10;max:0" json:"purchase-grade-item" xml:"purchase-grade-item,attr"`
	BmEnableCost            int32 `bns:"bm-enable-cost;min:-2147483647;default:0" json:"bm-enable-cost" xml:"bm-enable-cost,attr"`
	ItemPointCostUnit       int32 `bns:"item-point-cost-unit;min:-2147483647;default:0" json:"item-point-cost-unit" xml:"item-point-cost-unit,attr"`
	ItemPointPerCostUnit    int32 `bns:"item-point-per-cost-unit;min:-2147483647;default:0" json:"item-point-per-cost-unit" xml:"item-point-per-cost-unit,attr"`
	MembershipBenefit       []string `bns:"membership-benefit;repeat:10;max:0" json:"membership-benefit" xml:"membership-benefit,attr"`
	WorldGroup              []int16 `bns:"world-group;repeat:10;min:-32768;max:32767;default:0" json:"world-group" xml:"world-group,attr"`
}

// 指定表名
func (SoulBoostSeason) TableName() string {
	return "SoulBoostSeasonData.xml"
}

// 指定版本
func (SoulBoostSeason) TableVersion() string {
	return "6.1"
}

