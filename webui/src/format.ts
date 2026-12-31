export const qty = (v: number) => v.toLocaleString("tr-TR", { maximumFractionDigits: 4 });

export const money = (v: number) =>
    v.toLocaleString("tr-TR", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
