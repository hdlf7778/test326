# Task 012: Frontend Page Assembly, Skeleton Loading, Responsive

**depends-on**: ["007", "008", "009", "011"]
**files**:
- `frontend/src/views/CareerPlanning/CareerBackground.vue` (modify — full assembly)

## What to Do

### Page Assembly
Compose all child components in order:
1. Page header: teal indicator + title "就业规划 · 就业背景" + right side (generated_at date + export button)
2. PersonBanner
3. Dual-column row: PersonalInfoCard + EducationSkillsCard (grid 1fr 1fr, gap 14px)
4. CareerIntentions
5. PreferredLocations
6. RadarAssessment

### Skeleton Loading
- Use `<el-skeleton>` with `loading` ref
- On mount: set loading=true, call API, on success set data + loading=false
- Wrap all card areas in `<transition name="fade">` with 0.3s fadeIn

### Export Button
- Style: teal gradient bg, white text, border-radius 20px, padding 8px 20px
- On click: placeholder alert (PDF generation deferred to future task)
- Hover: translateY(-1px) + box-shadow

### Responsive Breakpoints
- >= 1100px: dual-column info cards, radar left-right layout
- 800-1100px: info cards stack vertically, radar stays left-right
- < 800px: hide sidebar (handled by MainContainer), all single column, radar stacks top-bottom

### Edge Cases
- All empty data → graceful rendering with "—" values
- Mock data fallback when API returns 502

## BDD Scenarios

```gherkin
Scenario: Skeleton loading with fade-in transition
  When page loads
  Then skeleton shows, then fades to content at 0.3s

Scenario: Full layout >= 1100px
  Then info cards side-by-side, radar left-right

Scenario: Medium layout 800-1100px
  Then info cards stack, radar stays left-right

Scenario: Small layout < 800px
  Then all single column, radar stacks top-bottom

Scenario: Export button
  When I click "导出报告"
  Then placeholder action triggers (PDF deferred)
```

## Verification
- Full page renders with all 5 card areas from mock data
- Skeleton → fade-in transition works
- Responsive layout correct at all 3 breakpoints
- No console errors
