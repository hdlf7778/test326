# Career Background (就业背景) -- Master Design Document

**Module**: 就业规划 > 就业背景
**Version**: 1.0
**Date**: 2026-03-26
**Status**: Design Complete

---

## 1. Context & Background

### 1.1 Product Context

The Student Service System (全流程就业服务平台) provides end-to-end career services for students: resume generation, AI-powered resume review, and job-person matching. The platform serves two roles -- students (学员) and teachers (教师).

**Career Background** is the first sub-page of the new "就业规划" (Career Planning) module, positioned below "简历批改" (Resume Review) in the student-side navigation. Its purpose is to aggregate a student's complete employment profile into a single-page view -- personal information, education/skills, employment intentions, target work locations, and a five-dimension radar assessment.

### 1.2 Data Sources

The page aggregates data from three independent sources across two databases:

| ID | Source | Database | Description |
|----|--------|----------|-------------|
| A | `caiji_user` + `caiji_majors` | e-commerce | Student structured fields (20+ columns), queried by phone number |
| B | `student_resume` + 9 sub-tables | offcn_vip | Resume experience data, used for radar scoring |
| D | `ai_analyses` (JSON from AI prompt) | offcn_vip | Interview transcript -> AI-generated JSON entities (`exam_base`, `area_base`, `base_info`) |

### 1.3 Navigation Position

```
Sidebar (student role):
  个人信息          /home
  简历批改 v
    简历生成        /resume/generate
    简历应用        /resume/application
  就业规划 v        <-- NEW module
    就业背景        /career-planning/background  <-- THIS PAGE
    就业分析        (future)
    就业形势        (future)
    就业考试        (future)
```

---

## 2. Requirements

### 2.1 Functional Requirements

#### FR-1: Page Layout (5 Card Areas)

| # | Area | Content | Data Source |
|---|------|---------|-------------|
| 1 | Personal Banner | Dark gradient card: avatar (name initial), name, school/major/education, graduate type tag, service status tag | A + B |
| 2 | Personal Info + Education & Skills | Dual-column cards, 8 + 6 key-value fields, colored tags for political status / language level / qualifications | A + B + D |
| 3 | Employment Intentions | Horizontal capsule chips with priority numbering (max 3) | D (exam_base) |
| 4 | Work Locations | Horizontal capsule chips with city detail sub-labels (max 3) | D (area_base) |
| 5 | Radar Assessment | Five-dimension radar chart + progress bars + auto-generated diagnosis text | A + B (computed) |

#### FR-2: Page Header

- Left: teal vertical bar + bold title "就业规划 . 就业背景"
- Right: generation timestamp (yyyy-MM-dd) + "导出报告" export button (same row, vertically centered)

#### FR-3: Five-Dimension Radar Scoring

Each dimension scores 0-100 points, computed **on the backend**:

| Dimension | Max | Sub-indicators |
|-----------|-----|----------------|
| 院校背景素养 | 100 | A1 学历层次 (40) + A2 院校实力 (40) + A3 学历性质 (20) |
| 政治素养 | 100 | B1 政治身份 (60) + B2 社会实践 (40) |
| 专业素养 | 100 | C1 奖励竞赛 (35) + C2 资格证书 (30) + C3 专业匹配度 (35) |
| 实践素养 | 100 | D1 实习经历 (35) + D2 工作经历 (15) + D3 科研项目 (25) + D4 论著专利 (25) |
| 职业素养 | 100 | E1 干部经历 (30) + E2 工作年限 (30) + E3 社会实践 (20) + E4 实习工作综合 (20) |

Frontend handles: radar chart rendering (Chart.js), progress bar colors, diagnosis text generation.

#### FR-4: Diagnosis Text (Frontend Logic)

```javascript
function generateDiagnosis(dimensions) {
  const sorted = [...dimensions].sort((a, b) => b.score - a.score);
  const top2 = sorted.slice(0, 2).map(d => d.name);
  const bottom2 = sorted.slice(3, 5).map(d => d.name);
  const mid = sorted[2].name;
  const adviceMap = {
    '实践素养': '优先补充实习经历',
    '政治素养': '提升政治面貌相关积累',
    '专业素养': '加强专业课和证书',
    '院校背景素养': '通过实习和证书弥补',
    '职业素养': '加强沟通和团队训练'
  };
  const advice = adviceMap[sorted[4].name] || '持续提升综合素质';
  return `${top2.join('和')}具备一定基础，${bottom2.join('与')}为核心短板，`
       + `${mid}有提升空间。建议${advice}。`;
}
```

#### FR-5: Progress Bar Color Rules

| Score Range | Color | CSS Variable |
|-------------|-------|-------------|
| >= 50 | Teal | `--teal` (#36B5A0) |
| 30 - 49 | Orange | `--warning` (#F5A623) |
| < 30 | Red | `--danger` (#E74C3C) |

#### FR-6: Five Page States

| State | Condition | Behavior |
|-------|-----------|----------|
| Normal | All data sources ready | Full render of all 5 areas |
| AI Not Ready | D source unavailable (no AI analysis) | Employment intentions / work locations show empty placeholder "暂无数据，请先完成职业测评"; language score hidden; A/B fields normal |
| Resume Empty | No student_resume or sub-tables empty | Radar B-related sub-indicators score 0; chart renders with low scores; diagnosis adapts |
| Info Incomplete | caiji_user partial nulls | Null fields show `—` (em dash); tag fields not rendered when null |
| Loading | Initial page load | Full-page skeleton screen; replaced by content with 0.3s fadeIn |

#### FR-7: Export Report

- Click "导出报告" button -> `GET /api/v1/career/export/{phone}` -> PDF download
- Button: teal gradient, white text, hover: translateY(-1px) + box-shadow

### 2.2 Non-Functional Requirements

#### NFR-1: Performance

- **Single API call** aggregates all data (banner, personal info, education/skills, intentions, locations, radar scores)
- Chart.js lazy-loaded via dynamic `import()` -- not in main bundle
- Target: < 500ms API response for cached data

#### NFR-2: Responsive Design

| Breakpoint | Behavior |
|------------|----------|
| >= 1100px | Full dual-column layout (personal info + education side-by-side) |
| 800 - 1100px | Personal info + education stack to single column |
| < 800px | Sidebar hidden; all cards single column; radar chart left-right -> top-bottom stack |

#### NFR-3: Accessibility

- Semantic HTML: `<section>`, `<article>`, `<header>` for card areas
- ARIA labels on radar chart canvas (`aria-label` describing dimensions and scores)
- Color-coded elements always have text labels (not color-only)

#### NFR-4: Color System

All colors via CSS custom properties (defined in `careerBackground.scss`):

| Variable | Value | Usage |
|----------|-------|-------|
| `--teal` | #36B5A0 | Primary, first-priority highlight, progress bar >= 50 |
| `--teal-dark` | #2A9D8F | Dark accent, banner gradient end |
| `--teal-light` | #E8F8F5 | Light background, active state |
| `--teal-gradient` | linear-gradient(135deg, #36B5A0, #2BBFB3) | Button gradient |
| `--header-bg` | #263B4F | Top nav, banner gradient start |
| `--text` | #333333 | Body text |
| `--text-secondary` | #888888 | Secondary text, labels |
| `--border` | #EEEEEE | Card borders, dividers |
| `--bg` | #F5F5F5 | Page background |
| `--danger` | #E74C3C | Red, progress bar < 30 |
| `--warning` | #F5A623 | Orange, progress bar 30-49 |
| `--info` | #5B9BD5 | Blue, second-priority dot |

---

## 3. Technical Decisions & Rationale

### 3.1 Mixed Scoring Mode

**Decision**: Backend computes 5 dimension scores; frontend handles visualization (chart rendering, progress bar colors, diagnosis text).

**Rationale**: The scoring engine involves cross-DB queries against 10+ tables with keyword matching and conditional aggregation -- this belongs server-side. Visualization logic (color thresholds, diagnosis text generation) is purely presentational and benefits from frontend flexibility without requiring API changes for UI tweaks.

### 3.2 Single Aggregated API Endpoint

**Decision**: `GET /offcn_vip/v1/resume_front/getCareerBackground` returns all data in one response.

**Rationale**: The page has no independent data sections that load at different times. A single call eliminates waterfall requests, reduces perceived latency, and simplifies the loading state (one skeleton -> one fadeIn transition). The backend aggregation cost is acceptable since all queries share the same student context.

### 3.3 Chart.js for Radar Chart

**Decision**: Use Chart.js (lazy-loaded) instead of ECharts or custom SVG.

**Rationale**: Chart.js is lightweight (~60KB gzipped), supports radar type natively, and the chart requirements are minimal (no tooltips, no ticks, no interaction beyond static display). ECharts would add ~200KB+ for features unused here. Lazy loading via `() => import('chart.js')` keeps it out of the critical path.

### 3.4 Route Structure as Nested Children

**Decision**: Career planning routes nest under the existing `Home/index.vue` layout, using a `CareerPlanning/index.vue` wrapper (same pattern as `Resume/index.vue`).

**Rationale**: Follows the established routing pattern. The `Home/index.vue` provides the header + sidebar + `<router-view>` layout. `CareerPlanning/index.vue` is a thin `<router-view />` wrapper enabling future sibling pages (就业分析, 就业形势, 就业考试) without restructuring.

### 3.5 Backend Service in study_plan Microservice

**Decision**: Add career background handler/service/dao/model within the existing `backend/app/micro/study_plan/` service, not a new microservice.

**Rationale**: The study_plan service already owns all resume-related routes (`/resume_front/*`, `/resume_back/*`), the student management routes, and has established connections to both the `offcn_vip` and `e-commerce` databases. Creating a separate service would duplicate connection setup and session middleware for no architectural benefit.

---

## 4. Detailed Design

### 4.1 API Contract

#### GET /offcn_vip/v1/resume_front/getCareerBackground

**Authentication**: Cookie `OFFCNSESSID` (session-based, student role)

**Parameters**: None (student identified from session)

**Response** (code 0 success):

```json
{
  "code": 0,
  "message": "OK",
  "data": {
    "generated_at": "2026-03-12",
    "banner": {
      "name": "王雯婧",
      "avatar_char": "王",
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

**Error states**:
- `code: -101` -- Not logged in (interceptor handles redirect)
- `code: -1` -- Business error (e.g., student record not found)

### 4.2 Backend Architecture

All new files reside in `backend/app/micro/study_plan/`:

```
study_plan/
├── model/career_background.go    # Response DTOs + enum maps
├── dao/career_background.go      # Cross-DB queries
├── service/career_background.go  # Data aggregation + scoring engine
├── http/career_background.go     # Thin handler
└── http/http.go                  # Route registration (add 1 line)
```

#### 4.2.1 Model Layer (`model/career_background.go`)

Response DTOs only -- no new database tables. All data is read from existing tables.

```go
// CareerBackgroundResp is the top-level API response payload
type CareerBackgroundResp struct {
    GeneratedAt        string              `json:"generated_at"`
    Banner             CareerBanner        `json:"banner"`
    PersonalInfo       CareerPersonalInfo  `json:"personal_info"`
    EducationSkills    CareerEducationSkills `json:"education_skills"`
    CareerIntentions   []CareerIntention   `json:"career_intentions"`
    PreferredLocations []PreferredLocation `json:"preferred_locations"`
    Radar              CareerRadar         `json:"radar"`
    HasAIData            bool                      `json:"has_ai_data"`
}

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

type TagField struct {
    Label    string `json:"label"`
    TagColor string `json:"tag_color"` // "orange" | "green" | "red" | ""
}

type MultiTagField struct {
    Labels   []string `json:"labels"`
    TagColor string   `json:"tag_color"`
}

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

type RadarDimension struct {
    Key    string         `json:"key"`
    Name   string         `json:"name"`
    Score  int            `json:"score"`
    Detail map[string]int `json:"detail"`
}

type CareerRadar struct {
    Dimensions []RadarDimension `json:"dimensions"`
}
```

#### 4.2.2 DAO Layer (`dao/career_background.go`)

Cross-database queries. The DAO performs read-only operations against existing tables:

1. **`GetCaijiUserByPhone(phone string)`** -- Query `caiji_user` from e-commerce DB (joined with `caiji_majors` for major details)
2. **`GetEducationExperience(resumeID uint64)`** -- Query `student_education_experience` for school name and graduation time
3. **`GetResumeSubTableCounts(resumeID uint64)`** -- Batch COUNT queries across 8 sub-tables (awards, competitions, internships, work, research, publications, practical experience, campus work)
4. **`GetAwardLevels(resumeID uint64)`** -- Query award/competition level fields for keyword scoring
5. **`GetCampusWorkPositions(resumeID uint64)`** -- Query campus work position fields for keyword scoring
6. **`GetPracticalContents(resumeID uint64)`** -- Query practical experience content for volunteer keyword scoring
7. **`GetPublicationInfo(resumeID uint64)`** -- Query publication/patent info for first-author scoring
8. **`GetAIAnalysisData(studentID uint64)`** -- Query `ai_analyses` for exam_base, area_base, base_info JSON entities
9. **`GetStudentResumeByStudentID(studentID uint64)`** -- Query `student_resume` main table for resume_id

All queries use parameterized `WHERE` clauses. Sub-table queries include `AND is_deleted = 0`.

#### 4.2.3 Service Layer (`service/career_background.go`)

The service layer orchestrates:

1. **Session extraction** -- Get current student phone/ID from session
2. **Data fetching** -- Call DAO methods to load caiji_user, resume sub-tables, AI analysis data
3. **Enum resolution** -- Map integer codes to display labels (education, political status, school tier, etc.)
4. **Region resolution** -- Convert area codes to province/city/county display names via area dictionary
5. **Scoring engine** -- Compute 5 dimension scores from raw data using the rules in Section 2.1 FR-3
6. **Response assembly** -- Build `CareerBackgroundResp` DTO with all pre-formatted display values

**Scoring engine pseudocode**:

```
func calculateRadarScores(user, subTableCounts, awards, positions, practicalContents, publications):
  dim1 = scoreEducationLevel(user.education)
       + scoreSchoolTier(user.school_tier)
       + scoreEducationType(user.education_type)

  dim2 = scorePoliticalStatus(user.political_status)
       + scorePracticalExperience(subTableCounts.practical, practicalContents)

  dim3 = scoreAwardsCompetitions(awards)
       + scoreQualifications(user.new_qualifications, user.new_language_level)
       + scoreProfessionalMatch(user)  // C3: future implementation, default 0

  dim4 = scoreInternship(subTableCounts.internship)
       + scoreWork(subTableCounts.work)
       + scoreResearch(subTableCounts.research)
       + scorePublications(publications)

  dim5 = scoreCampusWork(positions)
       + scoreYearsOfExperience(user.years_of_experience)
       + scorePracticalCount(subTableCounts.practical)
       + scoreInternWorkCombo(subTableCounts.internship, subTableCounts.work)

  return [dim1, dim2, dim3, dim4, dim5]  // each capped at 100
```

#### 4.2.4 HTTP Handler (`http/career_background.go`)

Thin handler following project convention:

```go
func GetCareerBackgroundHandler(c *gin.Context) {
    // 1. Auth check
    user, err := srv.ResumeUserVerification(c)
    if err != nil {
        c.JSON(nil, ecode.NoLogin)
        return
    }

    // 2. Call service
    data, err := srv.GetCareerBackground(user)
    if err != nil {
        log.Errorf("GetCareerBackground failed: %v", err)
        c.Error("获取就业背景失败")
        return
    }

    // 3. Respond
    c.Success("OK", data)
}
```

#### 4.2.5 Route Registration (`http/http.go`)

Add one line within the existing `resumeFrontGroup`:

```go
resumeFrontGroup.GET("/getCareerBackground", GetCareerBackgroundHandler)
```

### 4.3 Frontend Architecture

#### 4.3.1 New Files

```
frontend/src/
├── api/careerPlanning.js                       # API module
├── views/CareerPlanning/
│   ├── index.vue                               # Router-view wrapper
│   └── CareerBackground.vue                    # Main page component
├── components/CareerBackground/
│   ├── SectionCard.vue                         # Shared card (teal bar + title + slot)
│   ├── PersonBanner.vue                        # Area 1: dark gradient banner
│   ├── PersonalInfoCard.vue                    # Area 2 left: 8-item grid
│   ├── EducationSkillsCard.vue                 # Area 2 right: 6-item grid
│   ├── CareerIntentions.vue                    # Area 3: priority chips
│   ├── PreferredLocations.vue                  # Area 4: location chips
│   └── RadarAssessment.vue                     # Area 5: radar + bars + diagnosis
├── utils/careerDiagnosis.js                    # Diagnosis text + color logic
├── assets/css/careerBackground.scss            # Styles + CSS variables
├── router/index.js                             # Route additions
└── components/MainMenu.vue                     # Menu additions
```

#### 4.3.2 API Module (`api/careerPlanning.js`)

```javascript
import { get } from './request'

export const getCareerBackground = (params) =>
  get('/offcn_vip/v1/resume_front/getCareerBackground', params)
```

#### 4.3.3 Router Changes (`router/index.js`)

Add within the student `children` array (after the `resume` route block):

```javascript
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
    // Future: career-analysis, career-trends, career-exams
  ]
}
```

#### 4.3.4 MainMenu Changes (`components/MainMenu.vue`)

Add a new `<el-sub-menu index="career-planning">` block after the "简历批改" sub-menu, within the student template section. Includes icon imports for the career planning menu (normal + selected states). Initial implementation includes only "就业背景" as active child; the other 3 children (就业分析, 就业形势, 就业考试) render as disabled/placeholder items.

#### 4.3.5 CareerPlanning/index.vue (Wrapper)

Follows the exact pattern of `Resume/index.vue`:

```vue
<template>
  <div class="career-planning-page">
    <router-view />
  </div>
</template>

<script setup>
// Career Planning parent container
</script>

<style scoped>
.career-planning-page {
  padding: 0;
}
</style>
```

#### 4.3.6 CareerBackground.vue (Main Component)

Single-file component using `<script setup>`. Internal structure:

```
CareerBackground.vue
├── Template
│   ├── v-if="loading" → Skeleton screen (el-skeleton)
│   ├── v-else (with fadeIn transition)
│   │   ├── Page header (title + generate_time + export button)
│   │   ├── Section 1: Banner card
│   │   ├── Section 2: Personal info + Education/Skills (dual grid)
│   │   ├── Section 3: Employment intentions (capsule chips)
│   │   ├── Section 4: Work locations (capsule chips + sub-labels)
│   │   └── Section 5: Radar assessment
│   │       ├── Left: canvas#radarChart
│   │       └── Right: progress bars + diagnosis text
│   └── v-if="!hasAIData" → Empty state overlays on sections 3-4
├── Script
│   ├── State: loading, data, radarChart ref
│   ├── onMounted → fetchData() → initRadarChart()
│   ├── fetchData() → getCareerBackground API call
│   ├── initRadarChart() → lazy import('chart.js') → render
│   ├── getBarColor(score) → color helper
│   ├── generateDiagnosis(dimensions) → text generator
│   └── handleExport() → PDF download trigger
└── Style
    └── @import careerBackground.scss (scoped)
```

**Chart.js lazy loading pattern**:

```javascript
const initRadarChart = async () => {
  const { Chart, RadarController, RadialLinearScale, PointElement,
          LineElement, Filler } = await import('chart.js')
  Chart.register(RadarController, RadialLinearScale, PointElement,
                 LineElement, Filler)
  // ... create chart instance
}
```

### 4.4 Data Flow

```
┌─────────────────────────────────────────────────────────────────────┐
│  FRONTEND                                                           │
│                                                                     │
│  CareerBackground.vue                                               │
│    │ onMounted()                                                    │
│    ├─ 1. Show skeleton                                              │
│    ├─ 2. Call getCareerBackground()                                 │
│    │     └─ GET /offcn_vip/v1/resume_front/getCareerBackground     │
│    │        (auto-signed by request.js interceptor)                 │
│    │                                                                │
│    │  ┌─────────────────────────────────────────────────────────┐   │
│    │  │ BACKEND (study_plan service)                            │   │
│    │  │                                                         │   │
│    │  │ HTTP Handler                                            │   │
│    │  │   └─ GetCareerBackgroundHandler                         │   │
│    │  │       ├─ Verify session (OFFCNSESSID cookie)            │   │
│    │  │       └─ Call srv.GetCareerBackground(user)             │   │
│    │  │                                                         │   │
│    │  │ Service Layer                                           │   │
│    │  │   ├─ 1. dao.GetCaijiUserByPhone(phone)  ──── e-commerce│   │
│    │  │   ├─ 2. dao.GetStudentResumeByStudentID() ── offcn_vip │   │
│    │  │   ├─ 3. dao.GetEducationExperience()      ── offcn_vip │   │
│    │  │   ├─ 4. dao.GetResumeSubTableCounts()     ── offcn_vip │   │
│    │  │   ├─ 5. dao.GetAwardLevels() + etc.       ── offcn_vip │   │
│    │  │   ├─ 6. dao.GetAIAnalysisData()           ── offcn_vip │   │
│    │  │   ├─ 7. resolveEnums(caiji_user fields)                │   │
│    │  │   ├─ 8. resolveRegions(area codes)                     │   │
│    │  │   ├─ 9. calculateRadarScores(...)                      │   │
│    │  │   └─ 10. assemble CareerBackgroundResp                 │   │
│    │  │                                                         │   │
│    │  │ Response: { code: 0, data: CareerBackgroundResp }      │   │
│    │  └─────────────────────────────────────────────────────────┘   │
│    │                                                                │
│    ├─ 3. Receive response, set data                                 │
│    ├─ 4. Hide skeleton, fadeIn content (0.3s)                       │
│    ├─ 5. Lazy-load Chart.js, render radar                           │
│    ├─ 6. Compute progress bar colors (getBarColor)                  │
│    └─ 7. Generate diagnosis text (generateDiagnosis)                │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 5. Implementation Phases

### Phase 1: Backend Foundation (Estimated: 2 days)

1. **model/careerBackground.go** -- Define all response DTOs
2. **dao/careerBackground.go** -- Implement cross-DB queries
   - Start with caiji_user query + enum mappings
   - Add resume sub-table count queries
   - Add AI analysis data query
3. **service/careerBackground.go** -- Implement data aggregation
   - Enum resolution (education, political status, school tier, etc.)
   - Region code resolution
   - Scoring engine (5 dimensions, all sub-indicators)
   - Response assembly
4. **http/careerBackground.go** -- Thin handler
5. **http/http.go** -- Register route

**Verification**: API returns correct JSON for a test student; scoring matches manual calculation.

### Phase 2: Frontend Shell + Routing (Estimated: 1 day)

1. **router/index.js** -- Add career-planning routes
2. **components/MainMenu.vue** -- Add "就业规划" menu with sub-items
3. **views/CareerPlanning/index.vue** -- Router-view wrapper
4. **api/careerPlanning.js** -- API function
5. **CareerBackground.vue** -- Skeleton screen + API call wiring (no styling yet)

**Verification**: Navigation works; clicking "就业背景" loads the page and fires the API call.

### Phase 3: Frontend UI Implementation (Estimated: 2-3 days)

1. **assets/css/careerBackground.scss** -- CSS variables, card styles, grid layouts, responsive breakpoints
2. **CareerBackground.vue** -- Implement all 5 card areas:
   - Banner (dark gradient, avatar, name, tags)
   - Personal info + Education/Skills (dual-column grid, colored tags)
   - Employment intentions (capsule chips with priority colors)
   - Work locations (capsule chips with city sub-labels)
   - Radar section (progress bars + diagnosis text)
3. State handling: empty states, null value display, `has_ai_data` conditional rendering

**Verification**: All 5 card areas render correctly with real API data; responsive breakpoints work.

### Phase 4: Radar Chart + Polish (Estimated: 1 day)

1. Chart.js integration (lazy loaded, radar type configuration)
2. Dual-layer rendering (dashed reference line + solid score area)
3. Progress bar color logic
4. Diagnosis text generation
5. Loading skeleton -> fadeIn transition
6. Responsive radar (left-right to top-bottom at < 800px)

**Verification**: Radar chart renders correctly; progress bars match score colors; diagnosis text is accurate.

### Phase 5: Export + Edge Cases (Estimated: 1 day)

1. Export report button -> PDF download API call
2. Edge case testing: all 5 page states
3. Empty data handling across all fields
4. Cross-browser testing

**Verification**: All 5 states render correctly; PDF downloads; no console errors on edge cases.

---

## 6. Design Documents

- [Architecture](./architecture.md) — API design, backend layers, frontend components, data flow, scoring engine
- [BDD Specifications](./bdd-specs.md) — Behavior scenarios and testing strategy (17 feature groups)
- [Best Practices](./best-practices.md) — Chart.js, skeleton loading, multi-DB queries, accessibility, performance

### Reference Documentation

| Document | Purpose | Path |
|----------|---------|------|
| PRD | Product requirements, UI specs, scoring rules | `docs/就业背景_PRD_V1.0.md` |
| UI Assets | Prototype screenshots for each card area | `docs/assets/prototype/career-background/` |
| Project CLAUDE.md | Global conventions, API contract, role system | `CLAUDE.md` |
| Frontend CLAUDE.md | Frontend coding standards, component patterns | `frontend/CLAUDE.md` |
| Backend CLAUDE.md | Backend layered architecture, DAO/HTTP patterns | `backend/CLAUDE.md` |

---

## 7. Risks & Mitigations

### R1: Cross-Database Query Performance

**Risk**: The single API endpoint queries across 2 databases and 10+ tables, potentially causing latency.

**Mitigation**:
- DAO queries are independent and can be executed concurrently using Go goroutines + `sync.WaitGroup`
- caiji_user query is indexed by phone; resume sub-table queries are indexed by resume_id
- If latency exceeds 500ms, add Redis caching (TTL 5 min) keyed by student phone -- cache invalidated on resume edit

### R2: Scoring Engine Accuracy

**Risk**: Complex scoring rules across 15+ sub-indicators may have edge cases leading to incorrect scores.

**Mitigation**:
- Unit tests for each scoring function with boundary values (0, max, just-above-threshold, just-below-threshold)
- Integration test with a known student record and manually calculated expected scores
- Scoring functions are pure (no side effects), making them straightforward to test

### R3: C3 Professional Match Score (专业匹配度) Dependency

**Risk**: Sub-indicator C3 requires "专业匹配岗位数 / 总匹配岗位数" from the job matching system which may not yet be available.

**Mitigation**:
- Default C3 to 0 in initial implementation
- Add a `// TODO: C3 integration with job matching system` comment
- Dimension 3 (专业素养) will max at 65 initially; PRD allows this as a known limitation

### R4: AI Analysis Data Availability

**Risk**: The `ai_analyses` table may not have data for all students (depends on teacher uploading interview transcript + AI processing completing).

**Mitigation**:
- `has_ai_data` boolean in response drives frontend conditional rendering
- Employment intentions and work locations show graceful empty state ("暂无数据，请先完成职业测评")
- All A/B sourced fields render independently of D source

### R5: Chart.js Bundle Size Impact

**Risk**: Adding Chart.js increases the frontend bundle even with lazy loading.

**Mitigation**:
- Use tree-shaking: import only `RadarController`, `RadialLinearScale`, `PointElement`, `LineElement`, `Filler` -- not the full library
- Lazy load via dynamic `import()` so it is a separate chunk, not in the main bundle
- Expected additional chunk: ~25KB gzipped (radar-only imports)

### R6: Menu Icon Assets

**Risk**: New "就业规划" menu section requires normal + selected state icon images that do not exist yet.

**Mitigation**:
- Request icon assets from the design team early in Phase 2
- Use placeholder icons (e.g., reuse existing menu icons) during development
- Icons are purely presentational and can be swapped without code changes

### R7: Session-Based Auth Across Databases

**Risk**: The session contains the student's identity from the offcn_vip system, but caiji_user is in the e-commerce database linked by phone number. Phone number mismatch or missing record could cause failures.

**Mitigation**:
- Service layer performs explicit null check after caiji_user query
- If caiji_user not found, return partial response with A-source fields showing `—`
- Log warning for monitoring: "caiji_user not found for phone: {masked_phone}"

---

## Appendix A: Enum Reference (Quick Lookup)

| Enum | Values Used |
|------|-------------|
| education | 2=大专, 3=本科, 5=硕士, 7=博士 |
| political_status | 1=群众, 2=共青团员, 3=中共预备党员, 4=中共党员, 5=其他 |
| education_type | 1=全日制, 2=非全日制 |
| school_tier | 1=985, 2=211, 3=双一流, 4=普通高校 |
| years_of_experience | 1=无, 2=一年, 3=两年, ..., 12=十年以上 |
| graduate_type | 4=2025应届, 5=2026应届, 6=2027应届, 7=2028应届 |
| source | 1=全流程学员, 2=直通卡学员 |
| gender | 1=男, 2=女 |

## Appendix B: Tag Color Mapping

| Field | Value | Tag Type | Visual |
|-------|-------|----------|--------|
| Political status | 群众, 共青团员 | warning | Orange bg #FEF5E7, text #F5A623 |
| Political status | 中共预备党员, 中共党员 | success | Green bg #E8F8F5, text #36B5A0 |
| Language level | Any valid level | success | Green bg, green text |
| Qualifications | "无" / empty | danger | Red bg #FDEDEE, text #E74C3C |
| Qualifications | Valid certificates | success | Green bg, green text |
