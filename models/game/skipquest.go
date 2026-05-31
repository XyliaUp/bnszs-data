package game

import (
	"bnszs-data/models"
)

// Skipquest 模型
type Skipquest struct {
	models.Record
	Id               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Level            int16 `bns:"level;required:true;min:1;max:100" json:"level" xml:"level,attr"`
	MasteryLevel     int16 `bns:"mastery-level;max:100;default:0" json:"mastery-level" xml:"mastery-level,attr"`
	Quest            string `bns:"quest;required:true;max:0" json:"quest" xml:"quest,attr"`
	SkipquestEpic    SkipquestEpic `bns:"epic" json:"epic" xml:"epic"`
	SkipquestNormal  SkipquestNormal `bns:"normal" json:"normal" xml:"normal"`
	SkipquestJob     SkipquestJob `bns:"job" json:"job" xml:"job"`
}

// 指定表名
func (Skipquest) TableName() string {
	return "SkipquestData.xml"
}

// 指定版本
func (Skipquest) TableVersion() string {
	return "1.0"
}


// SkipquestEpic 子结构
type SkipquestEpic struct {
}

// SkipquestNormal 子结构
type SkipquestNormal struct {
}

// SkipquestJob 子结构
type SkipquestJob struct {
}
