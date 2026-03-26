# Task 011: Frontend Diagnosis Text, Progress Bars, and Styles

**depends-on**: ["010"]
**files**:
- `frontend/src/utils/careerDiagnosis.js` (new)
- `frontend/src/assets/css/careerBackground.scss` (new)
- `frontend/src/components/CareerBackground/RadarAssessment.vue` (modify — add right side)

## What to Do

### careerDiagnosis.js
Export two functions:
1. `getBarColor(score)` — returns CSS color string:
   - score >= 50 → '#36B5A0' (teal)
   - score >= 30 → '#F5A623' (orange)
   - else → '#E74C3C' (red)

2. `generateDiagnosis(dimensions)` — returns diagnosis string:
   - Sort dimensions by score descending
   - top2 = first 2 names, bottom2 = last 2 names, mid = 3rd name
   - Advice map: 实践素养→优先补充实习经历, 政治素养→提升政治面貌相关积累, etc.
   - Return template string per PRD section 7.6

### RadarAssessment.vue — Right Side
Add to the right column:
- 5 progress bar rows (flex-direction column, gap 10px)
- Each row: 8x8 color dot + dimension name (12px/600/min-width 80px) + progress bar (6px height, rounded 3px)
- Bar fill width = score%, color from getBarColor()
- Below bars: diagnosis text box (margin-top 14px, padding 10px 14px, bg #FAFAFA, border 1px #EEE, rounded 6px, 12px/#888)
- Bold prefix "综合诊断：" (#333)

### careerBackground.scss
Define all CSS variables from PRD section 6.1:
- --teal, --teal-dark, --teal-light, --teal-gradient, --header-bg
- --text, --text-secondary, --text-light, --border, --bg, --card
- --danger, --warning, --info
- All component styles per PRD section 6.2 specs

## BDD Scenarios

```gherkin
Scenario: Progress bar colors at boundaries
  Given scores [50, 49, 30, 29, 0, 100]
  Then 50→teal, 49→orange, 30→orange, 29→red, 0→red(0%), 100→teal(100%)

Scenario: Diagnosis reflects strengths and weaknesses
  Given scores sorted: 职业55, 院校45, 专业30, 实践12, 政治10
  Then text: "职业素养和院校背景素养具备一定基础，实践素养与政治素养为核心短板，专业素养有提升空间。建议提升政治面貌相关积累。"
```

## Verification
- Progress bars render with correct colors
- Diagnosis text generates correctly
- All styles match PRD color/size specs
