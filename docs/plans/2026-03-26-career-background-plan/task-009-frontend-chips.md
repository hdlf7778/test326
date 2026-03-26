# Task 009: Frontend CareerIntentions and PreferredLocations

**depends-on**: ["006"]
**files**:
- `frontend/src/components/CareerBackground/CareerIntentions.vue` (new)
- `frontend/src/components/CareerBackground/PreferredLocations.vue` (new)

## What to Do

### CareerIntentions.vue
- Props: `items` (CareerIntention[]), `hasAIData` (boolean)
- Wrap in SectionCard with title "就业意向"
- If !hasAIData or items empty → show "暂无数据，请先完成职业测评"
- Horizontal flex layout, gap 12px, flex-wrap wrap
- Each chip: 20x20 numbered circle + text
- Priority 1: teal chip (bg #E8F8F5, border teal, text teal, circle teal)
- Priority 2: gray chip (bg #f8f9fa, border #EEE, circle blue #5B9BD5)
- Priority 3: gray chip (circle orange #F5A623)
- Multi-value text stays in one chip (e.g., "央企招聘、地方国企招聘")

### PreferredLocations.vue
- Props: `items` (PreferredLocation[]), `hasAIData` (boolean)
- Same chip layout and color rules as CareerIntentions
- Province name in bold
- If cities non-empty → append `.city-sub` span (11px/#888)
- Same empty state as CareerIntentions

## BDD Scenarios

```gherkin
Scenario: Three intentions with correct priority styling
  Given 3 intentions
  Then chip 1 has teal style, chip 2 has blue circle, chip 3 has orange circle

Scenario: Locations render with city sub-tags
  Given location 2 has province "河北" and cities "石家庄 · 廊坊 · 邢台"
  Then chip shows "河北" with sub-tag in 11px/#888

Scenario: AI data not ready
  Given hasAIData is false
  Then card shows "暂无数据，请先完成职业测评"
```

## Verification
- Chips render with correct colors and layout
- Empty state displays when no AI data
- City sub-tags render correctly for locations
