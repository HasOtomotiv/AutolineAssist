import type { CompareResult, CompareStatus } from "./api";

export const statusLabels: Record<CompareStatus, string> = {
    match: "Eşleşti",
    quantity: "Adet farkı",
    price: "Fiyat farkı",
    quantity_price: "Adet ve fiyat farkı",
    only_autoline: "Faturada yok",
    only_invoice: "İrsaliyede yok",
};

function text(value: string): string {
    // A leading apostrophe keeps Excel from running supplier text as a formula.
    const safe = /^[=+\-@\t\r]/.test(value) ? "'" + value : value;
    return `"${safe.replace(/"/g, '""')}"`;
}

function num(value: number | undefined, digits: number): string {
    return value === undefined ? "" : String(Number(value.toFixed(digits))).replace(".", ",");
}

/** CSV for Turkish Excel: BOM, semicolons and decimal commas. */
export function toCsv(result: CompareResult, grn: string): string {
    const header = [
        "İrsaliye no", "Fatura no", "Parça no", "Faturadaki kod", "Parça adı", "Sat. sipariş no",
        "İrsaliye adet", "Fatura adet", "Adet farkı",
        "İrsaliye birim fiyat", "Fatura birim fiyat", "Birim fiyat farkı",
        "İrsaliye tutar", "Fatura tutar", "Tutar farkı", "Durum",
    ];
    const lines = result.rows.map((r) => {
        const both = r.autoline && r.invoice;
        return [
            text(grn), text(result.invoiceInfo.id), text(r.partNumber), text(r.invoiceCode), text(r.name),
            text(r.orders.join(", ")),
            num(r.autoline?.quantity, 4), num(r.invoice?.quantity, 4), num(r.quantityDiff, 4),
            num(r.autoline?.unitPrice, 4), num(r.invoice?.unitPrice, 4), both ? num(r.priceDiff, 4) : "",
            num(r.autoline?.amount, 2), num(r.invoice?.amount, 2), num(r.amountDiff, 2),
            text(statusLabels[r.status]),
        ].join(";");
    });
    return "\ufeff" + [header.map(text).join(";"), ...lines].join("\r\n") + "\r\n";
}
