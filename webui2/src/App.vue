<script setup lang="ts">
import AppTopbar from "./components/AppTopbar.vue";
import AppFooter from "./components/AppFooter.vue";
</script>

<template>
    <div class="layout-container">
        <AppTopbar />
        <main class="layout-grid">
            <RouterView />
        </main>
        <AppFooter />
    </div>
</template>
