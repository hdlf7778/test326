# Architecture Design: Career Background (就业背景)

## 1. API Design

### Endpoint

```
GET /offcn_vip/v1/resume_front/getCareerBackground
```

**Authentication**: Cookie `OFFCNSESSID` via `srv.ResumeUserVerification(c)` — same as all other `resume_front` endpoints.

**Request Parameters**: None. The current student's phone number is extracted from the session.

**Response JSON**:

```json
{
  "code": 0,
  "message": "OK",
  "data": {
    "generated_at": "2026-03-12",
    "banner": {
      "name": "王雯婧",
      "school": "北华航天工业学院",
      "major_name": "微电子科学与工程",
      "major_code": "080704",
      "education_label": "本科",
      "graduate_type_label": "2026年应届毕业生",
      "source_label": "全流程服务中"
    },
    "personal_info": {
      "gender": "女",
      "birthdate": "2003-05-12",
      "ethnicity": "汉族",
      "political_status": { "label": "群众", "tag_color": "orange" },
      "household_registration": "河北省廊坊市",
      "residence": "河北省廊坊市",
      "place_of_origin": "河北省廊坊市",
      "graduation_time": "2026年06月"
    },
    "education_skills": {
      "education": "本科 · 全日制",
      "school_tier": "普通高校",
      "major_category": "08工学-0807电子信息类",
      "language_level": { "label": "CET-4 452分", "tag_color": "green" },
      "qualifications": { "labels": ["无"], "tag_color": "red" },
      "years_of_experience": "无"
    },
    "career_intentions": [
      { "priority": 1, "text": "央企招聘、地方国企招聘" },
      { "priority": 2, "text": "地方公务员、国家公务员" },
      { "priority": 3, "text": "事业单位" }
    ],
    "preferred_locations": [
      { "priority": 1, "province": "北京", "cities": "" },
      { "priority": 2, "province": "河北", "cities": "石家庄 · 廊坊 · 邢台" },
      { "priority": 3, "province": "江苏", "cities": "首选苏州 · 南京，其他城市亦可" }
    ],
    "radar": {
      "dimensions": [
        { "key": "academic", "name": "院校背景素养", "score": 45, "detail": { "A1": 24, "A2": 12, "A3": 20 } },
        { "key": "political", "name": "政治素养", "score": 10, "detail": { "B1": 12, "B2": 0 } },
        { "key": "professional", "name": "专业素养", "score": 30, "detail": { "C1": 10, "C2": 8, "C3": 12 } },
        { "key": "practical", "name": "实践素养", "score": 12, "detail": { "D1": 12, "D2": 0, "D3": 0, "D4": 0 } },
        { "key": "career", "name": "职业素养", "score": 55, "detail": { "E1": 20, "E2": 10, "E3": 5, "E4": 20 } }
      ]
    },
    "has_ai_data": true
  }
}
```

**Design decisions**:
- **Single endpoint** aggregates all data (~2-3 KB). One round-trip, simpler frontend, easy to cache.
- **Backend computes scores; frontend generates diagnosis text and colors.** Scores are deterministic math server-side. Diagnosis wording is presentational.
- **Tag colors as semantic strings** (`"orange"`, `"green"`, `"red"`) — frontend maps to CSS variables.
- **Sub-indicator detail exposed** in `radar.dimensions[].detail` for future drill-down.
- **`generated_at`** is AI analysis completion timestamp, fallback to current date if no AI data.

---

## 2. Backend Layer Design

### 2.1 Model Layer (`model/career_background.go`)

No new DB entities — all source tables already have GORM models. New file defines **response DTOs only**:

```go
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

type TagField struct {
    Label    string `json:"label"`
    TagColor string `json:"tag_color"` // "orange"|"green"|"red"|""
}

type MultiTagField struct {
    Labels   []string `json:"labels"`
    TagColor string   `json:"tag_color"`
}

type CareerBanner struct {
    Name              string `json:"name"`
    School            string `json:"school"`
    MajorName         string `json:"major_name"`
    MajorCode         string `json:"major_code"`
    EducationLabel    string `json:"education_label"`
    GraduateTypeLabel string `json:"graduate_type_label"`
    SourceLabel       string `json:"source_label"`
}

type CareerPersonalInfo struct {
    Gender                 string   `json:"gender"`
    Birthdate              string   `json:"birthdate"`
    Ethnicity              string   `json:"ethnicity"`
    PoliticalStatus        TagField `json:"political_status"`
    HouseholdRegistration  string   `json:"household_registration"`
    Residence              string   `json:"residence"`
    PlaceOfOrigin          string   `json:"place_of_origin"`
    GraduationTime         string   `json:"graduation_time"`
}

type CareerEducationSkills struct {
    Education         string        `json:"education"`
    SchoolTier        string        `json:"school_tier"`
    MajorCategory     string        `json:"major_category"`
    LanguageLevel     TagField      `json:"language_level"`
    Qualifications    MultiTagField `json:"qualifications"`
    YearsOfExperience string        `json:"years_of_experience"`
}

type CareerIntention struct {
    Priority int    `json:"priority"`
    Text     string `json:"text"`
}

type PreferredLocation struct {
    Priority int    `json:"priority"`
    Province string `json:"province"`
    Cities   string `json:"cities"`
}

type CareerRadar struct {
    Dimensions []RadarDimension `json:"dimensions"`
}

type RadarDimension struct {
    Key    string         `json:"key"`
    Name   string         `json:"name"`
    Score  int            `json:"score"`
    Detail map[string]int `json:"detail"`
}
```

### 2.2 DAO Layer (`dao/career_background.go`)

| Function | DB | Purpose |
|---|---|---|
| `GetCaijiUserByPhone(phone)` | `GetThirdGormDB()` | Full caiji_user record |
| `GetMajorsByIDs(ids)` | `GetThirdGormDB()` | Major tree lookup for name/code |
| `GetAreaNamesByIDs(ids)` | `GetThirdGormDB()` | Area name resolution |
| `GetResumeSubTableCounts(resumeID)` | `GetDB()` | Single query: COUNT of 8 sub-tables |
| `GetAwardLevels(resumeID)` | `GetDB()` | award_level values for C1 |
| `GetCompetitionLevels(resumeID)` | `GetDB()` | competition_level for C1 |
| `GetCampusWorkPositions(resumeID)` | `GetDB()` | work_position for E1 |
| `GetPracticalContents(resumeID)` | `GetDB()` | practice_content for B2 |
| `GetPublicationInfos(resumeID)` | `GetDB()` | author info for D4 |
| `GetLatestAIAnalysisByStudentID(studentID)` | `GetDB()` | Latest AI record |

**Optimized count query** (single round-trip):

```go
type ResumeSubCounts struct {
    InternshipCount  int
    WorkCount        int
    ResearchCount    int
    PublicationCount int
    PracticalCount   int
    AwardCount       int
    CompetitionCount int
    CampusWorkCount  int
}

func (d *Dao) GetResumeSubTableCounts(resumeID uint64) (*ResumeSubCounts, error) {
    var counts ResumeSubCounts
    err := d.GetDB().Raw(`
        SELECT
            (SELECT COUNT(*) FROM student_internship_experience WHERE resume_id = ? AND is_deleted = 0) AS internship_count,
            (SELECT COUNT(*) FROM student_work_experience WHERE resume_id = ? AND is_deleted = 0) AS work_count,
            (SELECT COUNT(*) FROM student_research_project_experience WHERE resume_id = ? AND is_deleted = 0) AS research_count,
            (SELECT COUNT(*) FROM student_publication_patent_experience WHERE resume_id = ? AND is_deleted = 0) AS publication_count,
            (SELECT COUNT(*) FROM student_practical_experience WHERE resume_id = ? AND is_deleted = 0) AS practical_count,
            (SELECT COUNT(*) FROM student_award_situation WHERE resume_id = ? AND is_deleted = 0) AS award_count,
            (SELECT COUNT(*) FROM student_campus_competition_experience WHERE resume_id = ? AND is_deleted = 0) AS competition_count,
            (SELECT COUNT(*) FROM student_campus_work_experience WHERE resume_id = ? AND is_deleted = 0) AS campus_work_count
    `, resumeID, resumeID, resumeID, resumeID, resumeID, resumeID, resumeID, resumeID).
        Scan(&counts).Error
    return &counts, err
}
```

### 2.3 Service Layer (`service/career_background.go`)

```go
func (srv *Service) GetCareerBackground(phone string) (*model.CareerBackgroundResp, error)
```

**Orchestration flow**:

```
1. dao.GetCaijiUserByPhone(phone)           → caiji_user (source A)
2. dao.GetStudentResumeByStudentID(id)      → resume record
3. dao.GetEducationExperiences(resumeID)    → education (for banner + graduation time)
4. dao.GetResumeSubTableCounts(resumeID)    → counts for scoring
5. dao.GetAwardLevels(resumeID)             → C1 scoring
6. dao.GetCompetitionLevels(resumeID)       → C1 scoring
7. dao.GetCampusWorkPositions(resumeID)     → E1 scoring
8. dao.GetPracticalContents(resumeID)       → B2 scoring
9. dao.GetPublicationInfos(resumeID)        → D4 scoring
10. dao.GetLatestAIAnalysisByStudentID(id)  → source D
```

Then private helpers: `assembleBanner()`, `assemblePersonalInfo()`, `assembleEducationSkills()`, `parseExamBase()`, `parseAreaBase()`, `computeRadarScores()`.

**Enum mapping** — simple Go maps:

```go
var educationMap = map[int8]string{2: "大专", 3: "本科", 5: "硕士", 7: "博士"}
var politicalStatusMap = map[int8]string{1: "群众", 2: "共青团员", 3: "中共预备党员", 4: "中共党员", 5: "其他"}
```

### 2.4 HTTP Handler (`http/career_background.go`)

```go
func GetCareerBackgroundHandler(c *gin.Context) {
    user, err := srv.ResumeUserVerification(c)
    if err != nil {
        c.JSON(nil, ecode.NoLogin)
        return
    }
    resp, err := srv.GetCareerBackground(user.Phone)
    if err != nil {
        c.Error("获取就业背景失败")
        return
    }
    c.Success("OK", resp)
}
```

Route in `http/http.go`:

```go
resumeFrontGroup.GET("/getCareerBackground", GetCareerBackgroundHandler)
```

---

## 3. Frontend Component Architecture

### 3.1 File Structure

```
frontend/src/
├── api/careerPlanning.js
├── views/CareerPlanning/
│   ├── index.vue                              # Router wrapper
│   └── CareerBackground.vue                   # Main page
├── components/CareerBackground/
│   ├── SectionCard.vue                        # Shared card (teal bar + title + slot)
│   ├── PersonBanner.vue                       # Area 1
│   ├── PersonalInfoCard.vue                   # Area 2 left
│   ├── EducationSkillsCard.vue                # Area 2 right
│   ├── CareerIntentions.vue                   # Area 3
│   ├── PreferredLocations.vue                 # Area 4
│   └── RadarAssessment.vue                    # Area 5
├── utils/careerDiagnosis.js                   # Diagnosis + color logic
└── assets/css/careerBackground.scss           # All styles
```

### 3.2 Data Flow

```
CareerBackground.vue
  ├── onMounted() → getCareerBackground() → sets loading/backgroundData
  ├── <PersonBanner :data="banner" />
  ├── <div class="dual-cards">
  │     ├── <PersonalInfoCard :data="personalInfo" />
  │     └── <EducationSkillsCard :data="educationSkills" />
  ├── <CareerIntentions :items="careerIntentions" :hasAIData="hasAIData" />
  ├── <PreferredLocations :items="preferredLocations" :hasAIData="hasAIData" />
  └── <RadarAssessment :dimensions="radar.dimensions" />
```

- **Props down, no events up** — read-only page
- **Chart.js dynamic import** in RadarAssessment only (~45KB gzipped)
- **Skeleton loading** via Element Plus `<el-skeleton>`
- **SectionCard.vue** — shared wrapper with teal indicator bar

### 3.3 Router Changes

```js
{
  path: 'career-planning',
  name: '就业规划',
  redirect: '/career-planning/background',
  component: () => import('../views/CareerPlanning/index.vue'),
  children: [
    {
      path: 'background',
      name: '就业背景',
      component: () => import('../views/CareerPlanning/CareerBackground.vue'),
      meta: { title: '就业背景', role: 'student' }
    }
  ]
}
```

### 3.4 Menu Changes

Add `<el-sub-menu index="career-planning">` with 4 children in MainMenu.vue.

---

## 4. Data Flow Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         DATABASES                               │
│  ┌─ e-commerce DB ──────┐   ┌─ offcn_vip DB ──────────────┐   │
│  │  caiji_user (A)      │   │  student_resume             │   │
│  │  caiji_majors        │   │  9 sub-tables (B)           │   │
│  └──────────┬───────────┘   │  ai_analyses (D)            │   │
│             │               └──────────┬───────────────────┘   │
└─────────────┼──────────────────────────┼───────────────────────┘
              │ GetThirdGormDB()         │ GetDB()
              ▼                          ▼
┌─────────────────────────────────────────────────────────────────┐
│  DAO LAYER: dao/career_background.go                            │
│  Cross-DB queries, parameterized, single-trip counts            │
└──────────────────────────┬──────────────────────────────────────┘
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│  SERVICE LAYER: service/career_background.go                    │
│  Data aggregation + enum mapping + scoring engine               │
│  → assembleBanner, assemblePersonalInfo, computeRadarScores     │
└──────────────────────────┬──────────────────────────────────────┘
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│  HTTP LAYER: http/career_background.go (thin handler)           │
│  Auth → Service call → c.Success("OK", resp)                   │
└──────────────────────────┬──────────────────────────────────────┘
                           │ JSON response
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│  FRONTEND                                                       │
│  api/careerPlanning.js → CareerBackground.vue                   │
│  → 7 child components (props-down, no events)                   │
│  → Chart.js radar (dynamic import) + careerDiagnosis.js         │
└─────────────────────────────────────────────────────────────────┘
```

---

## 5. Scoring Engine Design

All scores are integers, capped at sub-indicator maximum via `capScore(score, max)`.

### Dimension 1: 院校背景素养 (max 100)

| Sub | Max | Rule |
|-----|-----|------|
| A1 学历层次 | 40 | 博士=40, 硕士=32, 本科=24, 专升本=16, 专科=8 |
| A2 院校实力 | 40 | 985=40, 211=32, 双一流=28, 省重点=20, 普通高校=12 |
| A3 学历性质 | 20 | 全日制=20, 非全日制=10 |

### Dimension 2: 政治素养 (max 100)

| Sub | Max | Rule |
|-----|-----|------|
| B1 政治身份 | 60 | 党员=60, 预备=48, 团员=24, 群众=12 |
| B2 社会实践 | 40 | 每段+8, 含"志愿/公益/支教/三下乡"关键词+10, cap 40 |

### Dimension 3: 专业素养 (max 100)

| Sub | Max | Rule |
|-----|-----|------|
| C1 奖励竞赛 | 35 | Awards(cap 20): 国际+15/国家+12/省+8/校+4/院+2; Competitions(cap 15): 国家+15/省+10/校+5 |
| C2 资格证书 | 30 | 专业证书+10, 计算机二级+8, 六级+5, 其他+3, cap 30 |
| C3 专业匹配度 | 35 | V1.0 返回 0（依赖职位匹配数据） |

### Dimension 4: 实践素养 (max 100)

| Sub | Max | Rule |
|-----|-----|------|
| D1 实习 | 35 | 每段+12, cap 35 |
| D2 工作 | 15 | 每段+8, cap 15 |
| D3 科研 | 25 | 每个+8, 含"毕业"加+5, cap 25 |
| D4 论著 | 25 | 第一作者/申请人+15, 其他+8, cap 25 |

### Dimension 5: 职业素养 (max 100)

| Sub | Max | Rule |
|-----|-----|------|
| E1 干部经历 | 30 | 关键词匹配取最高: 部长/主任=30, 副部长=24, 班长/团支书=20, 社长=15, 委员=12 |
| E2 工作年限 | 30 | 每年+10, cap 30 |
| E3 社会实践 | 20 | 每段+5, cap 20 |
| E4 实习工作综合 | 20 | 有实习+10, 有工作+10 |

---

## 6. Files Summary

### New Backend Files (4)

| File | Purpose |
|------|---------|
| `model/career_background.go` | Response DTOs + enum maps |
| `dao/career_background.go` | Cross-DB read queries |
| `service/career_background.go` | Data aggregation + scoring engine |
| `http/career_background.go` | Thin HTTP handler |

### Modified Backend (1)

| File | Change |
|------|--------|
| `http/http.go` | Add route to `resumeFrontGroup` |

### New Frontend Files (11)

| File | Purpose |
|------|---------|
| `api/careerPlanning.js` | API module |
| `views/CareerPlanning/index.vue` | Router wrapper |
| `views/CareerPlanning/CareerBackground.vue` | Main page |
| `components/CareerBackground/SectionCard.vue` | Shared card wrapper |
| `components/CareerBackground/PersonBanner.vue` | Banner |
| `components/CareerBackground/PersonalInfoCard.vue` | Info grid |
| `components/CareerBackground/EducationSkillsCard.vue` | Skills grid |
| `components/CareerBackground/CareerIntentions.vue` | Intention chips |
| `components/CareerBackground/PreferredLocations.vue` | Location chips |
| `components/CareerBackground/RadarAssessment.vue` | Radar + bars |
| `utils/careerDiagnosis.js` | Diagnosis text |
| `assets/css/careerBackground.scss` | Styles |

### Modified Frontend (2)

| File | Change |
|------|--------|
| `router/index.js` | Add career-planning route group |
| `components/MainMenu.vue` | Add "就业规划" sub-menu |

### New Dependency

| Package | Version | Purpose |
|---------|---------|---------|
| `chart.js` | ^4.x | Radar chart (dynamic import, tree-shaken) |
