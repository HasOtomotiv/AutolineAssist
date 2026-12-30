<script setup lang="ts">
const apps = [
    { title: "e-Fatura Bilgileri", icon: "pi-file", to: "/efaturainfo" },
    { title: "Yedek Parça Transfer", icon: "pi-download", to: "/yedparexport" },
    { title: "Fatura Karşılaştırma", icon: "pi-arrow-right-arrow-left", to: "/invoicecompare" },
    { title: "Müşteri e-Fatura Bilgileri", icon: "pi-users" },
];
</script>

<template>
    <div class="layout-card page-card">
        <h1 class="page-title">Uygulamalar</h1>
        <nav class="app-list">
            <template v-for="app in apps" :key="app.title">
                <RouterLink v-if="app.to" :to="app.to" class="app-item">
                    <i :class="['pi', app.icon]"></i>
                    <span>{{ app.title }}</span>
                    <i class="pi pi-chevron-right app-item-end"></i>
                </RouterLink>
                <div v-else class="app-item app-item-disabled" aria-disabled="true">
                    <i :class="['pi', app.icon]"></i>
                    <span>{{ app.title }}</span>
                    <Tag value="Yakında" severity="secondary" class="app-item-end" />
                </div>
            </template>
        </nav>
    </div>
</template>
