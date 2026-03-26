# Career Background Implementation Plan

**Goal**: Implement the 就业背景 (Career Background) page for the student service system.
**Design**: `docs/plans/2026-03-26-career-background-design/`
**Constraint**: Backend 502 — frontend uses mock data first, backend code written in parallel.

---

## Execution Plan

```yaml
tasks:
  - id: "001"
    subject: "Backend model layer - response DTOs and enum maps"
    slug: "backend-model"
    type: "impl"
    depends-on: []
  - id: "002"
    subject: "Backend DAO layer - cross-DB queries"
    slug: "backend-dao"
    type: "impl"
    depends-on: ["001"]
  - id: "003"
    subject: "Backend service layer - scoring engine and data aggregation"
    slug: "backend-service"
    type: "impl"
    depends-on: ["002"]
  - id: "004"
    subject: "Backend HTTP handler and route registration"
    slug: "backend-http"
    type: "impl"
    depends-on: ["003"]
  - id: "005"
    subject: "Frontend routing, menu, and page shell"
    slug: "frontend-shell"
    type: "impl"
    depends-on: []
  - id: "006"
    subject: "Frontend API module and mock data"
    slug: "frontend-api-mock"
    type: "impl"
    depends-on: ["005"]
  - id: "007"
    subject: "Frontend PersonBanner component"
    slug: "frontend-banner"
    type: "impl"
    depends-on: ["006"]
  - id: "008"
    subject: "Frontend PersonalInfoCard and EducationSkillsCard"
    slug: "frontend-info-cards"
    type: "impl"
    depends-on: ["006"]
  - id: "009"
    subject: "Frontend CareerIntentions and PreferredLocations"
    slug: "frontend-chips"
    type: "impl"
    depends-on: ["006"]
  - id: "010"
    subject: "Frontend RadarAssessment with Chart.js"
    slug: "frontend-radar"
    type: "impl"
    depends-on: ["006"]
  - id: "011"
    subject: "Frontend diagnosis text, progress bars, and styles"
    slug: "frontend-diagnosis-styles"
    type: "impl"
    depends-on: ["010"]
  - id: "012"
    subject: "Frontend page assembly, skeleton loading, responsive"
    slug: "frontend-assembly"
    type: "impl"
    depends-on: ["007", "008", "009", "011"]
```

## Dependency Chain

```
Backend track (sequential):
  001-model → 002-dao → 003-service → 004-http

Frontend track (parallel after shell):
  005-shell → 006-api-mock → 007-banner ─────┐
                            → 008-info-cards ─┤
                            → 009-chips ──────┤→ 012-assembly
                            → 010-radar ──────┤
                              → 011-diagnosis ┘

Backend and Frontend tracks are fully independent.
```

## Task File References

- [Task 001: Backend Model](./task-001-backend-model.md)
- [Task 002: Backend DAO](./task-002-backend-dao.md)
- [Task 003: Backend Service](./task-003-backend-service.md)
- [Task 004: Backend HTTP](./task-004-backend-http.md)
- [Task 005: Frontend Shell](./task-005-frontend-shell.md)
- [Task 006: Frontend API + Mock](./task-006-frontend-api-mock.md)
- [Task 007: Frontend Banner](./task-007-frontend-banner.md)
- [Task 008: Frontend Info Cards](./task-008-frontend-info-cards.md)
- [Task 009: Frontend Chips](./task-009-frontend-chips.md)
- [Task 010: Frontend Radar](./task-010-frontend-radar.md)
- [Task 011: Frontend Diagnosis + Styles](./task-011-frontend-diagnosis-styles.md)
- [Task 012: Frontend Assembly](./task-012-frontend-assembly.md)

## BDD Coverage

All 17 BDD scenario groups from `bdd-specs.md` are covered:
- Scenarios 1 (page load), 14 (responsive), 17 (edge cases) → Task 012
- Scenario 2 (banner) → Task 007
- Scenarios 3, 4, 7 (info cards, empty handling) → Task 008
- Scenario 5 (AI not ready) → Tasks 008, 009, 012
- Scenario 6 (resume empty) → Task 003
- Scenarios 8, 9 (intentions, locations) → Task 009
- Scenario 10 (scoring engine) → Task 003
- Scenario 11 (radar chart) → Task 010
- Scenarios 12, 13 (progress bars, diagnosis) → Task 011
- Scenario 15 (export) → Task 012 (button only, PDF generation deferred)
- Scenario 16 (API contract) → Tasks 001-004
