# Task 004: Backend HTTP Handler and Route

**depends-on**: ["003"]
**files**: `backend/app/micro/study_plan/http/career_background.go`, `backend/app/micro/study_plan/http/http.go` (modify)

## What to Do

### New Handler File
Create thin handler `GetCareerBackgroundHandler`:
1. Auth via `srv.ResumeUserVerification(c)` → get user phone
2. Call `srv.GetCareerBackground(user.Phone)`
3. Return `c.Success("OK", resp)` or `c.Error("获取就业背景失败")`

### Route Registration
Add one line in `http/http.go` inside the `resumeFrontGroup`:
```
resumeFrontGroup.GET("/getCareerBackground", GetCareerBackgroundHandler)
```

## BDD Scenario

```gherkin
Scenario: API returns aggregated data with correct structure
  Given student phone is "19900008781"
  When GET /offcn_vip/v1/resume_front/getCareerBackground is called
  Then response code is 0
  And response data contains banner, personal_info, education_skills, career_intentions, preferred_locations, radar, generated_at
```

## Verification
- File compiles: `cd backend && go build ./app/micro/study_plan/...`
- Route registered correctly in http.go
- Handler follows thin-layer pattern (no business logic)
