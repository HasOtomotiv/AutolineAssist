<script setup lang="ts">
import { computed, ref } from "vue";
import type { GoodsReceipt } from "../api";
import { count, downloadCsvFile, price, text, toCsvFile } from "../csv";
import { money, qty } from "../format";
import { groupLines, viewOptions } from "../grouping";
import { printPage } from "../print";

const props = defineProps<{ receipt: GoodsReceipt; grn: string; company: string }>();

const grouped = ref(true);
const groups = computed(() =>
    groupLines(props.receipt.lines).map((g) => ({ ...g, orders: [...new Set(g.items.map((l) => l.orderNo))].join(", ") }))
);
const rows = computed(() =>
    grouped.value ? groups.value : props.receipt.lines.map((l) => ({ ...l, orders: String(l.orderNo), items: [l] }))
);

// The CSV has the rows as listed: grouped or line by line.
function downloadCsv() {
    const header = ["İrsaliye no", "Parça kodu", "Parça no", "Sat. sipariş no", "Satır", "Adet", "Birim fiyat", "Tutar"];
    const lines = rows.value.map((r) => [
        text(props.grn), text(r.key), text(r.partNumber), text(r.orders),
        count(r.items.length), count(r.quantity), price(r.unitPrice), price(r.amount),
    ]);
    const { receipt } = props;
    const total = ["Genel toplamlar", "", "", "", count(receipt.lines.length), count(receipt.quantity), "", price(receipt.amount)];
    downloadCsvFile(`irsaliye_${props.grn.replace(/[^\w-]/g, "_")}.csv`, toCsvFile(header, [...lines, total]));
}
</script>

<template>
    <div class="layout-card page-card page-card-wide">
        <div class="compare-header">
            <div>
                <h2 class="page-title">İrsaliye {{ grn }}</h2>
                <div class="muted">Lokasyon: {{ company }}</div>
                <div class="muted">{{ receipt.lines.length }} satır · {{ groups.length }} farklı parça</div>
            </div>
            <div class="field-row no-print">
                <Button label="Yazdır" icon="pi pi-print" severity="secondary" @click="printPage" />
                <Button label="CSV indir" icon="pi pi-download" severity="secondary" @click="downloadCsv" />
            </div>
        </div>
        <SelectButton class="no-print" v-model="grouped" :options="viewOptions" optionLabel="label" optionValue="value" :allowEmpty="false" />
        <DataTable :value="rows" size="small" stripedRows scrollable removableSort class="compare-table">
            <!-- Position in the list as shown, also after sorting -->
            <Column header="No" class="num">
                <template #body="{ index }">{{ index + 1 }}</template>
            </Column>
            <Column field="key" header="Parça kodu" sortable footer="Toplam">
                <template #body="{ data }"><span class="nowrap">{{ data.key || "(kodsuz satır)" }}</span></template>
            </Column>
            <Column field="partNumber" header="Parça no" sortable>
                <template #body="{ data }"><span class="nowrap">{{ data.partNumber }}</span></template>
            </Column>
            <Column field="orders" header="Sat. sipariş" sortable />
            <Column v-if="grouped" field="items.length" header="Satır" sortable class="num" />
            <Column field="quantity" header="Adet" sortable class="num">
                <template #body="{ data }">{{ qty(data.quantity) }}</template>
                <template #footer>{{ qty(receipt.quantity) }}</template>
            </Column>
            <Column field="unitPrice" header="Birim fiyat TL" sortable class="num">
                <template #body="{ data }">{{ money(data.unitPrice) }}</template>
            </Column>
            <Column field="amount" header="Tutar TL" sortable class="num">
                <template #body="{ data }">{{ money(data.amount) }}</template>
                <template #footer>{{ money(receipt.amount) }}</template>
            </Column>
        </DataTable>
    </div>
</template>
