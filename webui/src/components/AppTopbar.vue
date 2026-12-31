<script setup>
import { version } from "../../package.json";
import { useLayout } from "../composables/useLayout";
import AppConfig from "./AppConfig.vue";

const { isDarkMode, toggleDarkMode } = useLayout();
</script>

<template>
    <div class="topbar">
        <div class="topbar-container">
            <RouterLink to="/" class="topbar-brand">
                <span class="topbar-title">Autoline Asist</span>
                <span class="topbar-version">v{{ version }}</span>
            </RouterLink>
            <div class="topbar-actions">
                <Button type="button" class="topbar-theme-button" aria-label="Koyu / açık tema" @click="toggleDarkMode" text rounded>
                    <i :class="['pi ', 'pi ', { 'pi-moon': isDarkMode, 'pi-sun': !isDarkMode }]" />
                </Button>
                <div class="relative">
                    <Button
                        v-styleclass="{
                            selector: '@next',
                            enterFromClass: 'hidden',
                            enterActiveClass: 'animate-scalein',
                            leaveToClass: 'hidden',
                            leaveActiveClass: 'animate-fadeout',
                            hideOnOutsideClick: true,
                        }"
                        icon="pi pi-cog"
                        text
                        rounded
                        aria-label="Renk ayarları"
                    />
                    <AppConfig />
                </div>
            </div>
        </div>
    </div>
</template>
