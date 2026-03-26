<template>
    <SectionCard title="测评指标雷达图">
        <div class="radar-layout">
            <div class="radar-chart-container">
                <canvas ref="chartRef"></canvas>
            </div>
            <div class="radar-right">
                <div class="progress-list">
                    <div class="progress-item" v-for="dim in dimensions" :key="dim.key">
                        <span class="dim-dot" :style="{ background: getBarColor(dim.score) }"></span>
                        <span class="dim-name">{{ dim.name }}</span>
                        <div class="progress-bar-bg">
                            <div class="progress-bar-fill"
                                 :style="{ width: dim.score + '%', background: getBarColor(dim.score) }">
                            </div>
                        </div>
                    </div>
                </div>
                <div class="diagnosis-box">
                    <span class="diagnosis-label">综合诊断：</span>{{ diagnosisText }}
                </div>
            </div>
        </div>
    </SectionCard>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import SectionCard from './SectionCard.vue'

const props = defineProps({
    dimensions: { type: Array, default: () => [] }
})

const chartRef = ref(null)
let chartInstance = null

const getBarColor = (score) => {
    if (score >= 50) return '#36B5A0'
    if (score >= 30) return '#F5A623'
    return '#E74C3C'
}

const adviceByKey = {
    practical_quality: '优先补充实习经历',
    political_quality: '提升政治面貌相关积累',
    professional_quality: '加强专业课和证书',
    academic_background: '通过实习和证书弥补',
    career_quality: '加强沟通和团队训练'
}

const diagnosisText = computed(() => {
    const dims = props.dimensions
    if (!dims || dims.length < 5) return ''
    const sorted = [...dims].sort((a, b) => b.score - a.score)
    const top2 = sorted.slice(0, 2).map(d => d.name)
    const bottom2 = sorted.slice(3, 5).map(d => d.name)
    const mid = sorted[2].name
    const advice = adviceByKey[sorted[4].key] || '持续提升综合素质'
    return `${top2.join('和')}具备一定基础，${bottom2.join('与')}为核心短板，${mid}有提升空间。建议${advice}。`
})

const createChart = async () => {
    if (!chartRef.value || !props.dimensions.length) return

    const { Chart, RadarController, RadialLinearScale, PointElement, LineElement, Filler } = await import('chart.js')
    Chart.register(RadarController, RadialLinearScale, PointElement, LineElement, Filler)

    if (chartInstance) {
        chartInstance.destroy()
    }

    const labels = props.dimensions.map(d => d.name)
    const scores = props.dimensions.map(d => d.score)

    chartInstance = new Chart(chartRef.value, {
        type: 'radar',
        data: {
            labels,
            datasets: [
                {
                    data: props.dimensions.map(() => 100),
                    borderColor: 'rgba(54, 181, 160, 0.2)',
                    borderDash: [4, 4],
                    borderWidth: 1.5,
                    fill: false,
                    pointRadius: 0
                },
                {
                    data: scores,
                    borderColor: '#36B5A0',
                    borderWidth: 2.5,
                    backgroundColor: 'rgba(54, 181, 160, 0.15)',
                    fill: true,
                    pointRadius: 4.5,
                    pointBackgroundColor: '#fff',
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
                    ticks: { display: false },
                    pointLabels: {
                        font: { size: 12, weight: '700' },
                        color: '#444'
                    },
                    grid: {
                        color: 'rgba(0,0,0,0.05)'
                    },
                    angleLines: {
                        color: 'rgba(0,0,0,0.05)'
                    }
                }
            }
        }
    })
}

onMounted(() => {
    if (props.dimensions.length) createChart()
})

watch(() => props.dimensions, (newDims) => {
    if (newDims?.length) createChart()
}, { deep: true })

onUnmounted(() => {
    if (chartInstance) {
        chartInstance.destroy()
        chartInstance = null
    }
})
</script>

<style lang="scss" scoped>
.radar-layout {
    display: grid;
    grid-template-columns: 1.2fr 1fr;
    align-items: center;
    gap: 24px;
}
.radar-chart-container {
    max-width: 340px;
    margin: 0 auto;
}
.progress-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
}
.progress-item {
    display: flex;
    align-items: center;
    gap: 8px;
}
.dim-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    flex-shrink: 0;
}
.dim-name {
    font-size: 12px;
    font-weight: 600;
    color: #333;
    min-width: 80px;
    flex-shrink: 0;
}
.progress-bar-bg {
    flex: 1;
    height: 6px;
    background: #f0f0f0;
    border-radius: 3px;
    overflow: hidden;
}
.progress-bar-fill {
    height: 100%;
    border-radius: 3px;
    transition: width 0.6s ease;
}
.diagnosis-box {
    margin-top: 14px;
    padding: 10px 14px;
    background: #FAFAFA;
    border: 1px solid #EEE;
    border-radius: 6px;
    font-size: 12px;
    color: #888;
    line-height: 1.6;
}
.diagnosis-label {
    font-weight: 700;
    color: #333;
}

@media screen and (max-width: 800px) {
    .radar-layout {
        grid-template-columns: 1fr;
    }
}
</style>
