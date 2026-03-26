# 就业背景模块 (Career Background)

全流程就业服务平台 — 就业规划 · 就业背景模块代码

## 项目结构

```
backend/                          # Go 后端（Gin + GORM）
├── model/career_background.go    # 响应DTO + 枚举映射
├── dao/career_background.go      # 数据库查询（跨表聚合）
├── service/career_background.go  # 五维评分引擎 + 数据组装
└── http/career_background.go     # HTTP Handler

frontend/                         # Vue 3 前端（Element Plus）
├── api/careerPlanning.js         # API 接口
├── utils/careerMockData.js       # Mock 测试数据
├── views/CareerPlanning/         # 页面组件
│   ├── index.vue                 # 路由容器
│   └── CareerBackground.vue      # 主页面（骨架屏+数据加载+组装）
└── components/CareerBackground/  # 子组件
    ├── SectionCard.vue           # 通用卡片容器
    ├── PersonBanner.vue          # 个人资料横幅
    ├── PersonalInfoCard.vue      # 个人信息卡片
    ├── EducationSkillsCard.vue   # 学历与技能卡片
    ├── CareerIntentions.vue      # 就业意向胶囊
    ├── PreferredLocations.vue    # 意向求职地胶囊
    └── RadarAssessment.vue       # 雷达图+进度条+诊断

docs/plans/                       # 设计与实施文档
├── 2026-03-26-career-background-design/  # 架构设计
└── 2026-03-26-career-background-plan/    # 实施计划
```

## 功能概述

- 五维雷达评分：院校背景/政治/专业/实践/职业素养（各100分）
- 个人资料横幅 + 个人信息/学历技能双栏卡片
- 就业意向 + 意向求职地（优先级胶囊标签）
- Chart.js 雷达图 + 进度条 + 自动诊断文字
- 骨架屏加载 + 响应式布局（3断点）
- Mock 数据（3组测试用例）

## 技术栈

- 后端: Go 1.24 + Gin 1.10 + GORM 1.31 + MySQL
- 前端: Vue 3 + Element Plus + Chart.js 4 + SCSS
