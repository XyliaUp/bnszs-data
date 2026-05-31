package models

// JobSeq 职业公共枚举类型

type JobSeq string

const (
	JobSeq_소환수_DEFENDER   JobSeq = "소환수-defender"
	JobSeq_귀검사            JobSeq = "귀검사"
	JobSeq_투사             JobSeq = "투사"
	JobSeq_창술사            JobSeq = "창술사"
	JobSeq_권사             JobSeq = "권사"
	JobSeq_궁사             JobSeq = "궁사"
	JobSeq_소환수_CONTROLLER JobSeq = "소환수-controller"
	JobSeq_뇌전술사           JobSeq = "뇌전술사"
	JobSeq_암살자            JobSeq = "암살자"
	JobSeq_악사             JobSeq = "악사"
	JobSeq_소환사            JobSeq = "소환사"
	JobSeq_쌍검사            JobSeq = "쌍검사"
	JobSeq_PC_MAX         JobSeq = "pc-max"
	JobSeq_소환수_루키         JobSeq = "소환수-루키"
	JobSeq_기공사            JobSeq = "기공사"
	JobSeq_검사             JobSeq = "검사"
	JobSeq_역사             JobSeq = "역사"
	JobSeq_기권사            JobSeq = "기권사"
	JobSeq_JOB_NONE       JobSeq = "job-none"
	JobSeq_격사             JobSeq = "격사"
	JobSeq_주술사            JobSeq = "주술사"
	JobSeq_소환수_STRIKER    JobSeq = "소환수-striker"
)

func (t *JobSeq) UnmarshalText(text []byte) error {
	*t = JobSeq(string(text))
	return nil
}

// RaceSeq 种族公共枚举类型
type RaceSeq string

const (
	RaceSeq_더나쁜몹      RaceSeq = "더나쁜몹"
	RaceSeq_더무서운몹     RaceSeq = "더무서운몹"
	RaceSeq_더더무서운몹    RaceSeq = "더더무서운몹"
	RaceSeq_강림체       RaceSeq = "강림체"
	RaceSeq_RACE_NONE RaceSeq = "race-none"
	RaceSeq_린         RaceSeq = "린"
	RaceSeq_진         RaceSeq = "진"
	RaceSeq_고양이       RaceSeq = "고양이"
	RaceSeq_악귀        RaceSeq = "악귀"
	RaceSeq_건         RaceSeq = "건"
	RaceSeq_나쁜몹       RaceSeq = "나쁜몹"
	RaceSeq_무서운몹      RaceSeq = "무서운몹"
	RaceSeq_곤         RaceSeq = "곤"
)

func (t *RaceSeq) UnmarshalText(text []byte) error {
	*t = RaceSeq(string(text))
	return nil
}

// SexSeq 性别公共枚举类型
type SexSeq string

func (t *SexSeq) UnmarshalText(text []byte) error {
	*t = SexSeq(string(text))
	return nil
}

const (
	SexSeq_SEX_NONE SexSeq = "sex-none"
	SexSeq_남        SexSeq = "남"
	SexSeq_여        SexSeq = "여"
	SexSeq_중        SexSeq = "중"
)

// StanceSeq 姿态公共枚举类型
type StanceSeq string

const (
	StanceSeq_어검세           StanceSeq = "어검세"
	StanceSeq_STANCE_NONE   StanceSeq = "stance-none"
	StanceSeq_정령궁           StanceSeq = "정령궁"
	StanceSeq_청뢰            StanceSeq = "청뢰"
	StanceSeq_연계            StanceSeq = "연계"
	StanceSeq_NPC주시자세1      StanceSeq = "npc주시자세1"
	StanceSeq_어검            StanceSeq = "어검"
	StanceSeq_NPC자세2        StanceSeq = "npc자세2"
	StanceSeq_강림            StanceSeq = "강림"
	StanceSeq_NPC주시자세2      StanceSeq = "npc주시자세2"
	StanceSeq_검술            StanceSeq = "검술"
	StanceSeq_체술            StanceSeq = "체술"
	StanceSeq_발도            StanceSeq = "발도"
	StanceSeq_소환수_FLYING    StanceSeq = "소환수-flying"
	StanceSeq_염제            StanceSeq = "염제"
	StanceSeq_연주            StanceSeq = "연주"
	StanceSeq_경기공           StanceSeq = "경기공"
	StanceSeq_정수            StanceSeq = "정수"
	StanceSeq_교란            StanceSeq = "교란"
	StanceSeq_NPC기본자세       StanceSeq = "npc기본자세"
	StanceSeq_암살            StanceSeq = "암살"
	StanceSeq_간이연주          StanceSeq = "간이연주"
	StanceSeq_쌍월            StanceSeq = "쌍월"
	StanceSeq_단타            StanceSeq = "단타"
	StanceSeq_보호            StanceSeq = "보호"
	StanceSeq_유권            StanceSeq = "유권"
	StanceSeq_소환수_FOLLOW    StanceSeq = "소환수-follow"
	StanceSeq_한손역수          StanceSeq = "한손역수"
	StanceSeq_NPC자세1        StanceSeq = "npc자세1"
	StanceSeq_소환수_COMMAND_1 StanceSeq = "소환수-command-1"
	StanceSeq_권총모드          StanceSeq = "권총모드"
	StanceSeq_뇌신            StanceSeq = "뇌신"
	StanceSeq_소환            StanceSeq = "소환"
	StanceSeq_혈뢰            StanceSeq = "혈뢰"
	StanceSeq_NPC자세3        StanceSeq = "npc자세3"
	StanceSeq_기공            StanceSeq = "기공"
	StanceSeq_연기공           StanceSeq = "연기공"
	StanceSeq_침식            StanceSeq = "침식"
	StanceSeq_납도            StanceSeq = "납도"
	StanceSeq_찌르기           StanceSeq = "찌르기"
	StanceSeq_역수            StanceSeq = "역수"
	StanceSeq_은신            StanceSeq = "은신"
	StanceSeq_강기공           StanceSeq = "강기공"
	StanceSeq_검령세           StanceSeq = "검령세"
	StanceSeq_NPC주시자세3      StanceSeq = "npc주시자세3"
	StanceSeq_철벽            StanceSeq = "철벽"
	StanceSeq_광기            StanceSeq = "광기"
	StanceSeq_파괴            StanceSeq = "파괴"
	StanceSeq_베기            StanceSeq = "베기"
	StanceSeq_천검세           StanceSeq = "천검세"
	StanceSeq_냉정            StanceSeq = "냉정"
	StanceSeq_장궁            StanceSeq = "장궁"
	StanceSeq_런처모드          StanceSeq = "런처모드"
	StanceSeq_주술            StanceSeq = "주술"
	StanceSeq_우퍼            StanceSeq = "우퍼"
)

func (t *StanceSeq) UnmarshalText(text []byte) error {
	*t = StanceSeq(string(text))
	return nil
}

// PropField 预定义类型
type PropField string

func (t *PropField) UnmarshalText(text []byte) error {
	*t = PropField(string(text))
	return nil
}

// Publisher 预定义类型
type Publisher string

func (t *Publisher) UnmarshalText(text []byte) error {
	*t = Publisher(string(text))
	return nil
}
