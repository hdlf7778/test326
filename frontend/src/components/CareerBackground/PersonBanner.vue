<template>
    <div class="person-banner">
        <div class="avatar">
            {{ data?.avatar_char || '' }}
        </div>
        <div class="info">
            <div class="name">{{ data?.name || '—' }}</div>
            <div class="subtitle">
                {{ data?.school || '—' }} · {{ data?.major_name || '—' }}<template v-if="data?.major_code">({{ data.major_code }})</template> · {{ data?.education_label || '—' }}
            </div>
        </div>
        <div class="tags">
            <span v-if="data?.graduate_type_label" class="tag tag-teal">
                {{ data.graduate_type_label }}
            </span>
            <span v-if="data?.source_label" class="tag tag-white">
                {{ data.source_label }}
            </span>
        </div>
    </div>
</template>

<script setup>
defineProps({
    data: {
        type: Object,
        default: () => ({})
    }
})
</script>

<style lang="scss" scoped>
.person-banner {
    display: flex;
    align-items: center;
    gap: 20px;
    padding: 24px 28px;
    background: linear-gradient(135deg, #263B4F 0%, #1a3a4a 50%, #2A9D8F 100%);
    border-radius: 10px;
    margin-bottom: 14px;
}

.avatar {
    width: 64px;
    height: 64px;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.15);
    border: 2px solid rgba(255, 255, 255, 0.3);
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    font-size: 26px;
    font-weight: 800;
    flex-shrink: 0;
}

.info {
    flex: 1;
}

.name {
    font-size: 20px;
    font-weight: 800;
    color: #fff;
    line-height: 1.6;
}

.subtitle {
    font-size: 13px;
    color: rgba(255, 255, 255, 0.7);
    line-height: 1.6;
}

.tags {
    display: flex;
    gap: 8px;
    flex-shrink: 0;
}

.tag {
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 600;
    white-space: nowrap;
}

.tag-teal {
    background: rgba(54, 181, 160, 0.25);
    color: #7EEADB;
    border: 1px solid rgba(54, 181, 160, 0.4);
}

.tag-white {
    background: rgba(255, 255, 255, 0.1);
    color: #fff;
    border: 1px solid rgba(255, 255, 255, 0.2);
}
</style>
