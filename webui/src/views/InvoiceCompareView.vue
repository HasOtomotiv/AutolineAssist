<script setup lang="ts">
import { computed, ref } from "vue";
import {
    ApiError,
    compareInvoice,
    getGoodsReceipt,
    getInvoiceLines,
    type CompareResult,
    type CompareRow,
    type CompareSide,
    type CompareStatus,
    type GoodsReceipt,
    type InvoiceLines,
} from "../api";
import { companies, selectedLocation as loc } from "../companies";
import GoodsReceiptTable from "../components/GoodsReceiptTable.vue";
import InvoiceLinesTable from "../components/InvoiceLinesTable.vue";
import { statusLabels, toCsv } from "../compareCsv";
import { downloadCsvFile } from "../csv";
import { money, qty } from "../format";
import { printPage } from "../print";
import { loadSetting, saveSetting } from "../storage";

const errorTexts: Record<string, string> = {
    invalid_input: "İrsaliye no veya ETTN geçersiz.",
    not_configured: "Entegratör hesabı tanımlı değil. Sunucudaki autolineassist.toml dosyasının [edoc] bölümünü kontrol edin.",
    database: "İrsaliye Autoline'dan okunamadı.",
    grn_not_found: "Bu lokasyonda bu numarayla teslim alınmış parça bulunamadı.",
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

// A row is shown when it belongs to any pressed filter. One row can have both a
// quantity and an amount difference; a part missing on one side has both.
type Filter = "quantity" | "amount" | "match";
const filterTests: Record<Filter, (row: CompareRow) => boolean> = {
    quantity: (r) => r.status !== "match" && Math.abs(r.quantityDiff) > 0.0001,
    amount: (r) => r.status !== "match" && Math.abs(r.amountDiff) >= 0.005,
    match: (r) => r.status === "match",
};
const filterLabels: Record<Filter, string> = { quantity: "Adet farkı", amount: "Tutar farkı", match: "Eşleşen" };

const grn = ref("");
const ettn = ref("");
const loading = ref(false);
const error = ref("");
const errorDetail = ref("");
const result = ref<CompareResult | null>(null);
const receipt = ref<GoodsReceipt | null>(null);
const invoice = ref<InvoiceLines | null>(null);
const resultGrn = ref("");
const resultCompany = ref("");
const pressed = ref<Filter[]>([]);

const ettnPattern = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;
const ettnInvalid = computed(() => ettn.value.trim() !== "" && !ettnPattern.test(ettn.value.trim()));

// With both numbers the lists are compared; with only one, that list is shown.
type Mode = "compare" | "receipt" | "invoice";
const mode = computed<Mode>(() => {
    if (!ettn.value.trim()) return grn.value.trim() ? "receipt" : "compare";
    return grn.value.trim() ? "compare" : "invoice";
});
const buttons: Record<Mode, { label: string; icon: string }> = {
    compare: { label: "Karşılaştır", icon: "pi pi-arrow-right-arrow-left" },
    receipt: { label: "İrsaliyeyi getir", icon: "pi pi-list" },
    invoice: { label: "Faturayı getir", icon: "pi pi-list" },
};
const canRun = computed(() => {
    const receiptReady = loc.value !== null && grn.value.trim() !== "";
    const invoiceReady = ettnPattern.test(ettn.value.trim());
    if (mode.value === "receipt") return receiptReady;
    if (mode.value === "invoice") return invoiceReady;
    return receiptReady && invoiceReady;
});

// Largest unit price difference in TL that still counts as equal. Changing it
// only regroups the rows; nothing is read again. Both 0,5 and 0.5 are accepted.
// The last valid value is remembered in this browser.
const savedTolerance = loadSetting("tolerance");
const tolerance = ref(savedTolerance && /^\d+(\.\d{1,2})?$/.test(savedTolerance) ? Number(savedTolerance) : 5);
const toleranceText = ref(tolerance.value.toFixed(2).replace(".", ","));
const toleranceInvalid = ref(false);

function readTolerance() {
    const typed = toleranceText.value.trim();
    toleranceInvalid.value = !/^\d+([.,]\d{0,2})?$/.test(typed);
    if (toleranceInvalid.value) return;
    tolerance.value = Number(typed.replace(",", "."));
    saveSetting("tolerance", String(tolerance.value));
}

function formatTolerance() {
    toleranceText.value = tolerance.value.toFixed(2).replace(".", ",");
    toleranceInvalid.value = false;
}

function statusOf(row: CompareRow, priceComparable: boolean): CompareStatus {
    if (!row.invoice) return "only_autoline";
    if (!row.autoline) return "only_invoice";
    const quantity = Math.abs(row.quantityDiff) > 0.0001;
    const price = priceComparable && Math.abs(row.priceDiff) > tolerance.value + 1e-9;
    if (quantity) return price ? "quantity_price" : "quantity";
    return price ? "price" : "match";
}

const allRows = computed(() => {
    const current = result.value;
    if (!current) return [];
    return current.rows.map((r) => ({ ...r, status: statusOf(r, current.invoiceInfo.priceComparable) }));
});
const diffCount = computed(() => allRows.value.filter((r) => r.status !== "match").length);
const filters = computed(() =>
    (Object.keys(filterTests) as Filter[]).map((value) => ({
        value,
        label: `${filterLabels[value]} (${allRows.value.filter(filterTests[value]).length})`,
    }))
);
const rows = computed(() => allRows.value.filter((r) => pressed.value.some((f) => filterTests[f](r))));
const pressedText = computed(() => pressed.value.map((f) => filterLabels[f]).join(", ") || "yok");
const summary = computed(() => {
    if (!result.value) return [];
    const { autoline: a, invoice: i } = result.value;
    return [
        { label: "Satır", a: qty(a.lines), i: qty(i.lines), d: signed(i.lines - a.lines, qty) },
        { label: "Adet", a: qty(a.quantity), i: qty(i.quantity), d: signed(i.quantity - a.quantity, qty) },
        { label: "Tutar (TL)", a: money(a.amount), i: money(i.amount), d: signed(i.amount - a.amount, money) },
    ];
});

// Shows how many lines were added up, for example "5 (2 satır)".
function sideQty(side: CompareSide | null): string {
    if (!side) return "–";
    return qty(side.quantity) + (side.lines > 1 ? ` (${side.lines} satır)` : "");
}

function signed(value: number, format: (v: number) => string): string {
    const textValue = format(Math.abs(value));
    if (!/[1-9]/.test(textValue)) return format(0);
    return (value > 0 ? "+" : "−") + textValue;
}

async function run() {
    const company = companies.find((c) => c.value === loc.value);
    if (!canRun.value || loading.value) return;
    const number = grn.value.trim();
    const uuid = ettn.value.trim();
    error.value = "";
    errorDetail.value = "";
    result.value = null;
    receipt.value = null;
    invoice.value = null;
    loading.value = true;
    try {
        if (mode.value === "invoice") {
            invoice.value = await getInvoiceLines(uuid);
            return;
        }
        if (!company) return;
        resultGrn.value = number;
        resultCompany.value = company.label;
        if (mode.value === "receipt") {
            receipt.value = await getGoodsReceipt(company.value, number);
            return;
        }
        result.value = await compareInvoice(company.value, number, uuid);
        pressed.value = diffCount.value ? ["quantity", "amount"] : ["match"];
    } catch (e) {
        error.value = (e instanceof ApiError && errorTexts[e.code]) || `İşlem başarısız: ${(e as Error).message}`;
        if (e instanceof ApiError) errorDetail.value = e.detail;
    } finally {
        loading.value = false;
    }
}

function downloadCsv() {
    if (!result.value) return;
    downloadCsvFile(`fatura-karsilastirma-${resultGrn.value}-${result.value.invoiceInfo.id}.csv`.replace(/[^\w.-]/g, "_"), toCsv({ ...result.value, rows: allRows.value }, resultGrn.value));
}
</script>

<template>
    <div class="layout-card page-card page-card-wide no-print">
        <h1 class="page-title">Fatura / İrsaliye Karşılaştırma</h1>
        <form class="compare-form" @submit.prevent>
            <div class="field">
                <label for="company">Lokasyon</label>
                <Select
                    labelId="company"
                    v-model="loc"
                    :options="companies"
                    optionLabel="label"
                    optionValue="value"
                    placeholder="Seçin"
                    fluid
                />
            </div>
            <div class="field">
                <label for="grn">Autoline irsaliye no</label>
                <InputText id="grn" v-model="grn" maxlength="14" autofocus fluid @keydown.enter="run" />
            </div>
            <div class="field">
                <label for="ettn">Fatura ETTN</label>
                <InputText
                    id="ettn"
                    v-model="ettn"
                    placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
                    :invalid="ettnInvalid"
                    fluid
                    @keydown.enter="run"
                />
            </div>
            <div class="field">
                <label for="tolerance">Tolerans (TL)</label>
                <InputText
                    id="tolerance"
                    v-model="toleranceText"
                    title="Birim fiyatta bu tutara kadar olan fark eşit sayılır"
                    inputmode="decimal"
                    :invalid="toleranceInvalid"
                    fluid
                    @update:modelValue="readTolerance"
                    @blur="formatTolerance"
                    @keydown.enter="run"
                />
            </div>
            <Button
                :label="buttons[mode].label"
                :icon="buttons[mode].icon"
                :loading="loading"
                :disabled="!canRun || loading"
                @click="run"
            />
        </form>
        <p class="muted form-hint">Yalnız irsaliye no veya yalnız ETTN yazarsanız karşılaştırma yapılmaz, o belgenin parçaları listelenir.</p>
        <Message v-if="error" severity="error">
            {{ error }}
            <div v-if="errorDetail" class="error-detail">{{ errorDetail }}</div>
        </Message>
    </div>

    <GoodsReceiptTable v-if="receipt" :receipt="receipt" :grn="resultGrn" :company="resultCompany" />
    <InvoiceLinesTable v-if="invoice" :invoice="invoice" />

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
                <div class="muted">Lokasyon: {{ resultCompany }}</div>
            </div>
            <div class="field-row no-print">
                <Button label="Yazdır" icon="pi pi-print" severity="secondary" @click="printPage" />
                <Button label="CSV indir" icon="pi pi-download" severity="secondary" @click="downloadCsv" />
            </div>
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
        <Message v-if="diffCount === 0" severity="success">Tüm parçalar adet ve birim fiyat olarak eşleşti (tolerans {{ money(tolerance) }} TL).</Message>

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
            <SelectButton class="no-print" v-model="pressed" :options="filters" optionLabel="label" optionValue="value" multiple />
            <span class="muted print-only">Listelenen: {{ pressedText }} · Tolerans: {{ money(tolerance) }} TL</span>
            <span class="muted">{{ result.rows.length }} parçadan {{ rows.length }} tanesi gösteriliyor</span>
        </div>

        <DataTable :value="rows" size="small" stripedRows scrollable class="compare-table">
            <template #empty>{{ pressed.length ? "Bu seçimde parça yok." : "Listelemek için yukarıdan en az bir düğme seçin." }}</template>
            <!-- Position in the list as shown, also after sorting -->
            <Column header="No" class="num">
                <template #body="{ index }">{{ index + 1 }}</template>
            </Column>
            <Column field="key" header="Parça kodu" sortable>
                <template #body="{ data }"><span class="nowrap">{{ data.key || "(kodsuz satır)" }}</span></template>
            </Column>
            <Column field="name" header="Parça adı" sortable />
            <Column header="Sat. sipariş">
                <template #body="{ data }">{{ data.orders.join(", ") }}</template>
            </Column>
            <Column field="autoline.quantity" header="İrsaliye adet" sortable class="num">
                <template #body="{ data }">{{ sideQty(data.autoline) }}</template>
            </Column>
            <Column field="invoice.quantity" header="Fatura adet" sortable class="num">
                <template #body="{ data }">{{ sideQty(data.invoice) }}</template>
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
