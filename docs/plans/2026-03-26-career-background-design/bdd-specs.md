# BDD Specifications: Career Background (就业背景)

> Feature: Career Background Page
> As a student user of the employment service platform
> I want to view my structured career background profile
> So that I can understand my employment competitiveness at a glance

---

## 1. Normal Page Load

### Scenario: Complete data renders all 5 sections

```gherkin
Feature: Career Background Page Load

  Background:
    Given the student "王雯婧" is logged in with phone "19900008781"
    And caiji_user record exists in e-commerce database for phone "19900008781"
    And student_resume with sub-tables exists in offcn_vip database
    And AI-generated JSON (exam_base, area_base, base_info) is available

  Scenario: Full page renders with all data sources available
    When I navigate to "就业规划 > 就业背景"
    Then the sidebar item "就业背景" shows active state with teal left border and #E8F8F5 background
    And the page-header displays "就业规划 · 就业背景"
    And the page-header right side shows generation date in "yyyy-MM-dd" format
    And the "导出报告" button is visible next to the generation date
    And all 5 card sections render in order:
      | # | Section          |
      | 1 | 个人资料横幅      |
      | 2 | 个人信息 + 学历与技能 |
      | 3 | 就业意向          |
      | 4 | 意向求职地         |
      | 5 | 测评指标雷达图      |
```

### Scenario: Skeleton loading with fade-in transition

```gherkin
  Scenario: Page shows skeleton then fades in content
    When I navigate to "就业规划 > 就业背景"
    Then the content area displays skeleton placeholder blocks for all card regions
    When the API request completes successfully
    Then the skeleton is replaced with real content
    And the transition uses a 0.3s fadeIn animation
```

---

## 2. Personal Banner (个人资料横幅)

```gherkin
Feature: Personal Banner Card

  Scenario: Banner renders student identity
    Given caiji_user has name "王雯婧", education "本科", graduate_type 5, source 1
    And student_education_experience has school "北华航天工业学院"
    And caiji_majors maps new_major to "微电子科学与工程(080704)"
    When the banner card renders
    Then the avatar circle displays "王" as the first character of the name
    And the name "王雯婧" displays at 20px/800 weight in white
    And the subtitle reads "北华航天工业学院 · 微电子科学与工程(080704) · 本科"
    And a teal capsule tag shows "2026年应届毕业生"
    And a white translucent capsule tag shows "全流程服务中"

  Scenario: Banner with direct-card student
    Given caiji_user has source 2
    When the banner card renders
    Then the second capsule tag shows "直通卡服务中"
```

---

## 3. Personal Info + Education & Skills (个人信息 + 学历与技能)

```gherkin
Feature: Dual-Column Info Cards

  Scenario: Personal info card renders 8 fields
    Given caiji_user has:
      | field               | value   | display          |
      | gender              | 1       | 男                |
      | birthdate           | 2002-05-15 | 2002-05-15    |
      | ethnicity           | 1       | 汉族              |
      | political_status    | 1       | 群众 (orange tag)  |
      | household_registration | 130100 | 河北省石家庄市    |
      | residence           | 130100  | 河北省石家庄市     |
      | place_of_origin     | 130100  | 河北省石家庄市     |
    And student_education_experience.end_time is "2026年06月"
    When the personal info card renders
    Then all 8 fields display with correct labels and values
    And "群众" renders as an orange tag (#FEF5E7 background, #F5A623 text)

  Scenario: Education & skills card renders 6 fields
    Given caiji_user has education 3, education_type 1, school_tier 4
    And caiji_user.new_language_level indicates CET-4
    And AI base_info contains language score 452
    And caiji_user.new_qualifications is empty
    When the education & skills card renders
    Then "学历" displays "本科 · 全日制"
    And "学校层级" displays "普通高校"
    And "外语等级" displays "CET-4 452分" as a green tag (#E8F8F5 background, #36B5A0 text)
    And "资格证书" displays "无" as a red tag (#FDEDEE background, #E74C3C text)

  Scenario: Tag rendering for political status
    Given caiji_user.political_status is 4 (中共党员)
    When the personal info card renders
    Then "中共党员" renders as a green tag (#E8F8F5 background, #36B5A0 text)

  Scenario: Tag rendering for qualifications with certificates
    Given caiji_user.new_qualifications contains ["教师资格证", "普通话二甲"]
    When the education & skills card renders
    Then each certificate name renders as a green tag
```

---

## 4. Empty / Null Field Handling

```gherkin
Feature: Empty Value Display

  Scenario: Missing non-required fields show em dash
    Given caiji_user.birthdate is null
    And caiji_user.ethnicity is null
    When the personal info card renders
    Then "出生日期" value displays "—"
    And "民族" value displays "—"

  Scenario: Empty tag-type fields do not render tags
    Given caiji_user.political_status is null
    And caiji_user.new_qualifications is null
    When the info cards render
    Then "政治面貌" value displays "—" with no tag component
    And "资格证书" value displays "—" with no tag component
```

---

## 5. AI Data Not Generated (状态2)

```gherkin
Feature: AI Data Not Ready State

  Scenario: Employment intentions show placeholder when AI data missing
    Given caiji_user record exists (data source A available)
    And student_resume record exists (data source B available)
    But AI-generated JSON (data source D) is not available
    When the career background page loads
    Then the 就业意向 card shows empty state with text "暂无数据，请先完成职业测评"
    And the 意向求职地 card shows empty state with text "暂无数据，请先完成职业测评"
    And 个人信息 and 学历与技能 cards render normally from source A/B
    And "外语等级" displays the level only (e.g., "CET-4") without a score
```

---

## 6. Resume Not Filled (状态3)

```gherkin
Feature: Resume Empty State

  Scenario: Radar chart renders with zero scores for resume-dependent indicators
    Given caiji_user record exists
    But student_resume has no records or all sub-tables are empty
    When the scoring engine calculates dimensions
    Then sub-indicators from resume sub-tables score 0:
      | Sub-indicator | Score |
      | B2 社会实践   | 0     |
      | C1 奖励竞赛   | 0     |
      | D1 实习经历   | 0     |
      | D2 工作经历   | 0     |
      | D3 科研项目   | 0     |
      | D4 论著专利   | 0     |
      | E1 干部经历   | 0     |
      | E3 社会实践   | 0     |
      | E4 实习工作综合 | 0    |
    And the radar chart renders with low scores
    And the diagnosis text adapts to the low-score scenario
```

---

## 7. Incomplete Student Info (状态4)

```gherkin
Feature: Incomplete Student Info State

  Scenario: Partial caiji_user data renders available fields
    Given caiji_user has name, phone, education populated
    But gender, birthdate, ethnicity, political_status are null
    When the career background page loads
    Then the banner renders with available name, school, major, education
    And null fields in personal info card display "—"
    And null tag-type fields render no tag component
    And the scoring engine uses null fields as 0 for affected sub-indicators
```

---

## 8. Employment Intentions (就业意向)

```gherkin
Feature: Employment Intentions Chips

  Scenario: Three intentions render with correct priority styling
    Given AI exam_base contains 3 grouped intentions:
      | Priority | Text                        |
      | 1        | 央企招聘、地方国企招聘         |
      | 2        | 地方公务员、国家公务员         |
      | 3        | 事业单位                     |
    When the 就业意向 card renders
    Then 3 capsule chips display horizontally with flex-wrap
    And the first chip has teal background (#E8F8F5), teal border, teal text, and a teal circle "1"
    And the second chip has gray background (#f8f9fa), gray border, dark text, and a blue circle (#5B9BD5) "2"
    And the third chip has gray background (#f8f9fa), gray border, dark text, and an orange circle (#F5A623) "3"

  Scenario: Single intention renders only one chip
    Given AI exam_base contains 1 intention
    When the 就业意向 card renders
    Then only 1 chip displays with teal primary styling

  Scenario: Multi-value intention displays in a single chip
    Given the first intention text is "央企招聘、地方国企招聘"
    When the chip renders
    Then the full text "央企招聘、地方国企招聘" appears in a single chip, not split
```

---

## 9. Preferred Work Locations (意向求职地)

```gherkin
Feature: Work Location Chips

  Scenario: Locations render with city sub-tags
    Given AI area_base contains:
      | Priority | Province | Cities                           |
      | 1        | 北京     | (none)                           |
      | 2        | 河北     | 石家庄, 廊坊, 邢台                |
      | 3        | 江苏     | 首选苏州 · 南京，其他城市亦可       |
    When the 意向求职地 card renders
    Then the first chip shows "北京" with no sub-tag
    And the second chip shows "河北" with sub-tag "石家庄 · 廊坊 · 邢台" (11px, #888)
    And the third chip shows "江苏" with sub-tag "首选苏州 · 南京，其他城市亦可"
    And chip priority colors match the 就业意向 pattern (teal, blue, orange)
```

---

## 10. Scoring Calculation Correctness

```gherkin
Feature: Five-Dimension Scoring Engine

  Scenario Outline: Dimension 1 - Academic Background (院校背景素养, max 100)
    Given caiji_user.education is <education>
    And caiji_user.school_tier is <school_tier>
    And caiji_user.education_type is <edu_type>
    When the scoring engine calculates dimension 1
    Then A1 (学历层次) scores <a1>
    And A2 (院校实力) scores <a2>
    And A3 (学历性质) scores <a3>
    And the dimension total is <total>

    Examples:
      | education | school_tier | edu_type | a1 | a2 | a3 | total |
      | 7         | 1           | 1        | 40 | 40 | 20 | 100   |
      | 3         | 4           | 1        | 24 | 12 | 20 | 56    |
      | 2         | 4           | 2        | 8  | 12 | 10 | 30    |
      | 5         | 2           | 1        | 32 | 32 | 20 | 84    |

  Scenario: Dimension 2 - Political Literacy (政治素养, max 100)
    Given caiji_user.political_status is 4 (中共党员, score 60)
    And student_practical_experience has 3 records
    And 1 record's practice_content contains "志愿服务"
    When the scoring engine calculates dimension 2
    Then B1 (政治身份) scores 60
    And B2 (社会实践) = min(3*8 + 1*10, 40) = 34
    And the dimension total is 94

  Scenario: B2 social practice score capping
    Given student_practical_experience has 6 records
    And 2 records contain volunteer keywords
    When calculating B2
    Then raw score = 6*8 + 2*10 = 68
    And capped score = 40 (max for B2)

  Scenario: Dimension 3 - Professional Literacy (专业素养, max 100)
    Given student_award_situation has 1 national-level award (国家+12)
    And student_campus_competition_experience has 1 provincial competition (省+10)
    And caiji_user.new_qualifications contains 2 professional certificates (2*10=20)
    And caiji_user.new_language_level includes CET-6 (+5)
    And professional match ratio is 0.6
    When the scoring engine calculates dimension 3
    Then C1 = min(12+10, 35) = 22
    And C2 = min(20+5, 30) = 25
    And C3 = round(0.6 * 35) = 21
    And the dimension total is 68

  Scenario: Dimension 4 - Practical Literacy (实践素养, max 100)
    Given student_internship_experience has 3 records (each >=1 month)
    And student_work_experience has 2 records
    And student_research_project_experience has 1 record
    And student_publication_patent_experience has 1 first-author record
    When the scoring engine calculates dimension 4
    Then D1 = min(3*12, 35) = 35
    And D2 = min(2*8, 15) = 15
    And D3 = min(1*8, 25) = 8
    And D4 = min(15, 25) = 15
    And the dimension total is 73

  Scenario: Dimension 5 - Career Literacy (职业素养, max 100)
    Given student_campus_work_experience.work_position contains "部长"
    And caiji_user.years_of_experience is 3 (两年, mapped to 2 years)
    And student_practical_experience has 2 records
    And student_internship_experience has 1 record and student_work_experience has 1 record
    When the scoring engine calculates dimension 5
    Then E1 (干部经历) = 30 (部长 matches top tier)
    And E2 (工作年限) = min(2*10, 30) = 20
    And E3 (社会实践) = min(2*5, 20) = 10
    And E4 (实习工作综合) = 10 + 10 = 20
    And the dimension total is 80

  Scenario: Keyword matching in text fields
    Given student_campus_work_experience.work_position is "学生会主席"
    When matching leadership keywords
    Then "主席" does not match "部长/主任" tier
    And "主席" does not match "副部长" tier
    But the system should match the highest applicable keyword tier

  Scenario: Volunteer keyword detection in social practice
    Given a student_practical_experience record with practice_content:
      """
      参加了学校组织的暑期三下乡社会实践活动
      """
    When scanning for volunteer keywords
    Then "三下乡" is detected as a matching keyword
    And an additional 10 points are added for this record

  Scenario: Score capping prevents exceeding sub-indicator max
    Given student_internship_experience has 5 records (5*12=60)
    When calculating D1 (max 35)
    Then D1 = 35, not 60
```

---

## 11. Radar Chart Rendering

```gherkin
Feature: Chart.js Radar Chart

  Scenario: Radar chart renders with dual layers
    Given the scoring engine returns:
      | Dimension    | Score |
      | 院校背景素养  | 45    |
      | 政治素养     | 10    |
      | 专业素养     | 30    |
      | 实践素养     | 12    |
      | 职业素养     | 55    |
    When the radar chart renders
    Then a Chart.js radar chart displays with type "radar"
    And the outer layer is a dashed line (borderDash [4,4]) at score 100 with rgba(54,181,160,0.2)
    And the inner layer is a solid line at actual scores with fill rgba(54,181,160,0.15) and stroke #36B5A0 2.5px
    And 5 vertex points display as white circles with teal border (radius 4.5)
    And 5 axis labels show dimension names (12px, 700 weight, #444)
    And ticks are hidden (ticks.display: false)
    And tooltips are disabled (tooltip.enabled: false)
    And the chart max width is 340px, centered in its container

  Scenario: Radar chart with all zeros
    Given all 5 dimension scores are 0
    When the radar chart renders
    Then the inner polygon collapses to the center point
    And the outer reference layer still displays at full size
    And all 5 labels remain visible
```

---

## 12. Progress Bar Colors

```gherkin
Feature: Progress Bar Color Logic

  Scenario Outline: Bar color matches score threshold
    Given dimension "<dimension>" has score <score>
    When the progress bar renders
    Then the bar fill width is "<score>%"
    And the bar color is "<color>"
    And the dimension dot color matches the bar color

    Examples:
      | dimension    | score | color   |
      | 院校背景素养  | 45    | #36B5A0 |
      | 政治素养     | 10    | #E74C3C |
      | 专业素养     | 30    | #F5A623 |
      | 实践素养     | 12    | #E74C3C |
      | 职业素养     | 55    | #36B5A0 |

  Scenario: Boundary values for progress bar colors
    Given dimension scores are [50, 49, 30, 29, 0, 100]
    When progress bars render
    Then score 50 renders teal (#36B5A0)
    And score 49 renders orange (#F5A623)
    And score 30 renders orange (#F5A623)
    And score 29 renders red (#E74C3C)
    And score 0 renders red (#E74C3C) with 0% width
    And score 100 renders teal (#36B5A0) with 100% width
```

---

## 13. Diagnosis Text Generation

```gherkin
Feature: Auto-Generated Diagnosis Text

  Scenario: Diagnosis reflects top strengths and bottom weaknesses
    Given dimension scores sorted descending are:
      | Rank | Dimension   | Score |
      | 1    | 职业素养     | 55    |
      | 2    | 院校背景素养 | 45    |
      | 3    | 专业素养     | 30    |
      | 4    | 实践素养     | 12    |
      | 5    | 政治素养     | 10    |
    When the diagnosis text generates
    Then the text reads:
      """
      职业素养和院校背景素养具备一定基础，实践素养与政治素养为核心短板，专业素养有提升空间。建议提升政治面貌相关积累。
      """
    And the advice maps to the lowest dimension (政治素养 → "提升政治面貌相关积累")

  Scenario: Diagnosis with different lowest dimension
    Given the lowest scoring dimension is "实践素养"
    When the diagnosis text generates
    Then the advice portion reads "建议优先补充实习经历"

  Scenario: Diagnosis advice mapping completeness
    Then each dimension maps to specific advice:
      | Dimension   | Advice                    |
      | 实践素养     | 优先补充实习经历            |
      | 政治素养     | 提升政治面貌相关积累         |
      | 专业素养     | 加强专业课和证书            |
      | 院校背景素养 | 通过实习和证书弥补           |
      | 职业素养     | 加强沟通和团队训练           |
```

---

## 14. Responsive Layout Changes

```gherkin
Feature: Responsive Breakpoints

  Scenario: Full layout at >= 1100px
    Given viewport width is 1200px
    Then the sidebar is visible at 220px width
    And 个人信息 and 学历与技能 display side by side (grid 1fr 1fr)
    And the radar chart section uses left-right layout (grid 1.2fr 1fr)

  Scenario: Medium layout at 800-1100px
    Given viewport width is 950px
    Then the sidebar remains visible
    And 个人信息 and 学历与技能 stack vertically (single column)
    And the radar chart section maintains left-right layout

  Scenario: Small layout at < 800px
    Given viewport width is 600px
    Then the sidebar is hidden
    And all cards display in single column
    And the radar chart section changes to top-bottom stacking (chart above, progress bars below)
```

---

## 15. Export Report Flow

```gherkin
Feature: Export Report as PDF

  Scenario: Successful PDF export
    Given the career background page has loaded with data
    When I click the "导出报告" button
    Then a GET request is sent to "/api/v1/career/export/{phone}"
    And a PDF file downloads to the user's device
    And the button shows a brief loading state during the download

  Scenario: Export fails gracefully
    Given the export API returns an error
    When I click the "导出报告" button
    Then an error message displays via ElMessage.error
    And the button returns to its default state

  Scenario: Export button styling
    Then the button uses teal gradient background with white text
    And on hover, the button shifts up 1px with a box-shadow
    And the button has border-radius 20px and padding 8px 20px
```

---

## 16. Backend API Contract

```gherkin
Feature: Career Background API

  Scenario: API returns aggregated data with correct structure
    Given student phone is "19900008781"
    When GET /offcn_vip/v1/resume_front/career-background/info?phone=19900008781 is called
    Then response code is 0
    And response data contains:
      | Key              | Type   | Description                    |
      | banner           | object | name, school, major, tags      |
      | personal_info    | object | 8 personal info fields         |
      | education_skills | object | 6 education & skill fields     |
      | intentions       | array  | up to 3 employment intentions  |
      | locations        | array  | up to 3 preferred locations    |
      | radar            | object | 5 dimension scores + diagnosis |
      | generated_at     | string | yyyy-MM-dd generation date     |

  Scenario: API handles cross-database query
    When the API processes the request
    Then it queries caiji_user from e-commerce database
    And it queries student_resume + sub-tables from offcn_vip database
    And it queries AI-generated JSON from the appropriate source
    And all queries complete within a single API response

  Scenario: API returns partial data when AI source unavailable
    Given AI-generated JSON does not exist for this student
    When the API is called
    Then response code is 0
    And intentions array is empty
    And locations array is empty
    And education_skills.language_score is null
    And all other fields from source A and B populate normally
```

---

## 17. Edge Cases

```gherkin
Feature: Edge Cases

  Scenario: Student with single-character name
    Given caiji_user.name is "李"
    When the banner renders
    Then the avatar displays "李"
    And the name displays "李"

  Scenario: Student with no education experience records
    Given student_education_experience has 0 records
    When the banner renders
    Then the subtitle school portion displays "—"
    And 毕业时间 in personal info displays "—"

  Scenario: All five dimensions score exactly 50
    Given each dimension scores exactly 50
    When progress bars render
    Then all 5 bars display in teal (#36B5A0)
    When the diagnosis generates
    Then the top2/bottom2 selection handles tied scores deterministically (by original array order)

  Scenario: Student has maximum data in all sub-tables
    Given every resume sub-table has 10+ records
    When the scoring engine runs
    Then no sub-indicator exceeds its defined maximum
    And no dimension total exceeds 100
```
