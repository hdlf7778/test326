# Best Practices: Career Background (就业背景)

Implementation guidance for the career background feature across the Vue 3 frontend and Go/Gin backend.

---

## 1. Chart.js Radar Chart Configuration

### Setup

Lazy-load Chart.js to avoid adding ~200KB to the initial bundle. Use dynamic `import()` inside `onMounted` or wrap it in a dedicated component.

```js
// components/RadarChart.vue
<script setup>
import { ref, onMounted, watch } from 'vue'

const chartRef = ref(null)
let chartInstance = null

const props = defineProps({
  scores: { type: Array, required: true },  // [45, 10, 30, 12, 55]
  labels: { type: Array, required: true }   // dimension names
})

onMounted(async () => {
  const { Chart, RadarController, RadialLinearScale, PointElement, LineElement, Filler } =
    await import('chart.js')
  Chart.register(RadarController, RadialLinearScale, PointElement, LineElement, Filler)
  createChart(Chart)
})

function createChart(Chart) {
  if (chartInstance) chartInstance.destroy()

  chartInstance = new Chart(chartRef.value, {
    type: 'radar',
    data: {
      labels: props.labels,
      datasets: [
        // Reference layer (full score)
        {
          data: [100, 100, 100, 100, 100],
          borderColor: 'rgba(54, 181, 160, 0.2)',
          borderDash: [4, 4],
          borderWidth: 1.5,
          fill: false,
          pointRadius: 0
        },
        // Actual score layer
        {
          data: props.scores,
          borderColor: '#36B5A0',
          borderWidth: 2.5,
          backgroundColor: 'rgba(54, 181, 160, 0.15)',
          fill: true,
          pointRadius: 4.5,
          pointBackgroundColor: '#FFFFFF',
          pointBorderColor: '#36B5A0',
          pointBorderWidth: 2
        }
      ]
    },
    options: {
      responsive: true,
      maintainAspectRatio: true,
      plugins: {
        legend: { display: false },
        tooltip: { enabled: false }
      },
      scales: {
        r: {
          min: 0,
          max: 100,
          ticks: { display: false, stepSize: 20 },
          grid: { color: 'rgba(0, 0, 0, 0.05)' },
          angleLines: { color: 'rgba(0, 0, 0, 0.05)' },
          pointLabels: {
            font: { size: 12, weight: '700' },
            color: '#444444'
          }
        }
      }
    }
  })
}
</script>

<template>
  <div class="radar-container" style="max-width: 340px; margin: 0 auto;">
    <canvas ref="chartRef"></canvas>
  </div>
</template>
```

### Key Configuration Points

| Setting | Value | Rationale |
|---------|-------|-----------|
| `tooltip.enabled` | `false` | Read-only display, no interactive data inspection |
| `ticks.display` | `false` | Clean visual; scores shown via progress bars instead |
| `legend.display` | `false` | Two datasets are visually distinct; legend adds clutter |
| `fill: true` | Actual scores only | Filled polygon draws attention to the student's profile |
| `borderDash: [4, 4]` | Reference layer only | Dashed line distinguishes max from actual |
| `maintainAspectRatio` | `true` | Prevents distortion during responsive reflows |

### Reactivity

Use `watch` on the `scores` prop to update chart data without re-creating the entire Chart instance:

```js
watch(() => props.scores, (newScores) => {
  if (chartInstance) {
    chartInstance.data.datasets[1].data = newScores
    chartInstance.update('none')  // 'none' skips animation for data updates
  }
})
```

### Memory Cleanup

Always destroy the chart instance when the component unmounts to prevent canvas memory leaks:

```js
import { onBeforeUnmount } from 'vue'

onBeforeUnmount(() => {
  if (chartInstance) {
    chartInstance.destroy()
    chartInstance = null
  }
})
```

---

## 2. Vue 3 Skeleton Loading Patterns

### Recommended Approach: Dedicated Skeleton Component

Create a skeleton component that mirrors the layout structure of the real content. This avoids layout shifts when data arrives.

```vue
<!-- components/CareerBackgroundSkeleton.vue -->
<template>
  <div class="skeleton-wrapper">
    <!-- Banner skeleton -->
    <div class="skeleton-banner">
      <div class="skeleton-circle" style="width: 64px; height: 64px;"></div>
      <div class="skeleton-text-group">
        <div class="skeleton-line" style="width: 120px; height: 20px;"></div>
        <div class="skeleton-line" style="width: 280px; height: 14px;"></div>
      </div>
    </div>
    <!-- Dual-column skeleton -->
    <div class="skeleton-dual-column">
      <div class="skeleton-card" v-for="i in 2" :key="i">
        <div class="skeleton-line" v-for="j in 4" :key="j"
             style="height: 14px; margin-bottom: 12px;"
             :style="{ width: (70 + Math.random() * 30) + '%' }">
        </div>
      </div>
    </div>
    <!-- Chips skeleton (intentions + locations) -->
    <div class="skeleton-chips" v-for="i in 2" :key="'chip'+i">
      <div class="skeleton-chip" v-for="j in 3" :key="j"></div>
    </div>
    <!-- Radar skeleton -->
    <div class="skeleton-radar">
      <div class="skeleton-circle" style="width: 200px; height: 200px;"></div>
      <div class="skeleton-bars">
        <div class="skeleton-line" v-for="i in 5" :key="i"
             style="height: 6px; margin-bottom: 16px;"></div>
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.skeleton-line, .skeleton-circle, .skeleton-chip {
  background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  border-radius: 4px;
}
.skeleton-circle { border-radius: 50%; }
.skeleton-chip {
  width: 120px; height: 32px; border-radius: 20px; display: inline-block; margin-right: 12px;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
</style>
```

### Usage in the Page Component

```vue
<template>
  <div class="career-background">
    <Transition name="fade" mode="out-in">
      <CareerBackgroundSkeleton v-if="loading" key="skeleton" />
      <div v-else key="content" class="career-content">
        <!-- Real content sections -->
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import CareerBackgroundSkeleton from '@/components/CareerBackgroundSkeleton.vue'

const loading = ref(true)

onMounted(async () => {
  try {
    const res = await fetchCareerBackground(phone)
    if (res.code === 0) {
      // assign data...
    }
  } finally {
    loading.value = false
  }
})
</script>

<style lang="scss" scoped>
.fade-enter-active { animation: fadeIn 0.3s ease; }
.fade-leave-active { animation: fadeIn 0.3s ease reverse; }
@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}
</style>
```

### Guidelines

- Match skeleton block dimensions to real content to prevent layout shift (CLS).
- Use CSS `animation` for the shimmer effect rather than JavaScript intervals.
- Place the skeleton and real content inside `<Transition mode="out-in">` for a clean swap.
- Keep the skeleton lightweight; avoid rendering dozens of individual skeleton lines.

---

## 3. Go Multi-Database Query Patterns

### Problem

The career background API must query two databases: `e-commerce` (for `caiji_user`) and `offcn_vip` (for `student_resume` + sub-tables). Sequential queries add latency.

### Pattern: Named GORM Instances + errgroup

Register separate GORM connections at startup, then use `errgroup` for concurrent queries within a single handler.

```go
// config/database.go
var (
    ECommerceDB *gorm.DB  // e-commerce database
    OffcnVipDB  *gorm.DB  // offcn_vip database
)

func InitDatabases(cfg *Config) error {
    var err error
    ECommerceDB, err = gorm.Open(mysql.Open(cfg.ECommerceDSN), &gorm.Config{})
    if err != nil {
        return fmt.Errorf("e-commerce db: %w", err)
    }
    OffcnVipDB, err = gorm.Open(mysql.Open(cfg.OffcnVipDSN), &gorm.Config{})
    if err != nil {
        return fmt.Errorf("offcn_vip db: %w", err)
    }
    return nil
}
```

```go
// service/career_background.go
func GetCareerBackground(ctx context.Context, phone string) (*CareerBackgroundResp, error) {
    var (
        user        CaijiUser
        resume      StudentResume
        aiData      AIGeneratedData
        subTableData ResumeSubTables
    )

    g, gCtx := errgroup.WithContext(ctx)

    // Query 1: caiji_user + caiji_majors from e-commerce DB
    g.Go(func() error {
        return ECommerceDB.WithContext(gCtx).
            Preload("Major").
            Where("phone = ?", phone).
            First(&user).Error
    })

    // Query 2: student_resume + all sub-tables from offcn_vip DB
    g.Go(func() error {
        if err := OffcnVipDB.WithContext(gCtx).
            Where("student_phone = ? AND is_deleted = 0", phone).
            First(&resume).Error; err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                return nil // resume not filled is a valid state
            }
            return err
        }
        return loadSubTables(gCtx, resume.ID, &subTableData)
    })

    // Query 3: AI-generated JSON
    g.Go(func() error {
        err := loadAIData(gCtx, phone, &aiData)
        if errors.Is(err, ErrAIDataNotReady) {
            return nil // AI not ready is a valid state
        }
        return err
    })

    if err := g.Wait(); err != nil {
        return nil, err
    }

    // Aggregate and score
    scores := CalculateScores(user, resume, subTableData)
    return assembleResponse(user, resume, aiData, subTableData, scores), nil
}
```

```go
// dao/resume_subtables.go
func loadSubTables(ctx context.Context, resumeID int64, out *ResumeSubTables) error {
    g, gCtx := errgroup.WithContext(ctx)

    g.Go(func() error {
        return OffcnVipDB.WithContext(gCtx).
            Where("resume_id = ? AND is_deleted = 0", resumeID).
            Find(&out.Awards).Error
    })
    g.Go(func() error {
        return OffcnVipDB.WithContext(gCtx).
            Where("resume_id = ? AND is_deleted = 0", resumeID).
            Find(&out.Internships).Error
    })
    // ... repeat for each sub-table

    return g.Wait()
}
```

### Guidelines

- Use `errgroup.WithContext` so that if one query fails, the context cancels siblings.
- Treat "record not found" as a valid state (resume empty, AI not ready), not an error.
- Preload relations (`Preload("Major")`) to avoid N+1 queries.
- Set connection pool limits per database: `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`.
- Add request-scoped timeouts: `ctx, cancel := context.WithTimeout(ctx, 5*time.Second)`.

---

## 4. Score Calculation Testing Strategy

### Unit Test Structure

Organize scoring tests by dimension, with sub-tests for each sub-indicator. Use table-driven tests (Go's standard pattern).

```go
// service/scoring_test.go

func TestDimension1_AcademicBackground(t *testing.T) {
    tests := []struct {
        name      string
        education int
        schoolTier int
        eduType   int
        wantA1    int
        wantA2    int
        wantA3    int
        wantTotal int
    }{
        {"PhD at 985 full-time", 7, 1, 1, 40, 40, 20, 100},
        {"Bachelor at normal full-time", 3, 4, 1, 24, 12, 20, 56},
        {"Associate at normal part-time", 2, 4, 2, 8, 12, 10, 30},
        {"Zero values", 0, 0, 0, 0, 0, 0, 0},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            user := CaijiUser{
                Education:     tt.education,
                SchoolTier:    tt.schoolTier,
                EducationType: tt.eduType,
            }
            d := calcDimension1(user)
            assert.Equal(t, tt.wantA1, d.A1)
            assert.Equal(t, tt.wantA2, d.A2)
            assert.Equal(t, tt.wantA3, d.A3)
            assert.Equal(t, tt.wantTotal, d.Total())
        })
    }
}
```

### Key Testing Areas

| Area | What to Test | Approach |
|------|-------------|----------|
| Enum mapping | Each enum value maps to correct score | Table-driven with all enum values |
| Score capping | Sub-indicator never exceeds max | Provide inputs that would produce uncapped values above max |
| Keyword matching | "志愿", "公益", "支教", "三下乡", "部长", "主任", etc. | Exact match, substring, mixed-case, partial word |
| Null/zero handling | Missing fields produce 0, not panic | Pass zero-value structs and nil slices |
| Total bounds | Dimension total in [0, 100] | Property-based test with random inputs |
| Cross-dimension | Total across all 5 dimensions in [0, 500] | Integration test with real-ish data |

### Keyword Matching Tests

```go
func TestVolunteerKeywordDetection(t *testing.T) {
    tests := []struct {
        content string
        match   bool
    }{
        {"参加志愿服务活动", true},
        {"参与公益活动", true},
        {"暑期支教活动", true},
        {"三下乡社会实践", true},
        {"在图书馆做整理工作", false},
        {"", false},
    }
    for _, tt := range tests {
        t.Run(tt.content, func(t *testing.T) {
            assert.Equal(t, tt.match, containsVolunteerKeyword(tt.content))
        })
    }
}
```

### Property-Based Invariants

For any input combination:
1. Each sub-indicator score >= 0
2. Each sub-indicator score <= its defined maximum
3. Each dimension total = sum of its sub-indicators
4. Each dimension total in [0, 100]
5. The diagnosis function never panics on any score combination

### Frontend Score Display Tests

```js
// __tests__/progressBarColor.spec.js
import { describe, it, expect } from 'vitest'
import { getBarColor } from '@/utils/careerBackground'

describe('getBarColor', () => {
  it.each([
    [100, '#36B5A0'],
    [50, '#36B5A0'],
    [49, '#F5A623'],
    [30, '#F5A623'],
    [29, '#E74C3C'],
    [0, '#E74C3C'],
  ])('score %i returns %s', (score, expected) => {
    expect(getBarColor(score)).toBe(expected)
  })
})
```

---

## 5. Accessibility Considerations for Data Visualization

### Radar Chart

- Provide a visually hidden `<table>` summarizing the 5 dimension scores adjacent to the `<canvas>`. Screen readers cannot interpret canvas content.
- Use `role="img"` and `aria-label` on the chart container:
  ```html
  <div role="img" aria-label="五维测评雷达图：院校背景素养45分，政治素养10分，专业素养30分，实践素养12分，职业素养55分">
    <canvas ref="chartRef"></canvas>
  </div>
  ```

### Progress Bars

- Use semantic markup with `role="progressbar"`, `aria-valuenow`, `aria-valuemin="0"`, `aria-valuemax="100"`:
  ```html
  <div class="progress-bar-track">
    <div class="progress-bar-fill"
         role="progressbar"
         :aria-valuenow="score"
         aria-valuemin="0"
         aria-valuemax="100"
         :aria-label="`${dimensionName} ${score}分`"
         :style="{ width: score + '%', backgroundColor: getBarColor(score) }">
    </div>
  </div>
  ```

### Color Accessibility

- The three progress bar colors (teal, orange, red) must not be the sole indicator of score quality. The numerical width and the diagnosis text provide redundant non-color cues.
- Teal (#36B5A0) against white background meets WCAG AA for large text but not small text. Since progress bars use 12px labels, ensure the dimension name text (not the bar itself) carries the semantic meaning.

### General

- All info cards use semantic label-value pairs. Consider `<dl>`, `<dt>`, `<dd>` for the key-value grid:
  ```html
  <dl class="info-grid">
    <div class="info-item">
      <dt>性别</dt>
      <dd>男</dd>
    </div>
  </dl>
  ```
- Ensure the "导出报告" button has `aria-label="导出就业背景报告为PDF"` for clarity.
- Empty states ("暂无数据，请先完成职业测评") should be announced: use `role="status"` or `aria-live="polite"` on the empty-state container.

---

## 6. Performance Optimization

### Lazy Loading Chart.js

Chart.js is only needed for the radar chart in section 5. Defer its load:

```js
// Option A: Dynamic import in onMounted (shown in section 1 above)
// Option B: Dedicated async component
const RadarChart = defineAsyncComponent(() => import('@/components/RadarChart.vue'))
```

Register only the modules you need. Avoid importing the full `chart.js/auto` bundle:

```js
// ~40KB instead of ~200KB
import { Chart, RadarController, RadialLinearScale, PointElement, LineElement, Filler } from 'chart.js'
Chart.register(RadarController, RadialLinearScale, PointElement, LineElement, Filler)
```

### Minimizing Database Queries

**Backend query reduction strategy:**

| Without optimization | With optimization |
|---------------------|-------------------|
| 1 query for caiji_user | Same (1 query) |
| 1 query for caiji_majors | Folded into caiji_user via Preload (0 extra) |
| 1 query for student_resume | Same (1 query) |
| 8 queries for 8 sub-tables (sequential) | 8 queries in parallel via errgroup |
| 1 query for AI data | Same (1 query) |
| **Total: 12 sequential** | **Total: 3 parallel groups (wall time of slowest)** |

**Execution timeline:**

```
Without errgroup:  ──Q1──Q2──Q3──Q4──Q5──Q6──Q7──Q8──Q9──Q10──Q11──  (~330ms)
With errgroup:     ──[Q1,Q2,Q3]──[Q4..Q11 parallel]──                (~110ms)
                   Group 1: user + resume + AI    Group 2: sub-tables
```

**Additional optimizations:**

- Cache `caiji_majors` lookup table in Redis or in-memory (it rarely changes). Reduces a JOIN to an in-memory map lookup.
- Cache region/ethnicity dictionary tables similarly.
- Use `SELECT` with only needed columns, not `SELECT *`:
  ```go
  db.Select("id, name, phone, education, school_tier, ...").Where("phone = ?", phone).First(&user)
  ```
- Set a request-level timeout of 5 seconds to avoid slow-query tail latency.

### Frontend Performance

- **Route-level code splitting**: The career background page should be a lazy-loaded route (standard in this project).
- **Image optimization**: The banner uses no images (CSS gradient + text), which is already optimal.
- **Avoid re-renders**: Extract the radar chart into its own component so score data changes do not re-render the entire page.
- **CSS containment**: Add `contain: content` to each card section to help the browser optimize paint boundaries.

### PDF Export

- Generate PDFs server-side (Go) rather than client-side to avoid shipping a PDF library to the browser.
- Use a background job or streaming response for large PDFs to avoid HTTP timeout.
- Consider caching the generated PDF in object storage (Aliyun OSS) keyed by `phone + data_hash`, so repeated exports of unchanged data return the cached file.

---

## 7. Error Handling Patterns

### Backend: Graceful Degradation

Return partial data when some sources fail, rather than a full error:

```go
type CareerBackgroundResp struct {
    Banner         *BannerData         `json:"banner"`
    PersonalInfo   *PersonalInfoData   `json:"personal_info"`
    EducationSkills *EduSkillsData     `json:"education_skills"`
    Intentions     []IntentionChip     `json:"intentions"`      // empty array if AI unavailable
    Locations      []LocationChip      `json:"locations"`       // empty array if AI unavailable
    Radar          *RadarData          `json:"radar"`
    GeneratedAt    string              `json:"generated_at"`
    DataStatus     DataStatus          `json:"data_status"`     // "normal" | "ai_not_ready" | "resume_empty" | "info_incomplete"
}
```

### Frontend: State-Driven Rendering

Use a computed property to derive the page state from the API response:

```js
const pageState = computed(() => {
  if (loading.value) return 'loading'
  if (!data.value) return 'error'
  return data.value.data_status  // 'normal' | 'ai_not_ready' | 'resume_empty' | 'info_incomplete'
})
```

Use this to conditionally render empty states, placeholders, or full content per section.

---

## 8. Diagnosis Text Robustness

### Handle Tied Scores

When multiple dimensions share the same score, the sort order matters for diagnosis text. Use a stable sort and define a deterministic tiebreaker (e.g., original array index):

```js
function generateDiagnosis(dimensions) {
  const sorted = [...dimensions]
    .map((d, i) => ({ ...d, originalIndex: i }))
    .sort((a, b) => b.score - a.score || a.originalIndex - b.originalIndex)

  const top2 = sorted.slice(0, 2).map(d => d.name)
  const bottom2 = sorted.slice(3, 5).map(d => d.name)
  const mid = sorted[2].name

  const adviceMap = {
    '实践素养': '优先补充实习经历',
    '政治素养': '提升政治面貌相关积累',
    '专业素养': '加强专业课和证书',
    '院校背景素养': '通过实习和证书弥补',
    '职业素养': '加强沟通和团队训练'
  }
  const advice = adviceMap[sorted[4].name] || '持续提升综合素质'

  return `${top2.join('和')}具备一定基础，${bottom2.join('与')}为核心短板，` +
         `${mid}有提升空间。建议${advice}。`
}
```

### Handle All-Zero Scores

When all scores are 0, the diagnosis should not produce misleading text about "strengths":

```js
if (sorted[0].score === 0) {
  return '暂无足够数据生成诊断，请完善个人信息和简历内容。'
}
```
