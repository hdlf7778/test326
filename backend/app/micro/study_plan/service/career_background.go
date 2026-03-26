package service

import (
	"encoding/json"
	"offcn_ai/app/micro/study_plan/model"
	"offcn_ai/library/log"
	"strconv"
	"strings"
	"time"
)

func (srv *Service) GetCareerBackground(phone string) (*model.CareerBackgroundResp, error) {
	student, err := srv.Dao.GetStudentByPhone(phone)
	if err != nil {
		return nil, err
	}

	resume, err := srv.Dao.GetStudentResumeByStudentID(uint64(student.ID))
	if err != nil {
		log.Errorf("GetStudentResumeByStudentID: %v", err)
	}

	var eduExps []*model.StudentEducationExperience
	var counts *model.ResumeSubCounts
	var awardLevels, competitionLevels, campusWorkPositions, practicalContents, publicationInfos []string

	if resume != nil {
		if exps, err := srv.Dao.GetEducationExperiencesByResumeID(resume.ID); err != nil {
			log.Errorf("GetEducationExperiences: %v", err)
		} else {
			eduExps = exps
		}
		if c, err := srv.Dao.GetResumeSubTableCounts(resume.ID); err != nil {
			log.Errorf("GetResumeSubTableCounts: %v", err)
		} else {
			counts = c
		}
		if v, err := srv.Dao.GetAwardLevels(resume.ID); err != nil {
			log.Errorf("GetAwardLevels: %v", err)
		} else {
			awardLevels = v
		}
		if v, err := srv.Dao.GetCompetitionLevels(resume.ID); err != nil {
			log.Errorf("GetCompetitionLevels: %v", err)
		} else {
			competitionLevels = v
		}
		if v, err := srv.Dao.GetCampusWorkPositions(resume.ID); err != nil {
			log.Errorf("GetCampusWorkPositions: %v", err)
		} else {
			campusWorkPositions = v
		}
		if v, err := srv.Dao.GetPracticalContents(resume.ID); err != nil {
			log.Errorf("GetPracticalContents: %v", err)
		} else {
			practicalContents = v
		}
		if v, err := srv.Dao.GetPublicationInfos(resume.ID); err != nil {
			log.Errorf("GetPublicationInfos: %v", err)
		} else {
			publicationInfos = v
		}
	}

	if counts == nil {
		counts = &model.ResumeSubCounts{}
	}

	aiAnalysis, err := srv.Dao.GetLatestAIAnalysisByStudentID(uint64(student.ID))
	if err != nil {
		log.Errorf("GetLatestAIAnalysis: %v", err)
	}

	hasAIData := aiAnalysis != nil
	generatedAt := time.Now().Format("2006-01-02")
	if aiAnalysis != nil {
		generatedAt = aiAnalysis.CreatedAt.Format("2006-01-02")
	}

	// 解析专业信息（避免重复查询）
	var major, parentMajor *model.Major
	majorID := parseMajorID(student.NewMajor)
	if majorID > 0 {
		major, _ = srv.Dao.GetMajorByID(majorID)
		if major != nil && major.ParentMajorID > 0 {
			parentMajor, _ = srv.Dao.GetMajorByID(major.ParentMajorID)
		}
	}

	resp := &model.CareerBackgroundResp{
		GeneratedAt:        generatedAt,
		Banner:             assembleBanner(student, eduExps, major),
		PersonalInfo:       srv.assemblePersonalInfo(student, eduExps),
		EducationSkills:    assembleEducationSkills(student, aiAnalysis, major, parentMajor),
		CareerIntentions:   parseCareerIntentions(safeAIField(aiAnalysis, "exam_base")),
		PreferredLocations: parsePreferredLocations(safeAIField(aiAnalysis, "area_base")),
		Radar: computeRadarScores(
			student, counts,
			awardLevels, competitionLevels,
			campusWorkPositions, practicalContents,
			publicationInfos,
		),
		HasAIData: hasAIData,
	}

	return resp, nil
}

func safeAIField(ai *model.AIAnalysis, field string) string {
	if ai == nil {
		return ""
	}
	switch field {
	case "exam_base":
		return ai.ExamBase
	case "area_base":
		return ai.AreaBase
	case "base_info":
		return ai.BaseInfo
	}
	return ""
}

func assembleBanner(student *model.Student, eduExps []*model.StudentEducationExperience, major *model.Major) model.CareerBanner {
	banner := model.CareerBanner{
		Name:              student.Name,
		AvatarChar:        firstChar(student.Name),
		School:            orDash(student.School),
		MajorName:         "—",
		MajorCode:         "—",
		EducationLabel:    orDash(model.EducationMap[student.Education]),
		GraduateTypeLabel: orDash(model.GraduateTypeMap[student.GraduateType]),
		SourceLabel:       orDash(model.SourceMap[student.Source]),
	}

	if banner.School == "—" && len(eduExps) > 0 {
		banner.School = orDash(eduExps[0].School)
	}
	if major != nil {
		banner.MajorName = major.MajorName
		banner.MajorCode = major.MajorCode
	}

	return banner
}

// assemblePersonalInfo 组装个人信息
func (srv *Service) assemblePersonalInfo(student *model.Student, eduExps []*model.StudentEducationExperience) model.CareerPersonalInfo {
	info := model.CareerPersonalInfo{
		Gender:                orDash(model.GenderMap[student.Gender]),
		Birthdate:             orDash(formatDate(student.Birthdate)),
		Ethnicity:             orDash(ethnicityName(uint(student.Ethnicity))),
		PoliticalStatus:       buildPoliticalStatusTag(uint8(student.PoliticalStatus)),
		HouseholdRegistration: srv.resolveAreaName(student.HouseholdRegistration),
		Residence:             srv.resolveAreaName(student.Residence),
		PlaceOfOrigin:         srv.resolveAreaName(student.PlaceOfOrigin),
		GraduationTime:        "—",
	}

	// 毕业时间：取第一条教育经历的 EndTime
	if len(eduExps) > 0 && eduExps[0].EndTime != "" {
		info.GraduationTime = eduExps[0].EndTime
	}

	return info
}

func assembleEducationSkills(student *model.Student, aiAnalysis *model.AIAnalysis, major, parentMajor *model.Major) model.CareerEducationSkills {
	eduLabel := orDash(model.EducationMap[student.Education])
	eduTypeLabel := orDash(model.EducationTypeMap[student.EducationType])
	education := eduLabel
	if eduLabel != "—" && eduTypeLabel != "—" {
		education = eduLabel + " · " + eduTypeLabel
	}

	skills := model.CareerEducationSkills{
		Education:         education,
		SchoolTier:        orDash(model.SchoolTierMap[student.SchoolTier]),
		MajorCategory:     "—",
		LanguageLevel:     buildLanguageLevelTag(student.NewLanguageLevel, aiAnalysis),
		Qualifications:    buildQualificationsTag(student.NewQualifications),
		YearsOfExperience: orDash(model.YearsOfExperienceMap[student.YearsOfExperience]),
	}

	if parentMajor != nil {
		skills.MajorCategory = parentMajor.MajorName
	}

	return skills
}

// parseCareerIntentions 解析就业意向
func parseCareerIntentions(examBase string) []model.CareerIntention {
	if examBase == "" {
		return []model.CareerIntention{}
	}

	var items []string

	// 尝试 JSON 数组解析
	if err := json.Unmarshal([]byte(examBase), &items); err != nil {
		// 退回到逗号分隔
		items = splitAndTrim(examBase, ",")
	}

	var intentions []model.CareerIntention
	for i, item := range items {
		if i >= 3 {
			break
		}
		if item == "" {
			continue
		}
		intentions = append(intentions, model.CareerIntention{
			Priority: i + 1,
			Text:     item,
		})
	}
	return intentions
}

// parsePreferredLocations 解析意向工作地点
func parsePreferredLocations(areaBase string) []model.PreferredLocation {
	if areaBase == "" {
		return []model.PreferredLocation{}
	}

	// 尝试 JSON 数组解析（可能是地区名称数组或对象数组）
	var rawItems []json.RawMessage
	if err := json.Unmarshal([]byte(areaBase), &rawItems); err != nil {
		// 简单逗号分隔字符串
		items := splitAndTrim(areaBase, ",")
		var locations []model.PreferredLocation
		for i, item := range items {
			if i >= 3 {
				break
			}
			if item == "" {
				continue
			}
			locations = append(locations, model.PreferredLocation{
				Priority: i + 1,
				Province: item,
				Cities:   "",
			})
		}
		return locations
	}

	var locations []model.PreferredLocation
	for i, raw := range rawItems {
		if i >= 3 {
			break
		}
		// 尝试解析为对象 {"province": "...", "cities": "..."}
		var loc struct {
			Province string `json:"province"`
			Cities   string `json:"cities"`
		}
		if err := json.Unmarshal(raw, &loc); err == nil && loc.Province != "" {
			locations = append(locations, model.PreferredLocation{
				Priority: i + 1,
				Province: loc.Province,
				Cities:   loc.Cities,
			})
			continue
		}
		// 尝试解析为字符串
		var s string
		if err := json.Unmarshal(raw, &s); err == nil && s != "" {
			locations = append(locations, model.PreferredLocation{
				Priority: i + 1,
				Province: s,
				Cities:   "",
			})
		}
	}
	return locations
}

// computeRadarScores 计算雷达图五维得分
func computeRadarScores(
	student *model.Student,
	counts *model.ResumeSubCounts,
	awardLevels, competitionLevels []string,
	campusWorkPositions, practicalContents []string,
	publicationInfos []string,
) model.CareerRadar {
	dim1 := computeDim1(student)
	dim2 := computeDim2(student, practicalContents)
	dim3 := computeDim3(student, awardLevels, competitionLevels)
	dim4 := computeDim4(counts, publicationInfos)
	dim5 := computeDim5(student, counts, campusWorkPositions)

	return model.CareerRadar{
		Dimensions: []model.RadarDimension{dim1, dim2, dim3, dim4, dim5},
	}
}

// ----- 维度1: 院校背景素养 (max 100) -----

func computeDim1(student *model.Student) model.RadarDimension {
	// A1: 学历 (max 40)
	a1Map := map[uint8]int{7: 40, 5: 32, 3: 24, 2: 8}
	a1 := capScore(a1Map[uint8(student.Education)], 40)

	// A2: 学校层级 (max 40)
	a2Map := map[uint8]int{1: 40, 2: 32, 3: 28, 4: 12, 5: 36, 6: 28, 7: 20, 8: 12}
	a2 := capScore(a2Map[uint8(student.SchoolTier)], 40)

	// A3: 学历性质 (max 20)
	a3Map := map[uint8]int{1: 20, 2: 10}
	a3 := capScore(a3Map[uint8(student.EducationType)], 20)

	score := capScore(a1+a2+a3, 100)
	return model.RadarDimension{
		Key:  "academic_background",
		Name: "院校背景素养",
		Score: score,
		Detail: map[string]int{
			"A1_education":      a1,
			"A2_school_tier":    a2,
			"A3_education_type": a3,
		},
	}
}

// ----- 维度2: 政治素养 (max 100) -----

func computeDim2(student *model.Student, practicalContents []string) model.RadarDimension {
	// B1: 政治面貌 (max 60)
	b1Map := map[uint8]int{4: 60, 3: 48, 2: 24, 1: 12}
	b1 := capScore(b1Map[uint8(student.PoliticalStatus)], 60)

	// B2: 社会实践 (max 40)
	b2 := 0
	keywords := []string{"志愿", "公益", "支教", "三下乡"}
	for _, content := range practicalContents {
		b2 += 8
		for _, kw := range keywords {
			if strings.Contains(content, kw) {
				b2 += 10
				break
			}
		}
	}
	b2 = capScore(b2, 40)

	score := capScore(b1+b2, 100)
	return model.RadarDimension{
		Key:  "political_quality",
		Name: "政治素养",
		Score: score,
		Detail: map[string]int{
			"B1_political_status":    b1,
			"B2_practical_with_flag": b2,
		},
	}
}

// ----- 维度3: 专业素养 (max 100) -----

func computeDim3(student *model.Student, awardLevels, competitionLevels []string) model.RadarDimension {
	// C1: 获奖+竞赛 (max 35)
	awardScore := 0
	for _, level := range awardLevels {
		if strings.Contains(level, "国际") {
			awardScore += 15
		} else if strings.Contains(level, "国家") {
			awardScore += 12
		} else if strings.Contains(level, "省") {
			awardScore += 8
		} else if strings.Contains(level, "校") {
			awardScore += 4
		} else if strings.Contains(level, "院") {
			awardScore += 2
		}
	}
	awardScore = capScore(awardScore, 20)

	compScore := 0
	for _, level := range competitionLevels {
		if strings.Contains(level, "国家") {
			compScore += 15
		} else if strings.Contains(level, "省") {
			compScore += 10
		} else if strings.Contains(level, "校") {
			compScore += 5
		}
	}
	compScore = capScore(compScore, 15)
	c1 := capScore(awardScore+compScore, 35)

	// C2: 资格证书 (max 30)
	c2 := computeQualificationScore(student.NewQualifications)
	c2 = capScore(c2, 30)

	// C3: V1.0 stub
	c3 := 0

	score := capScore(c1+c2+c3, 100)
	return model.RadarDimension{
		Key:  "professional_quality",
		Name: "专业素养",
		Score: score,
		Detail: map[string]int{
			"C1_awards_competitions": c1,
			"C2_qualifications":     c2,
			"C3_stub":               c3,
		},
	}
}

// ----- 维度4: 实践素养 (max 100) -----

func computeDim4(counts *model.ResumeSubCounts, publicationInfos []string) model.RadarDimension {
	// D1: 实习经历 (max 35)
	d1 := capScore(counts.InternshipCount*12, 35)

	// D2: 工作经历 (max 15)
	d2 := capScore(counts.WorkCount*8, 15)

	// D3: 科研项目 (max 25)
	d3 := capScore(counts.ResearchCount*8, 25)

	// D4: 出版论著/专利 (max 25)
	d4 := 0
	for _, info := range publicationInfos {
		if strings.Contains(info, "第一作者") || strings.Contains(info, "第一申请人") {
			d4 += 15
		} else {
			d4 += 8
		}
	}
	d4 = capScore(d4, 25)

	score := capScore(d1+d2+d3+d4, 100)
	return model.RadarDimension{
		Key:  "practical_quality",
		Name: "实践素养",
		Score: score,
		Detail: map[string]int{
			"D1_internship":   d1,
			"D2_work":         d2,
			"D3_research":     d3,
			"D4_publications": d4,
		},
	}
}

// ----- 维度5: 职业素养 (max 100) -----

func computeDim5(student *model.Student, counts *model.ResumeSubCounts, campusWorkPositions []string) model.RadarDimension {
	// E1: 校园工作职务 (max 30)
	e1 := 0
	positionScores := []struct {
		keywords []string
		score    int
	}{
		{[]string{"部长", "主任"}, 30},
		{[]string{"副部长", "副主任"}, 24},
		{[]string{"班长", "团支书"}, 20},
		{[]string{"社长", "会长"}, 15},
		{[]string{"委员", "班委"}, 12},
	}
	for _, pos := range campusWorkPositions {
		for _, ps := range positionScores {
			matched := false
			for _, kw := range ps.keywords {
				if strings.Contains(pos, kw) {
					if ps.score > e1 {
						e1 = ps.score
					}
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
	}
	e1 = capScore(e1, 30)

	// E2: 工作年限 (max 30)
	e2Map := map[uint8]int{1: 0, 2: 10, 3: 20}
	e2, ok := e2Map[uint8(student.YearsOfExperience)]
	if !ok && student.YearsOfExperience >= 4 {
		e2 = 30
	}
	e2 = capScore(e2, 30)

	// E3: 社会实践次数 (max 20)
	e3 := capScore(counts.PracticalCount*5, 20)

	// E4: 实习+工作经历有无 (max 20)
	e4 := 0
	if counts.InternshipCount > 0 {
		e4 += 10
	}
	if counts.WorkCount > 0 {
		e4 += 10
	}
	e4 = capScore(e4, 20)

	score := capScore(e1+e2+e3+e4, 100)
	return model.RadarDimension{
		Key:  "career_quality",
		Name: "职业素养",
		Score: score,
		Detail: map[string]int{
			"E1_campus_position":   e1,
			"E2_years_experience":  e2,
			"E3_practical_count":   e3,
			"E4_has_intern_or_job": e4,
		},
	}
}

// ========== 辅助函数 ==========

// capScore 限制分数不超过上限
func capScore(score, max int) int {
	if score > max {
		return max
	}
	if score < 0 {
		return 0
	}
	return score
}

// firstChar 获取名字第一个字符
func firstChar(name string) string {
	runes := []rune(name)
	if len(runes) == 0 {
		return ""
	}
	return string(runes[0])
}

// orDash 空字符串返回 "—"
func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// splitAndTrim 分割并去除空白
func splitAndTrim(s, sep string) []string {
	parts := strings.Split(s, sep)
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// parseMajorID 从 NewMajor JSON 字段解析专业ID
// NewMajor 可能是 JSON 如 "[123]" 或 "123" 或 "{\"id\":123}" 等
func parseMajorID(newMajor string) uint64 {
	if newMajor == "" {
		return 0
	}

	// 尝试 JSON 数组 [id]
	var ids []uint64
	if err := json.Unmarshal([]byte(newMajor), &ids); err == nil && len(ids) > 0 {
		return ids[len(ids)-1]
	}

	// 尝试 JSON 数组 ["id"]
	var strIDs []string
	if err := json.Unmarshal([]byte(newMajor), &strIDs); err == nil && len(strIDs) > 0 {
		if id, err := strconv.ParseUint(strIDs[len(strIDs)-1], 10, 64); err == nil {
			return id
		}
	}

	// 尝试直接数字
	if id, err := strconv.ParseUint(strings.TrimSpace(newMajor), 10, 64); err == nil {
		return id
	}

	return 0
}

// resolveAreaName 通过地区code查询名称
func (srv *Service) resolveAreaName(code int) string {
	if code == 0 {
		return "—"
	}
	name, err := srv.Dao.GetAreaNameByCode(code)
	if err != nil || name == "" {
		return "—"
	}
	return name
}

// buildPoliticalStatusTag 构建政治面貌标签
func buildPoliticalStatusTag(status uint8) model.TagField {
	label := model.PoliticalStatusMap[int8(status)]
	if label == "" {
		label = "—"
	}
	color := model.PoliticalStatusTagColorMap[int8(status)]
	return model.TagField{Label: label, TagColor: color}
}

var ethnicityMap = map[uint]string{
	1: "汉族", 2: "蒙古族", 3: "回族", 4: "藏族", 5: "维吾尔族",
	6: "苗族", 7: "彝族", 8: "壮族", 9: "布依族", 10: "朝鲜族",
	11: "满族", 12: "侗族", 13: "瑶族", 14: "白族", 15: "土家族",
	16: "哈尼族", 17: "哈萨克族", 18: "傣族", 19: "黎族", 20: "傈僳族",
	21: "佤族", 22: "畲族", 23: "高山族", 24: "拉祜族", 25: "水族",
	26: "东乡族", 27: "纳西族", 28: "景颇族", 29: "柯尔克孜族", 30: "土族",
	31: "达斡尔族", 32: "仫佬族", 33: "羌族", 34: "布朗族", 35: "撒拉族",
	36: "毛南族", 37: "仡佬族", 38: "锡伯族", 39: "阿昌族", 40: "普米族",
	41: "塔吉克族", 42: "怒族", 43: "乌孜别克族", 44: "俄罗斯族", 45: "鄂温克族",
	46: "德昂族", 47: "保安族", 48: "裕固族", 49: "京族", 50: "塔塔尔族",
	51: "独龙族", 52: "鄂伦春族", 53: "赫哲族", 54: "门巴族", 55: "珞巴族",
	56: "基诺族",
}

func ethnicityName(code uint) string {
	return ethnicityMap[code]
}

// buildLanguageLevelTag 构建外语等级标签
func buildLanguageLevelTag(newLanguageLevel string, aiAnalysis *model.AIAnalysis) model.TagField {
	tag := model.TagField{Label: "—", TagColor: ""}

	if newLanguageLevel == "" {
		return tag
	}

	// 解析 JSON 获取等级 code
	var levels []int
	if err := json.Unmarshal([]byte(newLanguageLevel), &levels); err == nil && len(levels) > 0 {
		// 取最高等级
		highest := levels[0]
		for _, l := range levels[1:] {
			if l > highest {
				highest = l
			}
		}
		label := model.LanguageLevelMap[highest]
		if label != "" {
			tag.Label = label
			tag.TagColor = "green"
		}
	}

	// 尝试从 AI base_info 提取分数补充
	if aiAnalysis != nil && aiAnalysis.BaseInfo != "" {
		var baseInfo map[string]interface{}
		if err := json.Unmarshal([]byte(aiAnalysis.BaseInfo), &baseInfo); err == nil {
			if score, ok := baseInfo["language_score"]; ok {
				if scoreStr, ok := score.(string); ok && scoreStr != "" {
					tag.Label = tag.Label + "(" + scoreStr + "分)"
				}
			}
		}
	}

	return tag
}

// buildQualificationsTag 构建资格证书标签
func buildQualificationsTag(newQualifications string) model.MultiTagField {
	tag := model.MultiTagField{Labels: []string{"无"}, TagColor: "red"}

	if newQualifications == "" {
		return tag
	}

	// 解析 JSON: 可能是 [{"name":"xxx"}] 或 ["xxx"]
	var items []json.RawMessage
	if err := json.Unmarshal([]byte(newQualifications), &items); err != nil {
		return tag
	}

	if len(items) == 0 {
		return tag
	}

	var names []string
	for _, raw := range items {
		// 尝试对象 {"name":"xxx"}
		var obj struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(raw, &obj); err == nil && obj.Name != "" {
			names = append(names, obj.Name)
			continue
		}
		// 尝试字符串
		var s string
		if err := json.Unmarshal(raw, &s); err == nil && s != "" {
			names = append(names, s)
		}
	}

	if len(names) == 0 {
		return tag
	}
	return model.MultiTagField{Labels: names, TagColor: "green"}
}

// computeQualificationScore 计算资格证书维度得分 (C2)
func computeQualificationScore(newQualifications string) int {
	if newQualifications == "" {
		return 0
	}

	var items []json.RawMessage
	if err := json.Unmarshal([]byte(newQualifications), &items); err != nil {
		return 0
	}

	score := 0
	for _, raw := range items {
		name := extractQualName(raw)
		if name == "" {
			continue
		}
		if strings.Contains(name, "专业") || strings.Contains(name, "职业资格") {
			score += 10
		} else if strings.Contains(name, "计算机二级") || strings.Contains(name, "计算机等级") {
			score += 8
		} else if strings.Contains(name, "CET-6") || strings.Contains(name, "六级") {
			score += 5
		} else {
			score += 3
		}
	}
	return score
}

// extractQualName 从 JSON raw 中提取证书名称
func extractQualName(raw json.RawMessage) string {
	var obj struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && obj.Name != "" {
		return obj.Name
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return ""
}

