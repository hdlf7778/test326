# Task 002: Backend DAO Layer

**depends-on**: ["001"]
**files**: `backend/app/micro/study_plan/dao/career_background.go`

## What to Do

Create cross-database query functions. Use `GetThirdGormDB()` for e-commerce DB (caiji_user, caiji_majors), `GetDB()` for offcn_vip DB (resume tables, ai_analyses).

### Functions to Implement

1. **`GetCaijiUserByPhone(phone string) (*model.StudentPersonalInfo, error)`**
   - Query caiji_user from e-commerce DB by phone
   - Use `GetThirdGormDB()`

2. **`GetMajorTreeByID(majorJSON string) (majorName, majorCode, majorCategory string, error)`**
   - Parse major JSON, look up caiji_majors tree for name, code, and first 2 levels
   - Use `GetThirdGormDB()`

3. **`GetAreaNameByCode(code int) (string, error)`**
   - Resolve area code to province/city/county display name
   - Use `GetThirdGormDB()` — query existing area table

4. **`GetResumeSubTableCounts(resumeID uint64) (*model.ResumeSubCounts, error)`**
   - Single raw SQL with 8 subquery COUNTs (internship, work, research, publication, practical, award, competition, campus_work)
   - All with `WHERE resume_id = ? AND is_deleted = 0`

5. **`GetAwardLevels(resumeID uint64) ([]string, error)`**
   - SELECT award_level FROM student_award_situation WHERE resume_id=? AND is_deleted=0

6. **`GetCompetitionLevels(resumeID uint64) ([]string, error)`**
   - SELECT competition_level FROM student_campus_competition_experience

7. **`GetCampusWorkPositions(resumeID uint64) ([]string, error)`**
   - SELECT work_position FROM student_campus_work_experience

8. **`GetPracticalContents(resumeID uint64) ([]string, error)`**
   - SELECT practice_content FROM student_practical_experience

9. **`GetPublicationInfos(resumeID uint64) ([]string, error)`**
   - SELECT relevant author/info fields from student_publication_patent_experience

10. **`GetLatestAIAnalysisByStudentID(studentID uint64) (*model.AIAnalysis, error)`**
    - Query ai_analyses ORDER BY created_at DESC LIMIT 1

## BDD Scenario

```gherkin
Scenario: API handles cross-database query
  When the API processes the request
  Then it queries caiji_user from e-commerce database
  And it queries student_resume + sub-tables from offcn_vip database
  And it queries AI-generated JSON from the appropriate source
```

## Verification
- File compiles: `cd backend && go build ./app/micro/study_plan/dao/...`
- All queries use parameterized WHERE clauses
- Correct DB instance used for each table
