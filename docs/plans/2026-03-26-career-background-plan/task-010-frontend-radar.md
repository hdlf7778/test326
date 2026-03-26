# Task 010: Frontend RadarAssessment with Chart.js

**depends-on**: ["006"]
**files**:
- `frontend/src/components/CareerBackground/RadarAssessment.vue` (new)
- Install chart.js: `cd frontend && npm install chart.js`

## What to Do

### Install Chart.js
Add chart.js ^4.x as dependency.

### RadarAssessment.vue
- Props: `dimensions` (RadarDimension[])
- Wrap in SectionCard with title "测评指标雷达图"
- Layout: grid 1.2fr 1fr, align-items center, gap 24px

### Left Side — Radar Chart
- Dynamic import Chart.js modules (RadarController, RadialLinearScale, PointElement, LineElement, Filler)
- Create Chart.js radar with 2 datasets:
  1. Reference layer: all 100s, dashed line (borderDash [4,4]), rgba(54,181,160,0.2), no fill, no points
  2. Actual scores layer: solid line, fill rgba(54,181,160,0.15), stroke #36B5A0 2.5px, white circle points r=4.5
- Labels: dimension names (12px/700/#444)
- Config: ticks.display=false, tooltip.enabled=false, max 100
- Max width 340px, centered
- Destroy chart instance on unmount

### Right Side — Progress Bars (placeholder)
- Will be completed in Task 011

## BDD Scenarios

```gherkin
Scenario: Radar chart renders with dual layers
  Given scores [45, 10, 30, 12, 55]
  Then outer dashed layer at 100, inner solid at actual scores
  And ticks hidden, tooltips disabled

Scenario: Radar with all zeros
  Given all scores are 0
  Then inner polygon collapses to center, outer layer still visible
```

## Verification
- `npm run serve` compiles (chart.js installed)
- Radar chart visible with mock data
- Dual-layer rendering correct
