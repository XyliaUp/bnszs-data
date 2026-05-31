package game

import (
	"bnszs-data/models"
)

// RelicSymbol 模型
type RelicSymbol struct {
	models.Record
	Id        int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Imageset  []string `bns:"imageset;repeat:9;max:256" json:"imageset" xml:"imageset,attr"`
	Indexes1  []bool `bns:"indexes-1;repeat:4;max:0;default:n" json:"indexes-1" xml:"indexes-1,attr"`
	Indexes2  []bool `bns:"indexes-2;repeat:4;max:0;default:n" json:"indexes-2" xml:"indexes-2,attr"`
	Indexes3  []bool `bns:"indexes-3;repeat:4;max:0;default:n" json:"indexes-3" xml:"indexes-3,attr"`
	Indexes4  []bool `bns:"indexes-4;repeat:4;max:0;default:n" json:"indexes-4" xml:"indexes-4,attr"`
}

// 指定表名
func (RelicSymbol) TableName() string {
	return "RelicSymbolData.xml"
}

// 指定版本
func (RelicSymbol) TableVersion() string {
	return "0.5"
}

