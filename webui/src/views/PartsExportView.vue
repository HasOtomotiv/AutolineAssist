<script setup lang="ts">
import { computed, ref } from "vue";
import { ApiError, getPartsFile, type ExportFormat, type ExportSource } from "../api";
import { companies, selectedLocation as location } from "../companies";

const sources: { label: string; value: ExportSource }[] = [
    { label: "Sipariş", value: "po" },
    { label: "WIP", value: "wip" },
];
const formats: { label: string; value: ExportFormat }[] = [
    { label: "SO", value: "so" },
    { label: "CSV", value: "csv" },
    { label: "XFR", value: "xfr" },
];

const source = ref<ExportSource>("po");
const number = ref("");
const format = ref<ExportFormat | null>(null);
const loading = ref(false);
const error = ref("");
const errorDetail = ref("");

const isDigits = (value: string) => /^\d+$/.test(value.trim());
const valid = computed(() => isDigits(number.value) && location.value !== null && format.value !== null);

async function download() {
    if (!valid.value || !location.value || !format.value || loading.value) return;
    error.value = "";
    errorDetail.value = "";
    loading.value = true;
    try {
        const no = number.value.trim();
        const blob = await getPartsFile(source.value, format.value, location.value, no);
        const url = URL.createObjectURL(blob);
        const link = document.createElement("a");
        link.href = url;
        link.download = `${source.value === "po" ? "P" : "W"}${no}.${format.value}`;
        link.click();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (e) {
        if (e instanceof ApiError && e.code === "not_found") {
            const kind = source.value === "po" ? "sipariş" : "WIP";
            error.value = `Bu lokasyonda ${number.value.trim()} numaralı ${kind} için parça bulunamadı.`;
        } else if (e instanceof ApiError && e.code === "database") {
            error.value = "Autoline'dan okunamadı, dosya oluşturulmadı.";
            errorDetail.value = e.detail;
        } else {
            error.value = `Dosya alınamadı: ${(e as Error).message}`;
        }
    } finally {
        loading.value = false;
    }
}
</script>

<template>
    <div class="layout-card page-card">
        <h1 class="page-title">Yedek Parça Transfer Dosyası</h1>
        <form class="form" @submit.prevent="download">
            <div class="field">
                <label for="source">WIP / Sipariş</label>
                <Select labelId="source" v-model="source" :options="sources" optionLabel="label" optionValue="value" fluid />
            </div>
            <div class="field">
                <label for="number">No</label>
                <InputText id="number" v-model="number" inputmode="numeric" fluid />
            </div>
            <div class="field">
                <label for="location">Lokasyon</label>
                <Select
                    labelId="location"
                    v-model="location"
                    :options="companies"
                    optionLabel="label"
                    optionValue="value"
                    placeholder="Seçin"
                    fluid
                />
            </div>
            <div class="field">
                <label for="format">Dosya Formatı</label>
                <Select
                    labelId="format"
                    v-model="format"
                    :options="formats"
                    optionLabel="label"
                    optionValue="value"
                    placeholder="Seçin"
                    fluid
                />
            </div>
            <Message v-if="error" severity="error">
                {{ error }}
                <div v-if="errorDetail" class="error-detail">{{ errorDetail }}</div>
            </Message>
            <Button type="submit" label="İndir" icon="pi pi-download" :loading="loading" :disabled="!valid" />
        </form>
    </div>
</template>
