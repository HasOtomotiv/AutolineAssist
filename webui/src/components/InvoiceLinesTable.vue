<script setup lang="ts">
import { computed, ref } from "vue";
import type { InvoiceLines } from "../api";
import { count, downloadCsvFile, price, text, toCsvFile } from "../csv";
import { money, qty } from "../format";
import { groupLines, viewOptions } from "../grouping";
import { printPage } from "../print";

const props = defineProps<{ invoice: InvoiceLines }>();

const grouped = ref(true);
const groups = computed(() => groupLines(props.invoice.lines));
const rows = computed(() => (grouped.value ? groups.value : props.invoice.lines.map((l) => ({ ...l, items: [l] }))));

const info = computed(() => props.invoice.invoiceInfo);
const date = computed(() => info.value.date.split("-").reverse().join("."));
const currency = computed(() => (info.value.priceComparable ? "TL" : info.value.currency));

const hasCodes = computed(() => props.invoice.lines.some((l) => l.sellerCode || l.manufacturerCode || l.buyerCode));

// The CSV has the rows as listed, and also the codes as the supplier wrote them.
function downloadCsv() {
    const header = [
        "Fatura no", "Fatura tarihi", "Parça kodu", "Satıcı kodu", "Üretici kodu", "Alıcı kodu", "Parça adı",
        "Satır", "Adet", `Birim fiyat ${currency.value}`, `Tutar ${currency.value}`,
    ];
    const lines = rows.value.map((r) => [
        text(info.value.id), date.value, text(r.key), text(r.sellerCode), text(r.manufacturerCode), text(r.buyerCode),
        text(r.name), count(r.items.length), count(r.quantity), price(r.unitPrice), price(r.amount),
    ]);
    const { invoice } = props;
    const total = [
        "Genel toplamlar", "", "", "", "", "", "",
        count(invoice.lines.length), count(invoice.quantity), "", price(invoice.amount),
    ];
    downloadCsvFile(`fatura_${info.value.id.replace(/[^\w-]/g, "_")}.csv`, toCsvFile(header, [...lines, total]));
}
</script>

<template>
    <div class="layout-card page-card page-card-wide">
        <div class="compare-header">
            <div>
                <h2 class="page-title">{{ info.supplier || "Fatura" }}</h2>
                <div class="muted">
                    Fatura {{ info.id }} · {{ date }}
                    <template v-if="info.despatches.length"> · Faturadaki irsaliyeler: {{ info.despatches.join(", ") }}</template>
                    <template v-if="info.currency !== 'TRY'"> · Para birimi: {{ info.currency }}</template>
                </div>
                <div class="muted">{{ invoice.lines.length }} satır · {{ groups.length }} farklı parça</div>
            </div>
            <div class="field-row no-print">
                <Button label="Yazdır" icon="pi pi-print" severity="secondary" @click="printPage" />
                <Button label="CSV indir" icon="pi pi-download" severity="secondary" @click="downloadCsv" />
            </div>
        </div>
        <Message v-if="!hasCodes" severity="warn">Faturada parça kodu alanı dolu değil, yalnız ad var.</Message>
        <SelectButton class="no-print" v-model="grouped" :options="viewOptions" optionLabel="label" optionValue="value" :allowEmpty="false" />
        <DataTable :value="rows" size="small" stripedRows scrollable removableSort class="compare-table">
            <template #empty>Faturada satır yok.</template>
            <!-- Position in the list as shown, also after sorting -->
            <Column header="No" class="num">
                <template #body="{ index }">{{ index + 1 }}</template>
            </Column>
            <Column field="key" header="Parça kodu" sortable footer="Toplam">
                <template #body="{ data }"><span class="nowrap">{{ data.key || "(kodsuz satır)" }}</span></template>
            </Column>
            <Column field="name" header="Parça adı" sortable />
            <Column v-if="grouped" field="items.length" header="Satır" sortable class="num" />
            <Column field="quantity" header="Adet" sortable class="num">
                <template #body="{ data }">{{ qty(data.quantity) }}</template>
                <template #footer>{{ qty(invoice.quantity) }}</template>
            </Column>
            <Column field="unitPrice" :header="`Birim fiyat ${currency}`" sortable class="num">
                <template #body="{ data }">{{ money(data.unitPrice) }}</template>
            </Column>
            <Column field="amount" :header="`Tutar ${currency}`" sortable class="num">
                <template #body="{ data }">{{ money(data.amount) }}</template>
                <template #footer>{{ money(invoice.amount) }}</template>
            </Column>
        </DataTable>
    </div>
</template>
