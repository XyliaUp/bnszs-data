package game

import (
	"bnszs-data/models"
)

// Contentrestriction 模型
type Contentrestriction struct {
	models.Record
	Code                          ContentrestrictionCode `bns:"code;key:true;required:true;max:0" json:"code" xml:"code,attr"`
	RequireLevel                  int16 `bns:"require-level;max:100;default:0" json:"require-level" xml:"require-level,attr"`
	RequireGrade                  int32 `bns:"require-grade;min:-2147483647;default:0" json:"require-grade" xml:"require-grade,attr"`
	RequireLevelPostSend          int16 `bns:"require-level-post-send;max:100;default:0" json:"require-level-post-send" xml:"require-level-post-send,attr"`
	RequireGradePostSend          int32 `bns:"require-grade-post-send;min:-2147483647;default:0" json:"require-grade-post-send" xml:"require-grade-post-send,attr"`
	MarketTrade                   bool `bns:"market-trade;max:0;default:n" json:"market-trade" xml:"market-trade,attr"`
	PostSend                      bool `bns:"post-send;max:0;default:n" json:"post-send" xml:"post-send,attr"`
	AccountPostSend               bool `bns:"account-post-send;max:0;default:n" json:"account-post-send" xml:"account-post-send,attr"`
	PostReceive                   bool `bns:"post-receive;max:0;default:n" json:"post-receive" xml:"post-receive,attr"`
	PersonalTrade                 bool `bns:"personal-trade;max:0;default:n" json:"personal-trade" xml:"personal-trade,attr"`
	AccountInventoryGoodsReceive  bool `bns:"account-inventory-goods-receive;max:0;default:n" json:"account-inventory-goods-receive" xml:"account-inventory-goods-receive,attr"`
}

// 指定表名
func (Contentrestriction) TableName() string {
	return "ContentrestrictionData.xml"
}

// 指定版本
func (Contentrestriction) TableVersion() string {
	return "4.0"
}


// ContentrestrictionCode 枚举类型定义
type ContentrestrictionCode string

const (
	ContentrestrictionCode_INVALID ContentrestrictionCode = "invalid"
	ContentrestrictionCode_NCKOREA ContentrestrictionCode = "nckorea"
	ContentrestrictionCode_TENCENT ContentrestrictionCode = "tencent"
	ContentrestrictionCode_INNOVA ContentrestrictionCode = "innova"
	ContentrestrictionCode_NCJAPAN ContentrestrictionCode = "ncjapan"
	ContentrestrictionCode_SEA ContentrestrictionCode = "sea"
	ContentrestrictionCode_NCTAIWAN ContentrestrictionCode = "nctaiwan"
	ContentrestrictionCode_NCWEST ContentrestrictionCode = "ncwest"
	ContentrestrictionCode_GARENA ContentrestrictionCode = "garena"
	ContentrestrictionCode_RNCS ContentrestrictionCode = "rncs"
	ContentrestrictionCode_RTX ContentrestrictionCode = "rtx"
	ContentrestrictionCode_ZNCS ContentrestrictionCode = "zncs"
	ContentrestrictionCode_ZTX ContentrestrictionCode = "ztx"
)

func (t *ContentrestrictionCode) UnmarshalText(text []byte) error {
	*t = ContentrestrictionCode(string(text))
	return nil
}

