package game

import (
	"bnszs-data/models"
)

// Customizingdetailslider 模型
type Customizingdetailslider struct {
	models.Record
	Race        models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex         models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	ParamIndex  int8 `bns:"param-index;key:true;required:true;max:95" json:"param-index" xml:"param-index,attr"`
	MinValue    int8 `bns:"min-value;min:-100;max:100;default:-100" json:"min-value" xml:"min-value,attr"`
	MaxValue    int8 `bns:"max-value;min:-100;max:100;default:100" json:"max-value" xml:"max-value,attr"`
	Step        int8 `bns:"step;required:true;min:1;max:127" json:"step" xml:"step,attr"`
	DescType    CustomizingdetailsliderDescType `bns:"desc-type;max:0;default:percent" json:"desc-type" xml:"desc-type,attr"`
}

// 指定表名
func (Customizingdetailslider) TableName() string {
	return "CustomizingdetailsliderData.xml"
}

// 指定版本
func (Customizingdetailslider) TableVersion() string {
	return "1.0"
}


// CustomizingdetailsliderDescType 枚举类型定义
type CustomizingdetailsliderDescType string

const (
	CustomizingdetailsliderDescType_PERCENT CustomizingdetailsliderDescType = "percent"
	CustomizingdetailsliderDescType_VALUE CustomizingdetailsliderDescType = "value"
)

func (t *CustomizingdetailsliderDescType) UnmarshalText(text []byte) error {
	*t = CustomizingdetailsliderDescType(string(text))
	return nil
}

