package game

import (
	"bnszs-data/models"
)

// UserReportingSystem 模型
type UserReportingSystem struct {
	models.Record
	TitleCategory      UserReportingSystemTitleCategory `bns:"title-category;key:true;required:true;max:0" json:"title-category" xml:"title-category,attr"`
	ReportSceneCode    int8 `bns:"report-scene-code;key:true;required:true;min:1;max:127" json:"report-scene-code" xml:"report-scene-code,attr"`
	ReportReasonCode   int16 `bns:"report-reason-code;key:true;required:true;min:1;max:32767" json:"report-reason-code" xml:"report-reason-code,attr"`
	TitleCategoryName  string `bns:"title-category-name;max:0" json:"title-category-name" xml:"title-category-name,attr"`
	ReportSceneName    string `bns:"report-scene-name;max:0" json:"report-scene-name" xml:"report-scene-name,attr"`
	ReportReasonName   string `bns:"report-reason-name;max:0" json:"report-reason-name" xml:"report-reason-name,attr"`
	Sort               int8 `bns:"sort;required:true;min:1;max:127" json:"sort" xml:"sort,attr"`
}

// 指定表名
func (UserReportingSystem) TableName() string {
	return "UserReportingSystemData.xml"
}

// 指定版本
func (UserReportingSystem) TableVersion() string {
	return "1.1"
}


// UserReportingSystemTitleCategory 枚举类型定义
type UserReportingSystemTitleCategory string

const (
	UserReportingSystemTitleCategory_USER UserReportingSystemTitleCategory = "user"
	UserReportingSystemTitleCategory_GUILD UserReportingSystemTitleCategory = "guild"
)

func (t *UserReportingSystemTitleCategory) UnmarshalText(text []byte) error {
	*t = UserReportingSystemTitleCategory(string(text))
	return nil
}

