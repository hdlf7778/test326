<template>
    <div class="section-card">
        <div class="card-header">
            <span class="card-indicator"></span>
            <span class="card-title">{{ title }}</span>
        </div>
        <div class="card-body">
            <slot />
        </div>
    </div>
</template>

<script setup>
defineProps({
    title: { type: String, required: true }
})
</script>

<style lang="scss" scoped>
.section-card {
    background: #fff;
    border-radius: 10px;
    border: 1px solid #eee;
    margin-bottom: 14px;
}
.card-header {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 14px 18px 10px;
}
.card-indicator {
    width: 3px;
    height: 16px;
    background: #36B5A0;
    border-radius: 2px;
    flex-shrink: 0;
}
.card-title {
    font-size: 14px;
    font-weight: 700;
    color: #333;
}
.card-body {
    padding: 0 18px 14px;
}
</style>
