# Task 005: Frontend Routing, Menu, and Page Shell

**depends-on**: []
**files**:
- `frontend/src/router/index.js` (modify)
- `frontend/src/components/MainMenu.vue` (modify)
- `frontend/src/views/CareerPlanning/index.vue` (new)
- `frontend/src/views/CareerPlanning/CareerBackground.vue` (new — shell only)

## What to Do

### Router — Add career-planning route group
Add under student children (after resume block):
- path: `career-planning`, redirect to `/career-planning/background`
- child: path `background`, component lazy-loaded, meta `{ title: '就业背景', role: 'student' }`

### CareerPlanning/index.vue
Minimal wrapper with `<router-view />` (same pattern as Resume/index.vue).

### CareerPlanning/CareerBackground.vue
Shell page component with placeholder text "就业背景页面" — will be filled in later tasks.

### MainMenu.vue — Add 就业规划 submenu
Add `<el-sub-menu index="career-planning">` with 4 child items:
- 就业背景: `/career-planning/background` (active)
- 就业分析: disabled/placeholder
- 就业形势: disabled/placeholder
- 就业考试: disabled/placeholder

Use same icon pattern as existing menus (import PNG normal/selected images). If icons not available, use placeholder images temporarily.

## BDD Scenario

```gherkin
Scenario: Full page renders with all 5 sections
  When I navigate to "就业规划 > 就业背景"
  Then the sidebar item "就业背景" shows active state with teal left border and #E8F8F5 background
  And the page-header displays "就业规划 · 就业背景"
```

## Verification
- `npm run serve` compiles without errors
- Navigating to `/#/career-planning/background` shows the shell page
- Menu shows "就业规划" with submenu items
- Route guard allows student role access
