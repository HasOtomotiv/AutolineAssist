<script setup lang="ts">
import { computed, ref } from "vue";
import { ApiError, compareInvoice, type CompareResult, type CompareStatus } from "../api";
import { statusLabels, toCsv } from "../compareCsv";

// PC module company codes (DIRECTORY/PC.dir)
const companies = [
    ["10", "Has Avcılar"],
    ["12", "İstoç MB"],
    ["13", "İstoç CJ"],
    ["14", "Hadımköy"],
    ["15", "Otoport"],
    ["16", "Hadımköy Uydu"],
    ["20", "İzmir MB"],
    ["22", "İzmir CJ"],
    ["24", "İzmir Harley"],
    ["30", "Susurluk MB"],
    ["32", "Susurluk CJ"],
    ["40", "Has İzmir Yeni"],
    ["42", "Has İzmir DT"],
].map(([value, name]) => ({ value, label: `${value} – ${name}` }));

const errorTexts: Record<string, string> = {
    invalid_input: "İrsaliye no veya ETTN geçersiz.",
    not_configured: "Entegratör hesabı tanımlı değil. Sunucudaki edoc.toml dosyasını kontrol edin.",
    database: "İrsaliye Autoline'dan okunamadı.",
    grn_not_found: "Bu şirkette bu numarayla teslim alınmış parça bulunamadı.",
    invoice_not_found: "Entegratörde bu ETTN ile fatura bulunamadı.",
    integrator: "Fatura entegratörden alınamadı.",
};

const severities: Record<CompareStatus, string> = {
    match: "success",
    quantity: "warn",
    price: "warn",
    quantity_price: "warn",
    only_autoline: "danger",
    only_invoice: "danger",
};

const filters = [
    { label: "Farklar", value: "diff" },
    { label: "Tümü", value: "all" },
];

const loc = ref("15");
const grn = ref("");
const ettn = ref("");
const loading = ref(false);
const error = ref("");
const result = ref<CompareResult | null>(null);
const resultGrn = ref("");
const filter = ref("diff");

const ettnPattern = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;
const ettnInvalid = computed(() => ettn.value.trim() !== "" && !ettnPattern.test(ettn.value.trim()));
const valid = computed(() => grn.value.trim() !== "" && ettnPattern.test(ettn.value.trim()));

const diffCount = computed(() => (result.value ? result.value.rows.length - (result.value.counts.match ?? 0) : 0));
const rows = computed(() =>
    result.value ? result.value.rows.filter((r) => filter.value === "all" || r.status !== "match") : []
);
const summary = computed(() => {
    if (!result.value) return [];
    const { autoline: a, invoice: i } = result.value;
    return [
        { label: "Satır", a: qty(a.lines), i: qty(i.lines), d: signed(i.lines - a.lines, qty) },
        { label: "Adet", a: qty(a.quantity), i: qty(i.quantity), d: signed(i.quantity - a.quantity, qty) },
        { label: "Tutar (TL)", a: money(a.amount), i: money(i.amount), d: signed(i.amount - a.amount, money) },
    ];
});

const qty = (v: number) => v.toLocaleString("tr-TR", { maximumFractionDigits: 4 });
const money = (v: number) => v.toLocaleString("tr-TR", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

function signed(value: number, format: (v: number) => string): string {
    const textValue = format(Math.abs(value));
    if (!/[1-9]/.test(textValue)) return format(0);
    return (value > 0 ? "+" : "−") + textValue;
}

async function compare() {
    if (!valid.value || loading.value) return;
    error.value = "";
    result.value = null;
    loading.value = true;
    try {
        const number = grn.value.trim();
        result.value = await compareInvoice(loc.value, number, ettn.value.trim());
        resultGrn.value = number;
        filter.value = diffCount.value ? "diff" : "all";
    } catch (e) {
        error.value = (e instanceof ApiError && errorTexts[e.code]) || `Karşılaştırma başarısız: ${(e as Error).message}`;
    } finally {
        loading.value = false;
    }
}

function downloadCsv() {
    if (!result.value) return;
    const url = URL.createObjectURL(new Blob([toCsv(result.value, resultGrn.value)], { type: "text/csv;charset=utf-8" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = `fatura-karsilastirma-${resultGrn.value}-${result.value.invoiceInfo.id}.csv`.replace(/[^\w.-]/g, "_");
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
}
</script>

<template>
    <div class="layout-card page-card page-card-wide">
        <h1 class="page-title">Fatura Karşılaştırma</h1>
        <form class="compare-form" @submit.prevent="compare">
            <div class="field">
                <label for="company">Şirket</label>
                <Select labelId="company" v-model="loc" :options="companies" optionLabel="label" optionValue="value" fluid />
            </div>
            <div class="field">
                <label for="grn">İrsaliye no</label>
                <InputText id="grn" v-model="grn" maxlength="14" autofocus fluid />
            </div>
            <div class="field">
                <label for="ettn">Fatura ETTN</label>
                <InputText
                    id="ettn"
                    v-model="ettn"
                    placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
                    :invalid="ettnInvalid"
                    fluid
                />
            </div>
            <Button type="submit" label="Karşılaştır" icon="pi pi-arrow-right-arrow-left" :loading="loading" :disabled="!valid" />
        </form>
        <Message v-if="error" severity="error">{{ error }}</Message>
    </div>

    <div v-if="result" class="layout-card page-card page-card-wide">
        <div class="compare-header">
            <div>
                <h2 class="page-title">{{ result.invoiceInfo.supplier || "Fatura" }}</h2>
                <div class="muted">
                    Fatura {{ result.invoiceInfo.id }} · {{ result.invoiceInfo.date.split("-").reverse().join("-") }}
                    <template v-if="result.invoiceInfo.despatches.length">
                        · Faturadaki irsaliyeler: {{ result.invoiceInfo.despatches.join(", ") }}
                    </template>
                </div>
            </div>
            <Button label="CSV indir" icon="pi pi-download" severity="secondary" @click="downloadCsv" />
        </div>

        <Message v-if="!result.invoiceInfo.priceComparable" severity="warn">
            Fatura {{ result.invoiceInfo.currency }} cinsinden ve kur bilgisi yok. Birim fiyatlar karşılaştırılmadı, tutar
            farkları anlamlı değil.
        </Message>
        <Message v-else-if="result.invoiceInfo.currency !== 'TRY'" severity="info">
            Fatura {{ result.invoiceInfo.currency }} cinsinden. Tutarlar faturadaki kurla ({{
                result.invoiceInfo.exchangeRate.toLocaleString("tr-TR", { maximumFractionDigits: 6 })
            }}) TL'ye çevrildi.
        </Message>
        <Message v-if="diffCount === 0" severity="success">Tüm parçalar adet ve birim fiyat olarak eşleşti.</Message>

        <table class="info-table compare-summary">
            <thead>
                <tr>
                    <th scope="col">Toplam</th>
                    <th scope="col">İrsaliye {{ resultGrn }}</th>
                    <th scope="col">Fatura</th>
                    <th scope="col">Fark</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="s in summary" :key="s.label">
                    <th scope="row">{{ s.label }}</th>
                    <td>{{ s.a }}</td>
                    <td>{{ s.i }}</td>
                    <td>{{ s.d }}</td>
                </tr>
            </tbody>
        </table>

        <div class="compare-header">
            <SelectButton v-model="filter" :options="filters" optionLabel="label" optionValue="value" :allowEmpty="false" />
            <span class="muted">{{ result.rows.length }} parçanın {{ diffCount }} tanesinde fark var</span>
        </div>

        <DataTable :value="rows" size="small" stripedRows scrollable class="compare-table">
            <template #empty>Fark yok.</template>
            <Column field="partNumber" header="Parça no" sortable>
                <template #body="{ data }">
                    <div class="nowrap">{{ data.partNumber || data.invoiceCode || "(kodsuz satır)" }}</div>
                    <div v-if="data.name" class="muted">{{ data.name }}</div>
                </template>
            </Column>
            <Column header="Sat. sipariş">
                <template #body="{ data }">{{ data.orders.join(", ") }}</template>
            </Column>
            <Column field="autoline.quantity" header="İrsaliye adet" sortable class="num">
                <template #body="{ data }">{{ data.autoline ? qty(data.autoline.quantity) : "–" }}</template>
            </Column>
            <Column field="invoice.quantity" header="Fatura adet" sortable class="num">
                <template #body="{ data }">{{ data.invoice ? qty(data.invoice.quantity) : "–" }}</template>
            </Column>
            <Column field="quantityDiff" header="Adet farkı" sortable class="num">
                <template #body="{ data }">{{ signed(data.quantityDiff, qty) }}</template>
            </Column>
            <Column field="autoline.unitPrice" header="İrsaliye birim" sortable class="num">
                <template #body="{ data }">{{ data.autoline ? money(data.autoline.unitPrice) : "–" }}</template>
            </Column>
            <Column field="invoice.unitPrice" header="Fatura birim" sortable class="num">
                <template #body="{ data }">{{ data.invoice ? money(data.invoice.unitPrice) : "–" }}</template>
            </Column>
            <Column field="priceDiff" header="Birim farkı" sortable class="num">
                <template #body="{ data }">{{
                    data.autoline && data.invoice && result.invoiceInfo.priceComparable ? signed(data.priceDiff, money) : "–"
                }}</template>
            </Column>
            <Column field="amountDiff" header="Tutar farkı" sortable class="num">
                <template #body="{ data }">{{ signed(data.amountDiff, money) }}</template>
            </Column>
            <Column field="status" header="Durum" sortable>
                <template #body="{ data }">
                    <Tag
                        :value="statusLabels[data.status as CompareStatus]"
                        :severity="severities[data.status as CompareStatus]"
                        class="nowrap"
                    />
                </template>
            </Column>
        </DataTable>
    </div>
</template>
