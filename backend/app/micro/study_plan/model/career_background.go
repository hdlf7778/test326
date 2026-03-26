package model

// 就业背景相关响应 DTO 和枚举映射

// CareerBackgroundResp 就业背景顶层响应
type CareerBackgroundResp struct {
	GeneratedAt        string              `json:"generated_at"`
	Banner             CareerBanner        `json:"banner"`
	PersonalInfo       CareerPersonalInfo  `json:"personal_info"`
	EducationSkills    CareerEducationSkills `json:"education_skills"`
	CareerIntentions   []CareerIntention   `json:"career_intentions"`
	PreferredLocations []PreferredLocation `json:"preferred_locations"`
	Radar              CareerRadar         `json:"radar"`
	HasAIData          bool                `json:"has_ai_data"`
}

// CareerBanner 头部横幅信息
type CareerBanner struct {
	Name              string `json:"name"`
	AvatarChar        string `json:"avatar_char"`
	School            string `json:"school"`
	MajorName         string `json:"major_name"`
	MajorCode         string `json:"major_code"`
	EducationLabel    string `json:"education_label"`
	GraduateTypeLabel string `json:"graduate_type_label"`
	SourceLabel       string `json:"source_label"`
}

// TagField 单标签字段
type TagField struct {
	Label    string `json:"label"`
	TagColor string `json:"tag_color"`
}

// MultiTagField 多标签字段
type MultiTagField struct {
	Labels   []string `json:"labels"`
	TagColor string   `json:"tag_color"`
}

// CareerPersonalInfo 个人信息
type CareerPersonalInfo struct {
	Gender                string   `json:"gender"`
	Birthdate             string   `json:"birthdate"`
	Ethnicity             string   `json:"ethnicity"`
	PoliticalStatus       TagField `json:"political_status"`
	HouseholdRegistration string   `json:"household_registration"`
	Residence             string   `json:"residence"`
	PlaceOfOrigin         string   `json:"place_of_origin"`
	GraduationTime        string   `json:"graduation_time"`
}

// CareerEducationSkills 教育与技能
type CareerEducationSkills struct {
	Education         string        `json:"education"`
	SchoolTier        string        `json:"school_tier"`
	MajorCategory     string        `json:"major_category"`
	LanguageLevel     TagField      `json:"language_level"`
	Qualifications    MultiTagField `json:"qualifications"`
	YearsOfExperience string        `json:"years_of_experience"`
}

// CareerIntention 就业意向
type CareerIntention struct {
	Priority int    `json:"priority"`
	Text     string `json:"text"`
}

// PreferredLocation 意向工作地点
type PreferredLocation struct {
	Priority int    `json:"priority"`
	Province string `json:"province"`
	Cities   string `json:"cities"`
}

// RadarDimension 雷达图维度
type RadarDimension struct {
	Key    string         `json:"key"`
	Name   string         `json:"name"`
	Score  int            `json:"score"`
	Detail map[string]int `json:"detail"`
}

// CareerRadar 雷达图数据
type CareerRadar struct {
	Dimensions []RadarDimension `json:"dimensions"`
}

// ResumeSubCounts 简历子项计数
type ResumeSubCounts struct {
	InternshipCount int `json:"internship_count"`
	WorkCount       int `json:"work_count"`
	ResearchCount   int `json:"research_count"`
	PublicationCount int `json:"publication_count"`
	PracticalCount  int `json:"practical_count"`
	AwardCount      int `json:"award_count"`
	CompetitionCount int `json:"competition_count"`
	CampusWorkCount int `json:"campus_work_count"`
}

// 枚举映射变量

var EducationMap = map[int8]string{
	2: "大专",
	3: "本科",
	5: "硕士",
	7: "博士",
}

var PoliticalStatusMap = map[int8]string{
	1: "群众",
	2: "共青团员",
	3: "中共预备党员",
	4: "中共党员",
	5: "其他",
}

var PoliticalStatusTagColorMap = map[int8]string{
	1: "orange",
	2: "orange",
	3: "green",
	4: "green",
	5: "",
}

var EducationTypeMap = map[int]string{
	1: "全日制",
	2: "非全日制",
}

var SchoolTierMap = map[int]string{
	1: "985",
	2: "211",
	3: "双一流",
	4: "普通高校",
	5: "QS前100",
	6: "QS前200",
	7: "QS前300",
	8: "QS300外",
}

var YearsOfExperienceMap = map[int]string{
	1:  "无",
	2:  "一年",
	3:  "两年",
	4:  "三年",
	5:  "四年",
	6:  "五年",
	7:  "六年",
	8:  "七年",
	9:  "八年",
	10: "九年",
	11: "十年",
	12: "十年以上",
}

var GraduateTypeMap = map[int8]string{
	1: "应届毕业生",
	2: "非应届",
	4: "2025年应届毕业生",
	5: "2026年应届毕业生",
	6: "2027年应届毕业生",
	7: "2028年应届毕业生",
}

var SourceMap = map[int8]string{
	1: "全流程服务中",
	2: "直通卡服务中",
}

var GenderMap = map[int8]string{
	1: "男",
	2: "女",
}

var LanguageLevelMap = map[int]string{
	1: "CET-4",
	2: "CET-6",
	3: "TEM-4",
	4: "TEM-8",
}
