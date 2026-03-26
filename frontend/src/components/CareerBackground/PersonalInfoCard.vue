<template>
    <SectionCard title="个人信息">
        <div class="info-grid">
            <div class="info-item" v-for="item in fields" :key="item.label">
                <span class="info-label">{{ item.label }}</span>
                <span class="info-value" v-if="!item.tag">{{ item.value || '—' }}</span>
                <span v-else-if="item.value && item.tagColor" class="info-tag" :class="'tag-' + item.tagColor">
                    {{ item.value }}
                </span>
                <span v-else class="info-value">—</span>
            </div>
        </div>
    </SectionCard>
</template>

<script setup>
import { computed } from 'vue'
import SectionCard from './SectionCard.vue'

const props = defineProps({
    data: { type: Object, default: () => ({}) }
})

const fields = computed(() => [
    { label: '性别', value: props.data?.gender },
    { label: '出生日期', value: props.data?.birthdate },
    { label: '民族', value: props.data?.ethnicity },
    { label: '政治面貌', value: props.data?.political_status?.label, tag: true, tagColor: props.data?.political_status?.tag_color },
    { label: '户籍', value: props.data?.household_registration },
    { label: '户口', value: props.data?.residence },
    { label: '生源地', value: props.data?.place_of_origin },
    { label: '毕业时间', value: props.data?.graduation_time }
])
</script>

<style lang="scss" scoped>
.info-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0;
}
.info-item {
    display: flex;
    align-items: center;
    padding: 8px 0;
    border-bottom: 1px solid #f5f5f5;
}
.info-label {
    font-size: 13px;
    color: #888;
    min-width: 70px;
    flex-shrink: 0;
}
.info-value {
    font-size: 13px;
    font-weight: 500;
    color: #333;
}
.info-tag {
    padding: 2px 10px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 600;
}
.tag-orange {
    background: #FEF5E7;
    color: #F5A623;
}
.tag-green {
    background: #E8F8F5;
    color: #36B5A0;
}
.tag-red {
    background: #FDEDEE;
    color: #E74C3C;
}
</style>
