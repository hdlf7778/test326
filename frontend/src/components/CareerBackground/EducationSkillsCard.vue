<template>
    <SectionCard title="学历与技能">
        <div class="info-grid">
            <div class="info-item" v-for="item in fields" :key="item.label">
                <span class="info-label">{{ item.label }}</span>
                <template v-if="item.multiTag && item.values?.length">
                    <span class="tag-group">
                        <span v-for="(val, idx) in item.values" :key="idx"
                              class="info-tag" :class="'tag-' + item.tagColor">
                            {{ val }}
                        </span>
                    </span>
                </template>
                <template v-else-if="item.tag && item.value && item.tagColor">
                    <span class="info-tag" :class="'tag-' + item.tagColor">{{ item.value }}</span>
                </template>
                <template v-else>
                    <span class="info-value">{{ item.value || '—' }}</span>
                </template>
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
    { label: '学历', value: props.data?.education },
    { label: '学校层级', value: props.data?.school_tier },
    { label: '专业大类', value: props.data?.major_category },
    { label: '外语等级', value: props.data?.language_level?.label, tag: true, tagColor: props.data?.language_level?.tag_color },
    { label: '资格证书', values: props.data?.qualifications?.labels, multiTag: true, tagColor: props.data?.qualifications?.tag_color },
    { label: '工作年限', value: props.data?.years_of_experience }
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
.tag-group {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
}
.info-tag {
    padding: 2px 10px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 600;
}
.tag-orange { background: #FEF5E7; color: #F5A623; }
.tag-green { background: #E8F8F5; color: #36B5A0; }
.tag-red { background: #FDEDEE; color: #E74C3C; }
</style>
