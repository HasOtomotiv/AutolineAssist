<script setup lang="ts">
import { computed, ref } from "vue";
import { getEInvoiceInfo, type EInvoiceInfo } from "../api";

const docNumber = ref("");
const loading = ref(false);
const error = ref("");
const invoice = ref<EInvoiceInfo | null>(null);

const rows = computed(() => {
    const i = invoice.value;
    if (!i) return [];
    return [
        ["Müşteri Adı/Ünvanı", i.CustCompanyName],
        ["Fatura No", i.InvoiceID],
        [
            "Fatura Tutarı",
            i.InvoiceTotal.toLocaleString("tr-TR", { minimumFractionDigits: 2, maximumFractionDigits: 2 }),
        ],
        ["Fatura Tarihi", formatDate(i.PostingDate)],
        ["Posta Kutusu", i.ReceiverEmail],
        ["ERP Referans No", i.UniqueDocKey],
        ["ETTN", i.UniqueDocRef],
        ["WIP No", String(i.WIPNumber)],
    ];
});

// Uses the date part as sent, so the browser time zone cannot shift the day.
function formatDate(value: string): string {
    return value.slice(0, 10).split("-").reverse().join("-");
}

async function search() {
    const number = docNumber.value.trim();
    if (!number || loading.value) return;
    error.value = "";
    invoice.value = null;
    loading.value = true;
    try {
        invoice.value = await getEInvoiceInfo(number);
        if (!invoice.value) error.value = `${number} numaralı kayıt bulunamadı.`;
    } catch (e) {
        error.value = `Sorgu başarısız: ${(e as Error).message}`;
    } finally {
        loading.value = false;
    }
}
</script>

<template>
    <div class="layout-card page-card">
        <h1 class="page-title">e-Fatura Bilgileri</h1>
        <form class="form" @submit.prevent="search">
            <div class="field">
                <label for="docNumber">Autoline Dok. No</label>
                <div class="field-row">
                    <InputText id="docNumber" v-model="docNumber" inputmode="numeric" autofocus fluid />
                    <Button type="submit" label="Ara" icon="pi pi-search" :loading="loading" :disabled="!docNumber.trim()" />
                </div>
            </div>
        </form>
        <Message v-if="error" severity="error">{{ error }}</Message>
        <table v-if="invoice" class="info-table">
            <tbody>
                <tr v-for="[label, value] in rows" :key="label">
                    <th scope="row">{{ label }}</th>
                    <td>{{ value }}</td>
                </tr>
            </tbody>
        </table>
    </div>
</template>
