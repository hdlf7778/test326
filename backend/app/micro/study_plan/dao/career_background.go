package dao

import (
	"offcn_ai/app/micro/study_plan/model"
)

// GetMajorByID 根据专业ID查询专业信息
func (d *Dao) GetMajorByID(majorID uint64) (*model.Major, error) {
	var major model.Major
	err := d.GetThirdGormDB().Where("id = ?", majorID).First(&major).Error
	if err != nil {
		return nil, err
	}
	return &major, nil
}

// GetAreaNameByCode 根据地区code查询地区名称
func (d *Dao) GetAreaNameByCode(code int) (string, error) {
	var name string
	err := d.GetThirdGormDB().Table("area").
		Select("name").
		Where("code = ?", code).
		Scan(&name).Error
	if err != nil {
		return "", err
	}
	return name, nil
}

// GetResumeSubTableCounts 通过单条SQL查询简历8个子表的记录数
func (d *Dao) GetResumeSubTableCounts(resumeID uint64) (*model.ResumeSubCounts, error) {
	var counts model.ResumeSubCounts
	sql := `SELECT
		(SELECT COUNT(*) FROM student_internship_experience WHERE resume_id = ? AND is_deleted = 0) AS internship_count,
		(SELECT COUNT(*) FROM student_work_experience WHERE resume_id = ? AND is_deleted = 0) AS work_count,
		(SELECT COUNT(*) FROM student_research_project_experience WHERE resume_id = ? AND is_deleted = 0) AS research_count,
		(SELECT COUNT(*) FROM student_publication_patent_experience WHERE resume_id = ? AND is_deleted = 0) AS publication_count,
		(SELECT COUNT(*) FROM student_practical_experience WHERE resume_id = ? AND is_deleted = 0) AS practical_count,
		(SELECT COUNT(*) FROM student_award_situation WHERE resume_id = ? AND is_deleted = 0) AS award_count,
		(SELECT COUNT(*) FROM student_campus_competition_experience WHERE resume_id = ? AND is_deleted = 0) AS competition_count,
		(SELECT COUNT(*) FROM student_campus_work_experience WHERE resume_id = ? AND is_deleted = 0) AS campus_work_count`

	err := d.GetDB().Raw(sql,
		resumeID, resumeID, resumeID, resumeID,
		resumeID, resumeID, resumeID, resumeID,
	).Scan(&counts).Error
	if err != nil {
		return nil, err
	}
	return &counts, nil
}

// GetAwardLevels 获取简历下所有奖项级别
func (d *Dao) GetAwardLevels(resumeID uint64) ([]string, error) {
	var levels []string
	err := d.GetDB().Model(&model.StudentAwardSituation{}).
		Select("award_level").
		Where("resume_id = ? AND is_deleted = 0", resumeID).
		Pluck("award_level", &levels).Error
	if err != nil {
		return nil, err
	}
	return levels, nil
}

// GetCompetitionLevels 获取简历下所有大赛级别
func (d *Dao) GetCompetitionLevels(resumeID uint64) ([]string, error) {
	var levels []string
	err := d.GetDB().Model(&model.StudentCampusCompetitionExperience{}).
		Select("competition_level").
		Where("resume_id = ? AND is_deleted = 0", resumeID).
		Pluck("competition_level", &levels).Error
	if err != nil {
		return nil, err
	}
	return levels, nil
}

// GetCampusWorkPositions 获取简历下所有校园工作职务
func (d *Dao) GetCampusWorkPositions(resumeID uint64) ([]string, error) {
	var positions []string
	err := d.GetDB().Model(&model.StudentCampusWorkExperience{}).
		Select("work_position").
		Where("resume_id = ? AND is_deleted = 0", resumeID).
		Pluck("work_position", &positions).Error
	if err != nil {
		return nil, err
	}
	return positions, nil
}

// GetPracticalContents 获取简历下所有社会实践内容
func (d *Dao) GetPracticalContents(resumeID uint64) ([]string, error) {
	var contents []string
	err := d.GetDB().Model(&model.StudentPracticalExperience{}).
		Select("practice_content").
		Where("resume_id = ? AND is_deleted = 0", resumeID).
		Pluck("practice_content", &contents).Error
	if err != nil {
		return nil, err
	}
	return contents, nil
}

// GetPublicationInfos 获取简历下所有出版论著信息
func (d *Dao) GetPublicationInfos(resumeID uint64) ([]string, error) {
	var infos []string
	expr := "CONCAT_WS('；', NULLIF(publication_info, ''), NULLIF(patent_info, ''))"
	err := d.GetDB().Model(&model.StudentPublicationPatentExperience{}).
		Where("resume_id = ? AND is_deleted = 0", resumeID).
		Pluck(expr, &infos).Error
	if err != nil {
		return nil, err
	}
	return infos, nil
}

// GetLatestAIAnalysisByStudentID 获取学员最新的AI分析结果
func (d *Dao) GetLatestAIAnalysisByStudentID(studentID uint64) (*model.AIAnalysis, error) {
	var analysis model.AIAnalysis
	err := d.GetDB().Where("student_id = ?", studentID).
		Order("created_at DESC").
		First(&analysis).Error
	if err != nil {
		return nil, err
	}
	return &analysis, nil
}

// GetStudentByPhone 通过手机号查询 student 表信息
func (d *Dao) GetStudentByPhone(phone string) (*model.Student, error) {
	var student model.Student
	err := d.GetDB().Where("phone = ? AND status = ?", phone, 1).First(&student).Error
	if err != nil {
		return nil, err
	}
	return &student, nil
}

// GetStudentResumeByStudentID 根据学员ID获取简历
func (d *Dao) GetStudentResumeByStudentID(studentID uint64) (*model.StudentResume, error) {
	var resume model.StudentResume
	err := d.GetDB().Where("student_id = ?", studentID).First(&resume).Error
	if err != nil {
		return nil, err
	}
	return &resume, nil
}

// GetEducationExperiencesByResumeID 根据简历ID获取教育经历列表
func (d *Dao) GetEducationExperiencesByResumeID(resumeID uint64) ([]*model.StudentEducationExperience, error) {
	var experiences []*model.StudentEducationExperience
	err := d.GetDB().Where("resume_id = ? AND is_deleted = 0", resumeID).
		Order("id").
		Find(&experiences).Error
	if err != nil {
		return nil, err
	}
	return experiences, nil
}
