package game

import (
	"bnszs-data/models"
)

// Fielditemdrop 模型
type Fielditemdrop struct {
	models.Record
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Fielditem                 []string `bns:"fielditem;repeat:3;max:0" json:"fielditem" xml:"fielditem,attr"`
	Prob                      []int8 `bns:"prob;repeat:3;max:100;default:100" json:"prob" xml:"prob,attr"`
	FielditemdropNpc          FielditemdropNpc `bns:"npc" json:"npc" xml:"npc"`
	FielditemdropEnv          FielditemdropEnv `bns:"env" json:"env" xml:"env"`
	FielditemdropQuest        FielditemdropQuest `bns:"quest" json:"quest" xml:"quest"`
	FielditemdropNpcDeadbody  FielditemdropNpcDeadbody `bns:"npc-deadbody" json:"npc-deadbody" xml:"npc-deadbody"`
}

// 指定表名
func (Fielditemdrop) TableName() string {
	return "FielditemdropData.xml"
}

// 指定版本
func (Fielditemdrop) TableVersion() string {
	return "0.9"
}


// FielditemdropNpc 子结构
type FielditemdropNpc struct {
	DropCase               FielditemdropNpcDropCase `bns:"drop-case;required:true;max:0" json:"drop-case" xml:"drop-case,attr"`
	EffectAttribute        FielditemdropNpcEffectAttribute `bns:"effect-attribute;repeat:4;max:0;default:none" json:"effect-attribute" xml:"effect-attribute,attr"`
	EffectAttributeValue   int64 `bns:"effect-attribute-value;min:-9223372036854775807;max:9223372036854775807" json:"effect-attribute-value" xml:"effect-attribute-value,attr"`
	EffectAttributeValue2  int64 `bns:"effect-attribute-value-2;min:-9223372036854775807;max:9223372036854775807" json:"effect-attribute-value-2" xml:"effect-attribute-value-2,attr"`
	EffectAttributeValue3  int64 `bns:"effect-attribute-value-3;min:-9223372036854775807;max:9223372036854775807" json:"effect-attribute-value-3" xml:"effect-attribute-value-3,attr"`
	HpPercent              int8 `bns:"hp-percent;max:100;default:100" json:"hp-percent" xml:"hp-percent,attr"`
}

// FielditemdropNpcDropCase 枚举类型定义
type FielditemdropNpcDropCase string

const (
	FielditemdropNpcDropCase_NONE FielditemdropNpcDropCase = "none"
	FielditemdropNpcDropCase_EFFECT FielditemdropNpcDropCase = "effect"
	FielditemdropNpcDropCase_BLEEDING FielditemdropNpcDropCase = "bleeding"
	FielditemdropNpcDropCase_EFFECT_AND_BLEEDING FielditemdropNpcDropCase = "effect-and-bleeding"
	FielditemdropNpcDropCase_KILLED FielditemdropNpcDropCase = "killed"
)

func (t *FielditemdropNpcDropCase) UnmarshalText(text []byte) error {
	*t = FielditemdropNpcDropCase(string(text))
	return nil
}


// FielditemdropNpcEffectAttribute 枚举类型定义
type FielditemdropNpcEffectAttribute string

const (
	FielditemdropNpcEffectAttribute_NONE FielditemdropNpcEffectAttribute = "none"
	FielditemdropNpcEffectAttribute_회복 FielditemdropNpcEffectAttribute = "회복"
	FielditemdropNpcEffectAttribute_진드기 FielditemdropNpcEffectAttribute = "진드기"
	FielditemdropNpcEffectAttribute_불 FielditemdropNpcEffectAttribute = "불"
	FielditemdropNpcEffectAttribute_은사 FielditemdropNpcEffectAttribute = "은사"
	FielditemdropNpcEffectAttribute_거미줄 FielditemdropNpcEffectAttribute = "거미줄"
	FielditemdropNpcEffectAttribute_독 FielditemdropNpcEffectAttribute = "독"
	FielditemdropNpcEffectAttribute_은신 FielditemdropNpcEffectAttribute = "은신"
	FielditemdropNpcEffectAttribute_투명 FielditemdropNpcEffectAttribute = "투명"
	FielditemdropNpcEffectAttribute_광기 FielditemdropNpcEffectAttribute = "광기"
	FielditemdropNpcEffectAttribute_얼음감옥 FielditemdropNpcEffectAttribute = "얼음감옥"
	FielditemdropNpcEffectAttribute_독나방 FielditemdropNpcEffectAttribute = "독나방"
	FielditemdropNpcEffectAttribute_가젯드랍 FielditemdropNpcEffectAttribute = "가젯드랍"
	FielditemdropNpcEffectAttribute_다운 FielditemdropNpcEffectAttribute = "다운"
	FielditemdropNpcEffectAttribute_넉백대시 FielditemdropNpcEffectAttribute = "넉백대시"
	FielditemdropNpcEffectAttribute_방어불가 FielditemdropNpcEffectAttribute = "방어불가"
	FielditemdropNpcEffectAttribute_도발 FielditemdropNpcEffectAttribute = "도발"
	FielditemdropNpcEffectAttribute_도망 FielditemdropNpcEffectAttribute = "도망"
	FielditemdropNpcEffectAttribute_이동불가 FielditemdropNpcEffectAttribute = "이동불가"
	FielditemdropNpcEffectAttribute_대시불가 FielditemdropNpcEffectAttribute = "대시불가"
	FielditemdropNpcEffectAttribute_감속 FielditemdropNpcEffectAttribute = "감속"
	FielditemdropNpcEffectAttribute_기절 FielditemdropNpcEffectAttribute = "기절"
	FielditemdropNpcEffectAttribute_얼어붙음 FielditemdropNpcEffectAttribute = "얼어붙음"
	FielditemdropNpcEffectAttribute_행동불가 FielditemdropNpcEffectAttribute = "행동불가"
	FielditemdropNpcEffectAttribute_출혈 FielditemdropNpcEffectAttribute = "출혈"
	FielditemdropNpcEffectAttribute_치유 FielditemdropNpcEffectAttribute = "치유"
	FielditemdropNpcEffectAttribute_얼음 FielditemdropNpcEffectAttribute = "얼음"
	FielditemdropNpcEffectAttribute_맹독 FielditemdropNpcEffectAttribute = "맹독"
	FielditemdropNpcEffectAttribute_막기 FielditemdropNpcEffectAttribute = "막기"
	FielditemdropNpcEffectAttribute_속박 FielditemdropNpcEffectAttribute = "속박"
	FielditemdropNpcEffectAttribute_제압 FielditemdropNpcEffectAttribute = "제압"
	FielditemdropNpcEffectAttribute_위치바꾸기 FielditemdropNpcEffectAttribute = "위치바꾸기"
	FielditemdropNpcEffectAttribute_장악연계 FielditemdropNpcEffectAttribute = "장악연계"
	FielditemdropNpcEffectAttribute_무적 FielditemdropNpcEffectAttribute = "무적"
	FielditemdropNpcEffectAttribute_멍해짐 FielditemdropNpcEffectAttribute = "멍해짐"
	FielditemdropNpcEffectAttribute_앞차기 FielditemdropNpcEffectAttribute = "앞차기"
	FielditemdropNpcEffectAttribute_혼절 FielditemdropNpcEffectAttribute = "혼절"
	FielditemdropNpcEffectAttribute_광폭해짐 FielditemdropNpcEffectAttribute = "광폭해짐"
	FielditemdropNpcEffectAttribute_공중 FielditemdropNpcEffectAttribute = "공중"
	FielditemdropNpcEffectAttribute_그로기 FielditemdropNpcEffectAttribute = "그로기"
	FielditemdropNpcEffectAttribute_난무 FielditemdropNpcEffectAttribute = "난무"
	FielditemdropNpcEffectAttribute_넉백 FielditemdropNpcEffectAttribute = "넉백"
	FielditemdropNpcEffectAttribute_흡공 FielditemdropNpcEffectAttribute = "흡공"
	FielditemdropNpcEffectAttribute_퀘스트_1 FielditemdropNpcEffectAttribute = "퀘스트-1"
	FielditemdropNpcEffectAttribute_퀘스트_2 FielditemdropNpcEffectAttribute = "퀘스트-2"
	FielditemdropNpcEffectAttribute_퀘스트_3 FielditemdropNpcEffectAttribute = "퀘스트-3"
	FielditemdropNpcEffectAttribute_퀘스트_4 FielditemdropNpcEffectAttribute = "퀘스트-4"
	FielditemdropNpcEffectAttribute_퀘스트_5 FielditemdropNpcEffectAttribute = "퀘스트-5"
	FielditemdropNpcEffectAttribute_대상공중 FielditemdropNpcEffectAttribute = "대상공중"
	FielditemdropNpcEffectAttribute_보스_1 FielditemdropNpcEffectAttribute = "보스-1"
	FielditemdropNpcEffectAttribute_보스_2 FielditemdropNpcEffectAttribute = "보스-2"
	FielditemdropNpcEffectAttribute_보스_3 FielditemdropNpcEffectAttribute = "보스-3"
	FielditemdropNpcEffectAttribute_보스대쉬 FielditemdropNpcEffectAttribute = "보스대쉬"
	FielditemdropNpcEffectAttribute_그림자 FielditemdropNpcEffectAttribute = "그림자"
	FielditemdropNpcEffectAttribute_중첩불가1 FielditemdropNpcEffectAttribute = "중첩불가1"
	FielditemdropNpcEffectAttribute_중첩불가2 FielditemdropNpcEffectAttribute = "중첩불가2"
	FielditemdropNpcEffectAttribute_조건만족 FielditemdropNpcEffectAttribute = "조건만족"
	FielditemdropNpcEffectAttribute_소환사독 FielditemdropNpcEffectAttribute = "소환사독"
	FielditemdropNpcEffectAttribute_탱킹장판 FielditemdropNpcEffectAttribute = "탱킹장판"
	FielditemdropNpcEffectAttribute_검막 FielditemdropNpcEffectAttribute = "검막"
	FielditemdropNpcEffectAttribute_비트 FielditemdropNpcEffectAttribute = "비트"
	FielditemdropNpcEffectAttribute_홍옥 FielditemdropNpcEffectAttribute = "홍옥"
	FielditemdropNpcEffectAttribute_녹주석 FielditemdropNpcEffectAttribute = "녹주석"
	FielditemdropNpcEffectAttribute_보스저항_1 FielditemdropNpcEffectAttribute = "보스저항-1"
	FielditemdropNpcEffectAttribute_보스저항_2 FielditemdropNpcEffectAttribute = "보스저항-2"
	FielditemdropNpcEffectAttribute_보스저항_3 FielditemdropNpcEffectAttribute = "보스저항-3"
	FielditemdropNpcEffectAttribute_보스저항_4 FielditemdropNpcEffectAttribute = "보스저항-4"
	FielditemdropNpcEffectAttribute_보스저항_5 FielditemdropNpcEffectAttribute = "보스저항-5"
	FielditemdropNpcEffectAttribute_낙인저항_1 FielditemdropNpcEffectAttribute = "낙인저항-1"
	FielditemdropNpcEffectAttribute_낙인저항_2 FielditemdropNpcEffectAttribute = "낙인저항-2"
	FielditemdropNpcEffectAttribute_낙인저항_3 FielditemdropNpcEffectAttribute = "낙인저항-3"
	FielditemdropNpcEffectAttribute_낙인저항_4 FielditemdropNpcEffectAttribute = "낙인저항-4"
	FielditemdropNpcEffectAttribute_마성_1 FielditemdropNpcEffectAttribute = "마성-1"
	FielditemdropNpcEffectAttribute_마성_2 FielditemdropNpcEffectAttribute = "마성-2"
	FielditemdropNpcEffectAttribute_마성_3 FielditemdropNpcEffectAttribute = "마성-3"
	FielditemdropNpcEffectAttribute_마성_4 FielditemdropNpcEffectAttribute = "마성-4"
	FielditemdropNpcEffectAttribute_주술체 FielditemdropNpcEffectAttribute = "주술체"
	FielditemdropNpcEffectAttribute_소울 FielditemdropNpcEffectAttribute = "소울"
	FielditemdropNpcEffectAttribute_부적 FielditemdropNpcEffectAttribute = "부적"
	FielditemdropNpcEffectAttribute_환마 FielditemdropNpcEffectAttribute = "환마"
	FielditemdropNpcEffectAttribute_반사 FielditemdropNpcEffectAttribute = "반사"
	FielditemdropNpcEffectAttribute_NPC_1 FielditemdropNpcEffectAttribute = "NPC-1"
	FielditemdropNpcEffectAttribute_NPC_2 FielditemdropNpcEffectAttribute = "NPC-2"
	FielditemdropNpcEffectAttribute_NPC_3 FielditemdropNpcEffectAttribute = "NPC-3"
	FielditemdropNpcEffectAttribute_NPC_4 FielditemdropNpcEffectAttribute = "NPC-4"
	FielditemdropNpcEffectAttribute_NPC_5 FielditemdropNpcEffectAttribute = "NPC-5"
	FielditemdropNpcEffectAttribute_NPC_6 FielditemdropNpcEffectAttribute = "NPC-6"
	FielditemdropNpcEffectAttribute_NPC_7 FielditemdropNpcEffectAttribute = "NPC-7"
	FielditemdropNpcEffectAttribute_NPC_8 FielditemdropNpcEffectAttribute = "NPC-8"
	FielditemdropNpcEffectAttribute_NPC_9 FielditemdropNpcEffectAttribute = "NPC-9"
	FielditemdropNpcEffectAttribute_NPC_10 FielditemdropNpcEffectAttribute = "NPC-10"
	FielditemdropNpcEffectAttribute_낙인저항_5 FielditemdropNpcEffectAttribute = "낙인저항-5"
	FielditemdropNpcEffectAttribute_낙인저항_6 FielditemdropNpcEffectAttribute = "낙인저항-6"
	FielditemdropNpcEffectAttribute_낙인저항_7 FielditemdropNpcEffectAttribute = "낙인저항-7"
	FielditemdropNpcEffectAttribute_낙인저항_8 FielditemdropNpcEffectAttribute = "낙인저항-8"
	FielditemdropNpcEffectAttribute_클래스_1 FielditemdropNpcEffectAttribute = "클래스-1"
	FielditemdropNpcEffectAttribute_클래스_2 FielditemdropNpcEffectAttribute = "클래스-2"
	FielditemdropNpcEffectAttribute_클래스_3 FielditemdropNpcEffectAttribute = "클래스-3"
	FielditemdropNpcEffectAttribute_클래스_4 FielditemdropNpcEffectAttribute = "클래스-4"
	FielditemdropNpcEffectAttribute_클래스_5 FielditemdropNpcEffectAttribute = "클래스-5"
	FielditemdropNpcEffectAttribute_클래스_6 FielditemdropNpcEffectAttribute = "클래스-6"
	FielditemdropNpcEffectAttribute_클래스_7 FielditemdropNpcEffectAttribute = "클래스-7"
	FielditemdropNpcEffectAttribute_클래스_8 FielditemdropNpcEffectAttribute = "클래스-8"
	FielditemdropNpcEffectAttribute_클래스_9 FielditemdropNpcEffectAttribute = "클래스-9"
	FielditemdropNpcEffectAttribute_클래스_10 FielditemdropNpcEffectAttribute = "클래스-10"
	FielditemdropNpcEffectAttribute_클래스_11 FielditemdropNpcEffectAttribute = "클래스-11"
	FielditemdropNpcEffectAttribute_클래스_12 FielditemdropNpcEffectAttribute = "클래스-12"
	FielditemdropNpcEffectAttribute_클래스_13 FielditemdropNpcEffectAttribute = "클래스-13"
	FielditemdropNpcEffectAttribute_클래스_14 FielditemdropNpcEffectAttribute = "클래스-14"
	FielditemdropNpcEffectAttribute_클래스_15 FielditemdropNpcEffectAttribute = "클래스-15"
	FielditemdropNpcEffectAttribute_클래스_16 FielditemdropNpcEffectAttribute = "클래스-16"
	FielditemdropNpcEffectAttribute_클래스_17 FielditemdropNpcEffectAttribute = "클래스-17"
	FielditemdropNpcEffectAttribute_클래스_18 FielditemdropNpcEffectAttribute = "클래스-18"
	FielditemdropNpcEffectAttribute_클래스_19 FielditemdropNpcEffectAttribute = "클래스-19"
	FielditemdropNpcEffectAttribute_클래스_20 FielditemdropNpcEffectAttribute = "클래스-20"
	FielditemdropNpcEffectAttribute_클래스_21 FielditemdropNpcEffectAttribute = "클래스-21"
	FielditemdropNpcEffectAttribute_클래스_22 FielditemdropNpcEffectAttribute = "클래스-22"
	FielditemdropNpcEffectAttribute_클래스_23 FielditemdropNpcEffectAttribute = "클래스-23"
	FielditemdropNpcEffectAttribute_클래스_24 FielditemdropNpcEffectAttribute = "클래스-24"
	FielditemdropNpcEffectAttribute_클래스_25 FielditemdropNpcEffectAttribute = "클래스-25"
	FielditemdropNpcEffectAttribute_클래스_26 FielditemdropNpcEffectAttribute = "클래스-26"
	FielditemdropNpcEffectAttribute_클래스_27 FielditemdropNpcEffectAttribute = "클래스-27"
	FielditemdropNpcEffectAttribute_클래스_28 FielditemdropNpcEffectAttribute = "클래스-28"
	FielditemdropNpcEffectAttribute_클래스_29 FielditemdropNpcEffectAttribute = "클래스-29"
	FielditemdropNpcEffectAttribute_클래스_30 FielditemdropNpcEffectAttribute = "클래스-30"
	FielditemdropNpcEffectAttribute_클래스_31 FielditemdropNpcEffectAttribute = "클래스-31"
	FielditemdropNpcEffectAttribute_클래스_32 FielditemdropNpcEffectAttribute = "클래스-32"
	FielditemdropNpcEffectAttribute_클래스_33 FielditemdropNpcEffectAttribute = "클래스-33"
	FielditemdropNpcEffectAttribute_클래스_34 FielditemdropNpcEffectAttribute = "클래스-34"
	FielditemdropNpcEffectAttribute_클래스_35 FielditemdropNpcEffectAttribute = "클래스-35"
	FielditemdropNpcEffectAttribute_클래스_36 FielditemdropNpcEffectAttribute = "클래스-36"
	FielditemdropNpcEffectAttribute_클래스_37 FielditemdropNpcEffectAttribute = "클래스-37"
	FielditemdropNpcEffectAttribute_클래스_38 FielditemdropNpcEffectAttribute = "클래스-38"
	FielditemdropNpcEffectAttribute_클래스_39 FielditemdropNpcEffectAttribute = "클래스-39"
	FielditemdropNpcEffectAttribute_클래스_40 FielditemdropNpcEffectAttribute = "클래스-40"
	FielditemdropNpcEffectAttribute_클래스_41 FielditemdropNpcEffectAttribute = "클래스-41"
	FielditemdropNpcEffectAttribute_클래스_42 FielditemdropNpcEffectAttribute = "클래스-42"
	FielditemdropNpcEffectAttribute_클래스_43 FielditemdropNpcEffectAttribute = "클래스-43"
	FielditemdropNpcEffectAttribute_클래스_44 FielditemdropNpcEffectAttribute = "클래스-44"
	FielditemdropNpcEffectAttribute_클래스_45 FielditemdropNpcEffectAttribute = "클래스-45"
	FielditemdropNpcEffectAttribute_클래스_46 FielditemdropNpcEffectAttribute = "클래스-46"
	FielditemdropNpcEffectAttribute_클래스_47 FielditemdropNpcEffectAttribute = "클래스-47"
	FielditemdropNpcEffectAttribute_클래스_48 FielditemdropNpcEffectAttribute = "클래스-48"
	FielditemdropNpcEffectAttribute_클래스_49 FielditemdropNpcEffectAttribute = "클래스-49"
	FielditemdropNpcEffectAttribute_클래스_50 FielditemdropNpcEffectAttribute = "클래스-50"
	FielditemdropNpcEffectAttribute_클래스_51 FielditemdropNpcEffectAttribute = "클래스-51"
	FielditemdropNpcEffectAttribute_클래스_52 FielditemdropNpcEffectAttribute = "클래스-52"
	FielditemdropNpcEffectAttribute_클래스_53 FielditemdropNpcEffectAttribute = "클래스-53"
	FielditemdropNpcEffectAttribute_클래스_54 FielditemdropNpcEffectAttribute = "클래스-54"
	FielditemdropNpcEffectAttribute_클래스_55 FielditemdropNpcEffectAttribute = "클래스-55"
	FielditemdropNpcEffectAttribute_클래스_56 FielditemdropNpcEffectAttribute = "클래스-56"
	FielditemdropNpcEffectAttribute_클래스_57 FielditemdropNpcEffectAttribute = "클래스-57"
	FielditemdropNpcEffectAttribute_클래스_58 FielditemdropNpcEffectAttribute = "클래스-58"
	FielditemdropNpcEffectAttribute_클래스_59 FielditemdropNpcEffectAttribute = "클래스-59"
	FielditemdropNpcEffectAttribute_클래스_60 FielditemdropNpcEffectAttribute = "클래스-60"
	FielditemdropNpcEffectAttribute_아이템조건_1 FielditemdropNpcEffectAttribute = "아이템조건-1"
	FielditemdropNpcEffectAttribute_어택글라이드 FielditemdropNpcEffectAttribute = "어택글라이드"
	FielditemdropNpcEffectAttribute_문양_1 FielditemdropNpcEffectAttribute = "문양-1"
	FielditemdropNpcEffectAttribute_문양_2 FielditemdropNpcEffectAttribute = "문양-2"
	FielditemdropNpcEffectAttribute_문양_3 FielditemdropNpcEffectAttribute = "문양-3"
	FielditemdropNpcEffectAttribute_문양_4 FielditemdropNpcEffectAttribute = "문양-4"
	FielditemdropNpcEffectAttribute_문양_5 FielditemdropNpcEffectAttribute = "문양-5"
	FielditemdropNpcEffectAttribute_문양_6 FielditemdropNpcEffectAttribute = "문양-6"
	FielditemdropNpcEffectAttribute_문양_7 FielditemdropNpcEffectAttribute = "문양-7"
	FielditemdropNpcEffectAttribute_문양_8 FielditemdropNpcEffectAttribute = "문양-8"
	FielditemdropNpcEffectAttribute_문양_9 FielditemdropNpcEffectAttribute = "문양-9"
	FielditemdropNpcEffectAttribute_문양_10 FielditemdropNpcEffectAttribute = "문양-10"
	FielditemdropNpcEffectAttribute_문양_11 FielditemdropNpcEffectAttribute = "문양-11"
	FielditemdropNpcEffectAttribute_문양_12 FielditemdropNpcEffectAttribute = "문양-12"
	FielditemdropNpcEffectAttribute_문양_13 FielditemdropNpcEffectAttribute = "문양-13"
	FielditemdropNpcEffectAttribute_문양_14 FielditemdropNpcEffectAttribute = "문양-14"
	FielditemdropNpcEffectAttribute_문양_15 FielditemdropNpcEffectAttribute = "문양-15"
	FielditemdropNpcEffectAttribute_문양_16 FielditemdropNpcEffectAttribute = "문양-16"
	FielditemdropNpcEffectAttribute_문양_17 FielditemdropNpcEffectAttribute = "문양-17"
	FielditemdropNpcEffectAttribute_문양_18 FielditemdropNpcEffectAttribute = "문양-18"
	FielditemdropNpcEffectAttribute_문양_19 FielditemdropNpcEffectAttribute = "문양-19"
	FielditemdropNpcEffectAttribute_문양_20 FielditemdropNpcEffectAttribute = "문양-20"
	FielditemdropNpcEffectAttribute_기믹_1 FielditemdropNpcEffectAttribute = "기믹-1"
	FielditemdropNpcEffectAttribute_기믹_2 FielditemdropNpcEffectAttribute = "기믹-2"
	FielditemdropNpcEffectAttribute_기믹_3 FielditemdropNpcEffectAttribute = "기믹-3"
	FielditemdropNpcEffectAttribute_기믹_4 FielditemdropNpcEffectAttribute = "기믹-4"
	FielditemdropNpcEffectAttribute_기믹_5 FielditemdropNpcEffectAttribute = "기믹-5"
	FielditemdropNpcEffectAttribute_던전보스_1 FielditemdropNpcEffectAttribute = "던전보스-1"
	FielditemdropNpcEffectAttribute_기믹_6 FielditemdropNpcEffectAttribute = "기믹-6"
	FielditemdropNpcEffectAttribute_기믹_7 FielditemdropNpcEffectAttribute = "기믹-7"
	FielditemdropNpcEffectAttribute_기믹_8 FielditemdropNpcEffectAttribute = "기믹-8"
	FielditemdropNpcEffectAttribute_기믹_9 FielditemdropNpcEffectAttribute = "기믹-9"
	FielditemdropNpcEffectAttribute_기믹_10 FielditemdropNpcEffectAttribute = "기믹-10"
	FielditemdropNpcEffectAttribute_중첩불가3 FielditemdropNpcEffectAttribute = "중첩불가3"
)

func (t *FielditemdropNpcEffectAttribute) UnmarshalText(text []byte) error {
	*t = FielditemdropNpcEffectAttribute(string(text))
	return nil
}


// FielditemdropEnv 子结构
type FielditemdropEnv struct {
	DropCase   FielditemdropEnvDropCase `bns:"drop-case;required:true;max:0" json:"drop-case" xml:"drop-case,attr"`
	DropPlace  FielditemdropEnvDropPlace `bns:"drop-place;required:true;max:0" json:"drop-place" xml:"drop-place,attr"`
	Area       string `bns:"area;max:0" json:"area" xml:"area,attr"`
}

// FielditemdropEnvDropCase 枚举类型定义
type FielditemdropEnvDropCase string

const (
	FielditemdropEnvDropCase_NONE FielditemdropEnvDropCase = "none"
	FielditemdropEnvDropCase_MANIPULATED FielditemdropEnvDropCase = "manipulated"
	FielditemdropEnvDropCase_KILLED FielditemdropEnvDropCase = "killed"
)

func (t *FielditemdropEnvDropCase) UnmarshalText(text []byte) error {
	*t = FielditemdropEnvDropCase(string(text))
	return nil
}


// FielditemdropEnvDropPlace 枚举类型定义
type FielditemdropEnvDropPlace string

const (
	FielditemdropEnvDropPlace_NONE FielditemdropEnvDropPlace = "none"
	FielditemdropEnvDropPlace_AREA FielditemdropEnvDropPlace = "area"
	FielditemdropEnvDropPlace_HAND FielditemdropEnvDropPlace = "hand"
)

func (t *FielditemdropEnvDropPlace) UnmarshalText(text []byte) error {
	*t = FielditemdropEnvDropPlace(string(text))
	return nil
}


// FielditemdropQuest 子结构
type FielditemdropQuest struct {
	DropPlace  FielditemdropQuestDropPlace `bns:"drop-place;required:true;max:0" json:"drop-place" xml:"drop-place,attr"`
	Area       string `bns:"area;max:0" json:"area" xml:"area,attr"`
}

// FielditemdropQuestDropPlace 枚举类型定义
type FielditemdropQuestDropPlace string

const (
	FielditemdropQuestDropPlace_NONE FielditemdropQuestDropPlace = "none"
	FielditemdropQuestDropPlace_FRONT_NPC FielditemdropQuestDropPlace = "front-npc"
	FielditemdropQuestDropPlace_AREA FielditemdropQuestDropPlace = "area"
	FielditemdropQuestDropPlace_HAND FielditemdropQuestDropPlace = "hand"
)

func (t *FielditemdropQuestDropPlace) UnmarshalText(text []byte) error {
	*t = FielditemdropQuestDropPlace(string(text))
	return nil
}


// FielditemdropNpcDeadbody 子结构
type FielditemdropNpcDeadbody struct {
	QuestId           int16 `bns:"quest-id;max:32767;default:0" json:"quest-id" xml:"quest-id,attr"`
	QuestMissionStep  int8 `bns:"quest-mission-step;max:127;default:0" json:"quest-mission-step" xml:"quest-mission-step,attr"`
}
