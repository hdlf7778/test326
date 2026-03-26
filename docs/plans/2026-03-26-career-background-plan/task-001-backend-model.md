# Task 001: Backend Model Layer

**depends-on**: []
**files**: `backend/app/micro/study_plan/model/career_background.go`

## What to Do

Create response DTO structs and enum mapping maps in a new model file. No database tables — read-only DTOs for the API response.

### Structs to Define
- `CareerBackgroundResp` — top-level response with all sections
- `CareerBanner` — name, avatar_char, school, major_name, major_code, education_label, graduate_type_label, source_label
- `TagField` — label + tag_color (orange/green/red)
- `MultiTagField` — labels[] + tag_color
- `CareerPersonalInfo` — 8 fields (gender, birthdate, ethnicity, political_status as TagField, household_registration, residence, place_of_origin, graduation_time)
- `CareerEducationSkills` — 6 fields (education, school_tier, major_category, language_level as TagField, qualifications as MultiTagField, years_of_experience)
- `CareerIntention` — priority + text
- `PreferredLocation` — priority + province + cities
- `RadarDimension` — key + name + score + detail map[string]int
- `CareerRadar` — dimensions []RadarDimension
- `ResumeSubCounts` — 8 int fields for batch COUNT query results

### Enum Maps to Define
- `educationMap`: 2→大专, 3→本科, 5→硕士, 7→博士
- `politicalStatusMap`: 1→群众, 2→共青团员, 3→中共预备党员, 4→中共党员, 5→其他
- `educationTypeMap`: 1→全日制, 2→非全日制
- `schoolTierMap`: 1→985, 2→211, 3→双一流, 4→普通高校, 5→QS前100, 6→QS前200, 7→QS前300, 8→QS300外
- `yearsOfExperienceMap`: 1→无, 2→一年, 3→两年, ... 12→十年以上
- `graduateTypeMap`: 1→应届, 4→2025应届, 5→2026应届, 6→2027应届, 7→2028应届
- `sourceMap`: 1→全流程服务中, 2→直通卡服务中
- `genderMap`: 1→男, 2→女

### Political status tag color mapping
- 群众/团员 → "orange"
- 预备/党员 → "green"

## Verification
- File compiles: `cd backend && go build ./app/micro/study_plan/model/...`
- All structs have proper gorm/json tags
- All enum maps are exported functions or package-level vars
