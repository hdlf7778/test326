// 用例1：优秀学员 - 985硕士、党员、多项证书、高分雷达
export const mockCase1 = {
  generated_at: '2026-03-20',
  banner: {
    name: '张博文',
    avatar_char: '张',
    school: '北京大学',
    major_name: '计算机科学与技术',
    major_code: '080901',
    education_label: '硕士',
    graduate_type_label: '2026年应届毕业生',
    source_label: '全流程服务中'
  },
  personal_info: {
    gender: '男',
    birthdate: '2000-03-15',
    ethnicity: '汉族',
    political_status: { label: '中共党员', tag_color: 'green' },
    household_registration: '北京市海淀区',
    residence: '北京市海淀区',
    place_of_origin: '山东省济南市',
    graduation_time: '2026年06月'
  },
  education_skills: {
    education: '硕士 · 全日制',
    school_tier: '985',
    major_category: '08工学-0809计算机类',
    language_level: { label: 'CET-6 586分', tag_color: 'green' },
    qualifications: { labels: ['软件设计师', '教师资格证', 'PMP'], tag_color: 'green' },
    years_of_experience: '两年'
  },
  career_intentions: [
    { priority: 1, text: '国家公务员' },
    { priority: 2, text: '央企招聘、地方国企招聘' },
    { priority: 3, text: '事业单位、银行招聘' }
  ],
  preferred_locations: [
    { priority: 1, province: '北京', cities: '' },
    { priority: 2, province: '山东', cities: '济南 · 青岛' },
    { priority: 3, province: '上海', cities: '' }
  ],
  radar: {
    dimensions: [
      { key: 'academic_background', name: '院校背景素养', score: 92, detail: { A1: 32, A2: 40, A3: 20 } },
      { key: 'political_quality', name: '政治素养', score: 84, detail: { B1: 60, B2: 24 } },
      { key: 'professional_quality', name: '专业素养', score: 65, detail: { C1: 22, C2: 30, C3: 13 } },
      { key: 'practical_quality', name: '实践素养', score: 73, detail: { D1: 35, D2: 15, D3: 8, D4: 15 } },
      { key: 'career_quality', name: '职业素养', score: 80, detail: { E1: 30, E2: 20, E3: 10, E4: 20 } }
    ]
  },
  has_ai_data: true
}

// 用例2：信息不完整 + AI未生成 - 专科、空值多、无AI数据
export const mockCase2 = {
  generated_at: '2026-03-25',
  banner: {
    name: '李',
    avatar_char: '李',
    school: '—',
    major_name: '会计学',
    major_code: '120203',
    education_label: '大专',
    graduate_type_label: '非应届',
    source_label: '直通卡服务中'
  },
  personal_info: {
    gender: '女',
    birthdate: '—',
    ethnicity: '—',
    political_status: { label: '—', tag_color: '' },
    household_registration: '—',
    residence: '—',
    place_of_origin: '河南省郑州市',
    graduation_time: '—'
  },
  education_skills: {
    education: '大专 · 非全日制',
    school_tier: '普通高校',
    major_category: '—',
    language_level: { label: '—', tag_color: '' },
    qualifications: { labels: ['无'], tag_color: 'red' },
    years_of_experience: '无'
  },
  career_intentions: [],
  preferred_locations: [],
  radar: {
    dimensions: [
      { key: 'academic_background', name: '院校背景素养', score: 18, detail: { A1: 8, A2: 0, A3: 10 } },
      { key: 'political_quality', name: '政治素养', score: 0, detail: { B1: 0, B2: 0 } },
      { key: 'professional_quality', name: '专业素养', score: 3, detail: { C1: 0, C2: 3, C3: 0 } },
      { key: 'practical_quality', name: '实践素养', score: 0, detail: { D1: 0, D2: 0, D3: 0, D4: 0 } },
      { key: 'career_quality', name: '职业素养', score: 0, detail: { E1: 0, E2: 0, E3: 0, E4: 0 } }
    ]
  },
  has_ai_data: false
}

// 默认用例：普通本科学员
export const mockCareerBackground = {
  generated_at: '2026-03-12',
  banner: {
    name: '王雯婧',
    avatar_char: '王',
    school: '北华航天工业学院',
    major_name: '微电子科学与工程',
    major_code: '080704',
    education_label: '本科',
    graduate_type_label: '2026年应届毕业生',
    source_label: '全流程服务中'
  },
  personal_info: {
    gender: '女',
    birthdate: '2003-05-12',
    ethnicity: '汉族',
    political_status: { label: '群众', tag_color: 'orange' },
    household_registration: '河北省廊坊市',
    residence: '河北省廊坊市',
    place_of_origin: '河北省廊坊市',
    graduation_time: '2026年06月'
  },
  education_skills: {
    education: '本科 · 全日制',
    school_tier: '普通高校',
    major_category: '08工学-0807电子信息类',
    language_level: { label: 'CET-4 452分', tag_color: 'green' },
    qualifications: { labels: ['无'], tag_color: 'red' },
    years_of_experience: '无'
  },
  career_intentions: [
    { priority: 1, text: '央企招聘、地方国企招聘' },
    { priority: 2, text: '地方公务员、国家公务员' },
    { priority: 3, text: '事业单位' }
  ],
  preferred_locations: [
    { priority: 1, province: '北京', cities: '' },
    { priority: 2, province: '河北', cities: '石家庄 · 廊坊 · 邢台' },
    { priority: 3, province: '江苏', cities: '首选苏州 · 南京，其他城市亦可' }
  ],
  radar: {
    dimensions: [
      { key: 'academic_background', name: '院校背景素养', score: 45, detail: { A1: 24, A2: 12, A3: 20 } },
      { key: 'political_quality', name: '政治素养', score: 10, detail: { B1: 12, B2: 0 } },
      { key: 'professional_quality', name: '专业素养', score: 30, detail: { C1: 10, C2: 8, C3: 12 } },
      { key: 'practical_quality', name: '实践素养', score: 12, detail: { D1: 12, D2: 0, D3: 0, D4: 0 } },
      { key: 'career_quality', name: '职业素养', score: 55, detail: { E1: 20, E2: 10, E3: 5, E4: 20 } }
    ]
  },
  has_ai_data: true
}
