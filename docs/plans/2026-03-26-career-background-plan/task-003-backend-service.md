# Task 003: Backend Service Layer

**depends-on**: ["002"]
**files**: `backend/app/micro/study_plan/service/career_background.go`

## What to Do

Create the main `GetCareerBackground(phone string) (*model.CareerBackgroundResp, error)` method plus private helpers.

### Main Method Orchestration
1. Fetch caiji_user by phone → if not found, return error
2. Get student resume by student_id → if not found, set resumeID=0
3. Get education experiences → extract school name + graduation time (highest education)
4. Get resume sub-table counts (if resumeID > 0)
5. Get keyword data: award levels, competition levels, campus work positions, practical contents, publication infos
6. Get latest AI analysis by student_id → may be nil
7. Call assembly helpers → build response DTO

### Assembly Helpers
- `assembleBanner(user, eduRecords, majorInfo)` → CareerBanner
- `assemblePersonalInfo(user, areaResolver, eduRecords)` → CareerPersonalInfo
- `assembleEducationSkills(user, majorInfo, aiAnalysis)` → CareerEducationSkills
- `parseCareerIntentions(examBase string)` → []CareerIntention (parse AI JSON)
- `parsePreferredLocations(areaBase string)` → []PreferredLocation (parse AI JSON)
- `computeRadarScores(user, counts, awards, competitions, positions, contents, publications)` → CareerRadar

### Scoring Engine (private functions)
Implement all 5 dimensions with sub-indicators per architecture.md section 5:
- `capScore(score, max int) int`
- `calcAcademicScore(education, schoolTier, educationType)` → A1+A2+A3
- `calcPoliticalScore(politicalStatus, practicalContents)` → B1+B2
- `calcProfessionalScore(awardLevels, competitionLevels, qualifications, languageLevel)` → C1+C2+C3(0)
- `calcPracticalScore(counts, publicationInfos)` → D1+D2+D3+D4
- `calcCareerScore(positions, yearsOfExperience, counts)` → E1+E2+E3+E4

### Error Handling
- caiji_user not found → return error
- resume not found → zero scores for all B-source sub-indicators
- AI analysis not found → empty intentions/locations, has_ai_data=false

## BDD Scenarios

```gherkin
Scenario: Dimension 1 - Academic Background (max 100)
  Given caiji_user.education is 3, school_tier is 4, education_type is 1
  When the scoring engine calculates dimension 1
  Then A1=24, A2=12, A3=20, total=56

Scenario: B2 social practice score capping
  Given 6 practical records, 2 with volunteer keywords
  Then raw=68, capped=40

Scenario: Score capping prevents exceeding sub-indicator max
  Given 5 internship records (5*12=60)
  Then D1=35, not 60

Scenario: Resume empty - all sub-table indicators score 0
  Given student_resume has no records
  Then B2=0, C1=0, D1-D4=0, E1=0, E3=0, E4=0

Scenario: API returns partial data when AI source unavailable
  Given AI analysis does not exist
  Then intentions=[], locations=[], has_ai_data=false
```

## Verification
- File compiles: `cd backend && go build ./app/micro/study_plan/service/...`
- Scoring logic matches PRD section 8.2 exactly
- Each sub-indicator is capped at its defined maximum
