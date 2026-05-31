package game

import (
	"bnszs-data/models"
)

// Envresponse 模型
type Envresponse struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	TriggerKismet       string `bns:"trigger-kismet;max:256" json:"trigger-kismet" xml:"trigger-kismet,attr"`
	TriggerBgm          string `bns:"trigger-bgm;max:256" json:"trigger-bgm" xml:"trigger-bgm,attr"`
	TriggerBgmDuration  string `bns:"trigger-bgm-duration;min:-2147483647;default:3000" json:"trigger-bgm-duration" xml:"trigger-bgm-duration,attr"`
}

// 指定表名
func (Envresponse) TableName() string {
	return "EnvresponseData.xml"
}

// 指定版本
func (Envresponse) TableVersion() string {
	return "0.2"
}

