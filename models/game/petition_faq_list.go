package game

import (
	"bnszs-data/models"
)

// PetitionFaqList 模型
type PetitionFaqList struct {
	models.Record
	Id        int64 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	Title     string `bns:"title;required:true;max:256" json:"title" xml:"title,attr"`
	Contents  string `bns:"contents;max:0" json:"contents" xml:"contents,attr"`
	NewFaq    bool `bns:"new-faq;max:0;default:n" json:"new-faq" xml:"new-faq,attr"`
	HotFaq    bool `bns:"hot-faq;max:0;default:n" json:"hot-faq" xml:"hot-faq,attr"`
}

// 指定表名
func (PetitionFaqList) TableName() string {
	return "PetitionFaqListData.xml"
}

// 指定版本
func (PetitionFaqList) TableVersion() string {
	return "0.4"
}

