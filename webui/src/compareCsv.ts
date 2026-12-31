import type { CompareResult, CompareStatus } from "./api";
import { count, price, text, toCsvFile } from "./csv";

export const statusLabels: Record<CompareStatus, string> = {
    match: "Eşleşti",
    quantity: "Adet farkı",
    price: "Fiyat farkı",
    quantity_price: "Adet ve fiyat farkı",
    only_autoline: "Faturada yok",
    only_invoice: "İrsaliyede yok",
};

/** The comparison as CSV, with a total row. */
export function toCsv(result: CompareResult, grn: string): string {
    const header = [
        "İrsaliye no", "Fatura no", "Parça kodu", "Parça no", "Faturadaki kod", "Parça adı", "Sat. sipariş no",
        "İrsaliye satır", "Fatura satır", "İrsaliye adet", "Fatura adet", "Adet farkı",
        "İrsaliye birim fiyat", "Fatura birim fiyat", "Birim fiyat farkı",
        "İrsaliye tutar", "Fatura tutar", "Tutar farkı", "Durum",
    ];
    const lines = result.rows.map((r) => {
        const both = r.autoline && r.invoice;
        return [
            text(grn), text(result.invoiceInfo.id), text(r.key), text(r.partNumber), text(r.invoiceCode), text(r.name),
            text(r.orders.join(", ")),
            count(r.autoline?.lines), count(r.invoice?.lines),
            count(r.autoline?.quantity), count(r.invoice?.quantity), count(r.quantityDiff),
            price(r.autoline?.unitPrice), price(r.invoice?.unitPrice), both ? price(r.priceDiff) : "",
            price(r.autoline?.amount), price(r.invoice?.amount), price(r.amountDiff),
            text(statusLabels[r.status]),
        ];
    });
    const { autoline: a, invoice: i } = result;
    const total = [
        "Genel toplamlar", "", "", "", "", "", "",
        count(a.lines), count(i.lines),
        count(a.quantity), count(i.quantity), count(i.quantity - a.quantity),
        "", "", "",
        price(a.amount), price(i.amount), price(i.amount - a.amount),
        "",
    ];
    return toCsvFile(header, [...lines, total]);
}
