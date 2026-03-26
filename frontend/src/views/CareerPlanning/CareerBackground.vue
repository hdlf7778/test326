<template>
    <div class="career-background">
        <!-- TODO: 临时测试用例切换，开发完成后删除 -->
        <div v-if="isDev" class="test-switcher">
            <span style="font-size:12px;color:#888;margin-right:8px;">测试用例:</span>
            <button :class="{ active: currentCase === 'default' }" @click="switchCase('default')">默认(普通本科)</button>
            <button :class="{ active: currentCase === 'case1' }" @click="switchCase('case1')">用例1(985硕士优秀)</button>
            <button :class="{ active: currentCase === 'case2' }" @click="switchCase('case2')">用例2(信息不全+无AI)</button>
        </div>

        <!-- Page Header -->
        <div class="page-header">
            <div class="page-header-left">
                <span class="header-indicator"></span>
                <span class="header-title">就业规划 · 就业背景</span>
            </div>
            <div class="page-header-right">
                <span class="generate-time">生成时间: {{ backgroundData?.generated_at || '--' }}</span>
                <button class="btn-export" @click="handleExport">导出报告</button>
            </div>
        </div>

        <!-- Loading Skeleton -->
        <template v-if="loading">
            <el-skeleton :rows="3" animated style="margin-bottom: 14px;" />
            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 14px; margin-bottom: 14px;">
                <el-skeleton :rows="6" animated />
                <el-skeleton :rows="6" animated />
            </div>
            <el-skeleton :rows="2" animated style="margin-bottom: 14px;" />
            <el-skeleton :rows="2" animated style="margin-bottom: 14px;" />
            <el-skeleton :rows="8" animated />
        </template>

        <!-- Content -->
        <transition name="fade">
            <div v-if="!loading && backgroundData" class="content-area">
                <!-- 1. Personal Banner -->
                <PersonBanner :data="backgroundData.banner" />

                <!-- 2. Personal Info + Education Skills (dual column) -->
                <div class="dual-cards">
                    <PersonalInfoCard :data="backgroundData.personal_info" />
                    <EducationSkillsCard :data="backgroundData.education_skills" />
                </div>

                <!-- 3. Employment Intentions -->
                <CareerIntentions
                    :items="backgroundData.career_intentions"
                    :hasAIData="backgroundData.has_ai_data"
                />

                <!-- 4. Preferred Locations -->
                <PreferredLocations
                    :items="backgroundData.preferred_locations"
                    :hasAIData="backgroundData.has_ai_data"
                />

                <!-- 5. Radar Assessment -->
                <RadarAssessment :dimensions="backgroundData.radar?.dimensions || []" />
            </div>
        </transition>
    </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getCareerBackground } from '@/api/careerPlanning'
import { mockCareerBackground, mockCase1, mockCase2 } from '@/utils/careerMockData'
import PersonBanner from '@/components/CareerBackground/PersonBanner.vue'
import PersonalInfoCard from '@/components/CareerBackground/PersonalInfoCard.vue'
import EducationSkillsCard from '@/components/CareerBackground/EducationSkillsCard.vue'
import CareerIntentions from '@/components/CareerBackground/CareerIntentions.vue'
import PreferredLocations from '@/components/CareerBackground/PreferredLocations.vue'
import RadarAssessment from '@/components/CareerBackground/RadarAssessment.vue'

const loading = ref(true)
const backgroundData = ref(null)

const isDev = process.env.NODE_ENV === 'development'

// TODO: 临时开发用 mock 登录，后端可用后删除
if (isDev && !localStorage.getItem('ete-service-user-info')) {
    localStorage.setItem('ete-service-user-info', JSON.stringify({ id: 1, phone: '19900008781', name: '王雯婧' }))
    localStorage.setItem('ete-service-role', 'student')
}

const fetchData = async () => {
    loading.value = true
    try {
        const res = await getCareerBackground()
        if (res.code === 0 && res.data) {
            backgroundData.value = res.data
        } else if (isDev) {
            ElMessage.warning('API返回异常，使用Mock数据: ' + (res.message || ''))
            backgroundData.value = mockCareerBackground
        } else {
            ElMessage.error(res.message || '获取就业背景数据失败')
        }
    } catch {
        if (isDev) {
            ElMessage.warning('API请求失败，使用Mock数据')
            backgroundData.value = mockCareerBackground
        } else {
            ElMessage.error('网络异常，请稍后重试')
        }
    } finally {
        loading.value = false
    }
}

const handleExport = () => {
    ElMessage.info('导出报告功能即将上线')
}

// TODO: 临时测试用例切换
const currentCase = ref('default')
const caseMap = { default: mockCareerBackground, case1: mockCase1, case2: mockCase2 }
const switchCase = (name) => {
    currentCase.value = name
    backgroundData.value = caseMap[name]
}

onMounted(fetchData)
</script>

<style lang="scss" scoped>
.career-background {
    font-family: 'Noto Sans SC', 'Microsoft YaHei', -apple-system, sans-serif;
}

.page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 14px 0;
    border-bottom: 1px solid #eee;
    margin-bottom: 14px;
}

.page-header-left {
    display: flex;
    align-items: center;
    gap: 8px;
}

.header-indicator {
    width: 4px;
    height: 18px;
    background: #36B5A0;
    border-radius: 2px;
}

.header-title {
    font-size: 16px;
    font-weight: 700;
    color: #333;
}

.page-header-right {
    display: flex;
    align-items: center;
    gap: 8px;
}

.generate-time {
    font-size: 13px;
    color: #888;
}

.btn-export {
    background: linear-gradient(135deg, #36B5A0, #2BBFB3);
    color: #fff;
    border: none;
    padding: 8px 20px;
    border-radius: 20px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
}

.btn-export:hover {
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(54, 181, 160, 0.3);
}

.content-area {
    animation: fadeIn 0.3s ease;
}

.dual-cards {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 14px;
}

/* Fade transition */
.fade-enter-active {
    animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
    from { opacity: 0; }
    to { opacity: 1; }
}

@media screen and (max-width: 1100px) {
    .dual-cards {
        grid-template-columns: 1fr;
    }
}

.test-switcher {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 12px;
    margin-bottom: 10px;
    background: #fffbe6;
    border: 1px dashed #faad14;
    border-radius: 6px;
    button {
        padding: 4px 12px;
        border: 1px solid #ddd;
        border-radius: 4px;
        background: #fff;
        font-size: 12px;
        cursor: pointer;
        &.active {
            background: #36B5A0;
            color: #fff;
            border-color: #36B5A0;
        }
        &:hover:not(.active) {
            border-color: #36B5A0;
            color: #36B5A0;
        }
    }
}
</style>
