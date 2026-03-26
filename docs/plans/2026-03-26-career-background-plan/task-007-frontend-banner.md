# Task 007: Frontend PersonBanner Component

**depends-on**: ["006"]
**files**:
- `frontend/src/components/CareerBackground/PersonBanner.vue` (new)

## What to Do

Create the dark gradient banner card component:
- Props: `data` (CareerBanner object from API)
- Dark gradient background: `linear-gradient(135deg, #263B4F 0%, #1a3a4a 50%, #2A9D8F 100%)`
- Left: 64x64 circle avatar with first char of name (white, 26px/800)
- Center: name (20px/800/white) + subtitle "院校 · 专业名(代码) · 学历" (13px/rgba white 0.7)
- Right: two capsule tags — graduate type (teal translucent) + source (white translucent)
- Flex layout with gap 20px, align-items center
- Border-radius 10px, padding 24px 28px

## BDD Scenarios

```gherkin
Scenario: Banner renders student identity
  Given banner data has name "王雯婧", school "北华航天工业学院"
  Then avatar displays "王", name displays "王雯婧"
  And subtitle reads "北华航天工业学院 · 微电子科学与工程(080704) · 本科"
  And teal tag shows "2026年应届毕业生"
  And white tag shows "全流程服务中"

Scenario: Single-character name
  Given name is "李"
  Then avatar displays "李"
```

## Verification
- Component renders correctly with mock data
- Gradient, avatar circle, typography match PRD specs
