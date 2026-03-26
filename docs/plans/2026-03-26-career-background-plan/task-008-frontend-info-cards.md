# Task 008: Frontend PersonalInfoCard and EducationSkillsCard

**depends-on**: ["006"]
**files**:
- `frontend/src/components/CareerBackground/SectionCard.vue` (new)
- `frontend/src/components/CareerBackground/PersonalInfoCard.vue` (new)
- `frontend/src/components/CareerBackground/EducationSkillsCard.vue` (new)

## What to Do

### SectionCard.vue (shared wrapper)
- Props: `title` string
- Renders: white card with border-radius 10px, 1px #EEE border
- Title bar: 3px×16px teal indicator + 14px/700 title
- Default slot for card content

### PersonalInfoCard.vue
- Props: `data` (CareerPersonalInfo)
- 2-column grid layout (grid-template-columns: 1fr 1fr)
- 8 fields: gender, birthdate, ethnicity, political_status (TagField), household_registration, residence, place_of_origin, graduation_time
- Label: 13px/#888, min-width 70px
- Value: 13px/500
- TagField rendering: orange tag for 群众/团员, green for 预备/党员
- Empty values → display "—" (em dash)
- Null tag fields → no tag component rendered

### EducationSkillsCard.vue
- Props: `data` (CareerEducationSkills)
- Same grid layout as PersonalInfoCard
- 6 fields: education, school_tier, major_category, language_level (TagField), qualifications (MultiTagField), years_of_experience
- Green tag for language level, green/red for qualifications
- "无" qualifications → red tag

## BDD Scenarios

```gherkin
Scenario: Personal info card renders 8 fields
  Given gender=1 → "男", birthdate="2002-05-15", political_status="群众" (orange tag)
  Then all 8 fields display with correct labels and values

Scenario: Missing non-required fields show em dash
  Given birthdate is null
  Then "出生日期" displays "—"

Scenario: Empty tag-type fields do not render tags
  Given political_status is null
  Then "政治面貌" displays "—" with no tag component

Scenario: Education & skills renders qualifications as red tag
  Given qualifications labels=["无"], tag_color="red"
  Then "资格证书" displays "无" as a red tag
```

## Verification
- Both cards render with mock data in dual-column layout
- Tag colors correct per PRD specs
- Empty/null handling works
