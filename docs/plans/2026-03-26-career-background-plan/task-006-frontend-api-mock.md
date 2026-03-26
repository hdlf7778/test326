# Task 006: Frontend API Module and Mock Data

**depends-on**: ["005"]
**files**:
- `frontend/src/api/careerPlanning.js` (new)
- `frontend/src/utils/careerMockData.js` (new — temporary)

## What to Do

### API Module
Create `careerPlanning.js` with:
```js
import { get } from './request'
export const getCareerBackground = () =>
  get('/offcn_vip/v1/resume_front/getCareerBackground')
```

### Mock Data (temporary, used until backend is available)
Create a mock data file that exports the full API response structure matching architecture.md:
- banner with name "王雯婧", school, major info
- personal_info with all 8 fields (including TagField for political_status)
- education_skills with all 6 fields
- career_intentions with 3 items
- preferred_locations with 3 items (including city sub-tags)
- radar with 5 dimensions (scores: 45, 10, 30, 12, 55)
- has_ai_data: true
- generated_at: "2026-03-12"

### Update CareerBackground.vue
Wire up the page to call API (with mock fallback):
- On mount, call `getCareerBackground()`
- If API fails (502), fall back to mock data
- Store response in reactive refs

## Verification
- Mock data structure matches architecture.md response JSON exactly
- Page loads and displays mock data (visible in console or as raw JSON)
