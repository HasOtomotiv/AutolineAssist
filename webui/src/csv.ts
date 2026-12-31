// Codes that Excel would turn into another value: leading zeros, more than 15
// digits, 12E5 (a power of ten) and 01-02 or 1/2 (a date).
const changedByExcel = /^(0\d+|\d{16,}|\d+E\d+|\d{1,4}([-/.]\d{1,4}){1,2})$/i;

export function text(value: string): string {
    if (changedByExcel.test(value)) return `"=""${value}"""`;
    // A leading apostrophe keeps Excel from running supplier text as a formula.
    const safe = /^[=+\-@\t\r]/.test(value) ? "'" + value : value;
    return /[;"\r\n]|^\s|\s$/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe;
}

function number(value: number | undefined, minDigits: number, maxDigits: number): string {
    if (value === undefined) return "";
    const formatted = value.toLocaleString("tr-TR", {
        minimumFractionDigits: minDigits,
        maximumFractionDigits: maxDigits,
    });
    return /[1-9]/.test(formatted) ? formatted : formatted.replace("-", "");
}

/** Quantity: no needless decimals. */
export const count = (value: number | undefined) => number(value, 0, 4);

/** Price or amount: 1.353,24 as in the Autoline report exports. */
export const price = (value: number | undefined) => number(value, 2, 2);

/**
 * A CSV file for Turkish Excel, like the F70 export of Autoline: semicolons and
 * 1.353,24 numbers. The BOM makes Excel read the text as UTF-8. The cells must
 * come from text, count or price.
 */
export function toCsvFile(header: string[], rows: string[][]): string {
    return "\ufeff" + [header.map(text), ...rows].map((cells) => cells.join(";")).join("\r\n") + "\r\n";
}

export function downloadCsvFile(name: string, content: string) {
    const url = URL.createObjectURL(new Blob([content], { type: "text/csv;charset=utf-8" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = name;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
}
