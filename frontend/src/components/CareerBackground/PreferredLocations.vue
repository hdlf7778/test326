<template>
    <SectionCard title="意向求职地">
        <div v-if="!hasAIData || !items?.length" class="empty-state">
            暂无数据，请先完成职业测评
        </div>
        <div v-else class="chips-container">
            <div v-for="item in items" :key="item.priority"
                 class="chip" :class="chipClass(item.priority)">
                <span class="chip-dot" :class="dotClass(item.priority)">
                    {{ item.priority }}
                </span>
                <span class="chip-text">
                    <strong>{{ item.province }}</strong>
                    <span v-if="item.cities" class="city-sub">{{ item.cities }}</span>
                </span>
            </div>
        </div>
    </SectionCard>
</template>

<script setup>
import SectionCard from './SectionCard.vue'

defineProps({
    items: { type: Array, default: () => [] },
    hasAIData: { type: Boolean, default: false }
})

const chipClass = (priority) => priority === 1 ? 'chip-primary' : 'chip-default'

const dotClass = (priority) => {
    if (priority === 1) return 'dot-teal'
    if (priority === 2) return 'dot-blue'
    return 'dot-orange'
}
</script>

<style lang="scss" scoped>
.chips-container {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
}
.chip {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 16px;
    border-radius: 20px;
    font-size: 13px;
}
.chip-primary {
    background: #E8F8F5;
    border: 1px solid #36B5A0;
    color: #36B5A0;
    font-weight: 600;
}
.chip-default {
    background: #f8f9fa;
    border: 1px solid #eee;
    color: #333;
}
.chip-dot {
    width: 20px;
    height: 20px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 11px;
    font-weight: 700;
    color: #fff;
    flex-shrink: 0;
}
.dot-teal { background: #36B5A0; }
.dot-blue { background: #5B9BD5; }
.dot-orange { background: #F5A623; }
.city-sub {
    font-size: 11px;
    color: #888;
    margin-left: 4px;
}
.empty-state {
    padding: 20px 0;
    text-align: center;
    color: #bbb;
    font-size: 13px;
}
</style>
